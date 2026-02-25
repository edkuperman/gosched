
-- schedules
IF OBJECT_ID('dbo.schedules', 'U') IS NULL
BEGIN
  CREATE TABLE dbo.schedules (
    schedule_id uniqueidentifier NOT NULL CONSTRAINT PK_schedules PRIMARY KEY,
    name nvarchar(200) NOT NULL,
    state tinyint NOT NULL,            -- 0=draft,1=running,2=paused,3=stopped
    start_at datetime2(3) NULL,
    paused_at datetime2(3) NULL,
    created_at datetime2(3) NOT NULL,
    updated_at datetime2(3) NOT NULL
  );
END
GO

-- schedule_jobs
IF OBJECT_ID('dbo.schedule_jobs', 'U') IS NULL
BEGIN
  CREATE TABLE dbo.schedule_jobs (
    schedule_job_id uniqueidentifier NOT NULL CONSTRAINT PK_schedule_jobs PRIMARY KEY,
    schedule_id uniqueidentifier NOT NULL,
    ordinal int NOT NULL,
    offset_seconds int NOT NULL,
    payload nvarchar(max) NOT NULL,
    is_enabled bit NOT NULL,
    created_at datetime2(3) NOT NULL,
    updated_at datetime2(3) NOT NULL,
    CONSTRAINT FK_schedule_jobs_schedule FOREIGN KEY (schedule_id) REFERENCES dbo.schedules(schedule_id),
    CONSTRAINT CK_schedule_jobs_payload_not_empty CHECK (LEN(payload) > 0),
    CONSTRAINT UQ_schedule_jobs_ordinal UNIQUE (schedule_id, ordinal)
  );
END
GO

-- schedule_runs
IF OBJECT_ID('dbo.schedule_runs', 'U') IS NULL
BEGIN
  CREATE TABLE dbo.schedule_runs (
    run_id bigint IDENTITY(1,1) NOT NULL CONSTRAINT PK_schedule_runs PRIMARY KEY,
    schedule_id uniqueidentifier NOT NULL,
    schedule_job_id uniqueidentifier NOT NULL,
    due_at datetime2(3) NOT NULL,
    status tinyint NOT NULL,          -- 0=queued,1=running,2=succeeded,3=failed,4=cancelled
    attempt int NOT NULL,
    locked_by nvarchar(128) NULL,
    locked_at datetime2(3) NULL,
    started_at datetime2(3) NULL,
    finished_at datetime2(3) NULL,
    last_error nvarchar(2000) NULL,
    created_at datetime2(3) NOT NULL,

    CONSTRAINT FK_schedule_runs_schedule FOREIGN KEY (schedule_id) REFERENCES dbo.schedules(schedule_id),
    CONSTRAINT FK_schedule_runs_job FOREIGN KEY (schedule_job_id) REFERENCES dbo.schedule_jobs(schedule_job_id),
    CONSTRAINT UQ_schedule_runs_unique UNIQUE (schedule_id, schedule_job_id, due_at)
  );
END
GO

-- enforce "one running run per schedule"
IF NOT EXISTS (
  SELECT 1 FROM sys.indexes
  WHERE name = 'UX_schedule_runs_one_running'
    AND object_id = OBJECT_ID('dbo.schedule_runs')
)
BEGIN
  CREATE UNIQUE INDEX UX_schedule_runs_one_running
  ON dbo.schedule_runs(schedule_id)
  WHERE status = 1;
END
GO