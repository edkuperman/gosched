-- 050_procedures.sql
-- Stored procedures for schedule-set control + atomic claiming
--
-- Conventions:
-- - Use THROW (>= 50000) for invariant violations / not-found.
-- - Use TRY/CATCH and explicit transactions where multiple statements must be atomic.
-- - Claim proc returns 0 rows when no work is claimable (not an error).

/* =========================
   Start / enqueue runs
   ========================= */
CREATE OR ALTER PROCEDURE dbo.sp_start_schedule
  @schedule_id uniqueidentifier,
  @now datetime2(3)
AS
BEGIN
  SET NOCOUNT ON;
  SET XACT_ABORT ON;

  BEGIN TRY
    BEGIN TRAN;

    -- Lock the schedule row for the duration of this start operation
    DECLARE @state tinyint;
    SELECT @state = state
    FROM dbo.schedules WITH (UPDLOCK, ROWLOCK)
    WHERE schedule_id = @schedule_id;

    IF @state IS NULL
      THROW 50009, 'schedule not found', 1;

    -- Do not allow starting while a run is in progress
    IF EXISTS (
      SELECT 1 FROM dbo.schedule_runs WITH (READCOMMITTEDLOCK)
      WHERE schedule_id = @schedule_id AND status = 1
    )
      THROW 50001, 'schedule busy (run in progress)', 1;

    -- Only draft (0) or stopped (3) schedules can be started
    IF @state NOT IN (0, 3)
      THROW 50002, 'schedule must be draft or stopped to start', 1;

    -- Reset prior runs (start = kick off from the beginning)
    DELETE FROM dbo.schedule_runs WHERE schedule_id = @schedule_id;

    UPDATE dbo.schedules
    SET state = 1,
        start_at = @now,
        paused_at = NULL,
        updated_at = SYSUTCDATETIME()
    WHERE schedule_id = @schedule_id;

    DECLARE @Inserted TABLE (x int);

    INSERT INTO dbo.schedule_runs (
      schedule_id,
      schedule_job_id,
      due_at,
      status,
      attempt,
      created_at
    )
    OUTPUT 1 INTO @Inserted(x)
    SELECT
      j.schedule_id,
      j.schedule_job_id,
      DATEADD(second, j.offset_seconds, @now),
      0, 0, SYSUTCDATETIME()
    FROM dbo.schedule_jobs j
    WHERE j.schedule_id = @schedule_id
      AND j.is_enabled = 1;

    COMMIT TRAN;

    SELECT COUNT(*) AS enqueued FROM @Inserted;
  END TRY
  BEGIN CATCH
    IF XACT_STATE() <> 0
      ROLLBACK TRAN;

    THROW;
  END CATCH
END
GO

/* =========================
   Pause
   ========================= */
CREATE OR ALTER PROCEDURE dbo.sp_pause_schedule
  @schedule_id uniqueidentifier
AS
BEGIN
  SET NOCOUNT ON;
  SET XACT_ABORT ON;

  BEGIN TRY
    BEGIN TRAN;

    -- Ensure schedule exists & lock row
    DECLARE @state tinyint;
    SELECT @state = state
    FROM dbo.schedules WITH (UPDLOCK, ROWLOCK)
    WHERE schedule_id = @schedule_id;

    IF @state IS NULL
      THROW 50009, 'schedule not found', 1;

    IF EXISTS (
      SELECT 1 FROM dbo.schedule_runs WITH (READCOMMITTEDLOCK)
      WHERE schedule_id = @schedule_id AND status = 1
    )
      THROW 50001, 'schedule busy (run in progress)', 1;

    UPDATE dbo.schedules
    SET state = 2,
        paused_at = SYSUTCDATETIME(),
        updated_at = SYSUTCDATETIME()
    WHERE schedule_id = @schedule_id
      AND state = 1;

    IF @@ROWCOUNT = 0
      THROW 50004, 'schedule not running', 1;

    COMMIT TRAN;
  END TRY
  BEGIN CATCH
    IF XACT_STATE() <> 0
      ROLLBACK TRAN;
    THROW;
  END CATCH
END
GO

/* =========================
   Resume (no shifting of due_at)
   ========================= */
CREATE OR ALTER PROCEDURE dbo.sp_resume_schedule
  @schedule_id uniqueidentifier
AS
BEGIN
  SET NOCOUNT ON;
  SET XACT_ABORT ON;

  BEGIN TRY
    BEGIN TRAN;

    DECLARE @state tinyint;
    SELECT @state = state
    FROM dbo.schedules WITH (UPDLOCK, ROWLOCK)
    WHERE schedule_id = @schedule_id;

    IF @state IS NULL
      THROW 50009, 'schedule not found', 1;

    IF EXISTS (
      SELECT 1 FROM dbo.schedule_runs WITH (READCOMMITTEDLOCK)
      WHERE schedule_id = @schedule_id AND status = 1
    )
      THROW 50001, 'schedule busy (run in progress)', 1;

    UPDATE dbo.schedules
    SET state = 1,
        paused_at = NULL,
        updated_at = SYSUTCDATETIME()
    WHERE schedule_id = @schedule_id
      AND state = 2;

    IF @@ROWCOUNT = 0
      THROW 50006, 'schedule not paused', 1;

    COMMIT TRAN;
  END TRY
  BEGIN CATCH
    IF XACT_STATE() <> 0
      ROLLBACK TRAN;
    THROW;
  END CATCH
END
GO

/* =========================
   Stop + reset (clears runs, returns to stopped)
   ========================= */
CREATE OR ALTER PROCEDURE dbo.sp_stop_reset_schedule
  @schedule_id uniqueidentifier
AS
BEGIN
  SET NOCOUNT ON;
  SET XACT_ABORT ON;

  BEGIN TRY
    BEGIN TRAN;

    DECLARE @state tinyint;
    SELECT @state = state
    FROM dbo.schedules WITH (UPDLOCK, ROWLOCK)
    WHERE schedule_id = @schedule_id;

    IF @state IS NULL
      THROW 50009, 'schedule not found', 1;

    IF EXISTS (
      SELECT 1 FROM dbo.schedule_runs WITH (READCOMMITTEDLOCK)
      WHERE schedule_id = @schedule_id AND status = 1
    )
      THROW 50001, 'schedule busy (run in progress)', 1;

    DELETE FROM dbo.schedule_runs WHERE schedule_id = @schedule_id;

    UPDATE dbo.schedules
    SET state = 3,
        start_at = NULL,
        paused_at = NULL,
        updated_at = SYSUTCDATETIME()
    WHERE schedule_id = @schedule_id;

    COMMIT TRAN;
  END TRY
  BEGIN CATCH
    IF XACT_STATE() <> 0
      ROLLBACK TRAN;
    THROW;
  END CATCH
END
GO

/* =========================
   Claim next run (atomic)
   - Returns 0 rows if none are claimable
   ========================= */
CREATE OR ALTER PROCEDURE dbo.sp_claim_next_run
  @worker_id nvarchar(128),
  @now       datetime2(3),
  @started   datetime2(3)
AS
BEGIN
  SET NOCOUNT ON;
  SET XACT_ABORT ON;

  BEGIN TRY
    DECLARE @Claimed TABLE (
      run_id           bigint,
      schedule_id      uniqueidentifier,
      schedule_job_id  uniqueidentifier,
      due_at           datetime2(3),
      status           tinyint,
      attempt          int,
      locked_by        nvarchar(128),
      locked_at        datetime2(3),
      started_at       datetime2(3)
    );

    ;WITH NextRun AS
    (
      SELECT TOP (1) r.*
      FROM dbo.schedule_runs r WITH (READPAST, UPDLOCK, ROWLOCK)
      JOIN dbo.schedules s ON s.schedule_id = r.schedule_id
      WHERE r.status = 0
        AND r.due_at <= @now
        AND s.state = 1
        AND NOT EXISTS (
          SELECT 1
          FROM dbo.schedule_runs rx
          WHERE rx.schedule_id = r.schedule_id
            AND rx.status = 1
        )
      ORDER BY r.due_at, r.run_id
    )
    UPDATE NextRun
    SET
      status     = 1,
      locked_by  = @worker_id,
      locked_at  = @now,
      started_at = @started,
      attempt    = attempt + 1
    OUTPUT
      inserted.run_id,
      inserted.schedule_id,
      inserted.schedule_job_id,
      inserted.due_at,
      inserted.status,
      inserted.attempt,
      inserted.locked_by,
      inserted.locked_at,
      inserted.started_at
    INTO @Claimed;

    -- If no row was claimed, return zero rows (normal)
    SELECT
      c.run_id,
      CONVERT(nvarchar(36), c.schedule_id)     AS schedule_id,
      CONVERT(nvarchar(36), c.schedule_job_id) AS schedule_job_id,
      j.ordinal,
      c.due_at,
      c.status,
      c.attempt,
      c.locked_by,
      c.locked_at,
      c.started_at,
      j.payload
    FROM @Claimed c
    JOIN dbo.schedule_jobs j ON j.schedule_job_id = c.schedule_job_id;

  END TRY
  BEGIN CATCH
    -- No explicit transaction here; just rethrow
    THROW;
  END CATCH
END
GO

/* =========================
   Complete run
   ========================= */
CREATE OR ALTER PROCEDURE dbo.sp_complete_run
  @run_id bigint,
  @status tinyint,
  @last_error nvarchar(2000) = NULL,
  @finished_at datetime2(3)
AS
BEGIN
  SET NOCOUNT ON;
  SET XACT_ABORT ON;

  BEGIN TRY
    UPDATE dbo.schedule_runs
    SET status = @status,
        last_error = @last_error,
        finished_at = @finished_at
    WHERE run_id = @run_id;

    IF @@ROWCOUNT = 0
      THROW 50008, 'run not found', 1;
  END TRY
  BEGIN CATCH
    THROW;
  END CATCH
END
GO