package goschedclient_mssql

// NOTE: We keep "simple reads" as queries (views), and move multi-statement / concurrency-critical
// operations into stored procedures.
//
// Required DB objects assumed:
// - dbo.v_schedule_overview (view)
// - dbo.v_schedule_run_history (view)
// - stored procs: dbo.sp_start_schedule, dbo.sp_pause_schedule, dbo.sp_resume_schedule,
//                 dbo.sp_stop_reset_schedule, dbo.sp_claim_next_run, dbo.sp_complete_run

const qCreateSchedule = `
INSERT INTO dbo.schedules (schedule_id, name, state, start_at, paused_at, created_at, updated_at)
OUTPUT
  CONVERT(nvarchar(36), inserted.schedule_id) AS schedule_id,
  inserted.name,
  inserted.state,
  inserted.start_at,
  inserted.paused_at,
  inserted.created_at,
  inserted.updated_at
VALUES (NEWID(), @p1, 0, NULL, NULL, SYSUTCDATETIME(), SYSUTCDATETIME());
`

const qListSchedulesOverview = `
SELECT
  CONVERT(nvarchar(36), schedule_id) AS schedule_id,
  name,
  state,
  start_at,
  paused_at,
  created_at,
  updated_at,
  next_due_at,
  queued_count,
  running_count,
  succeeded_count,
  failed_count
FROM dbo.v_schedule_overview
ORDER BY name;
`

const qScheduleHasRunning = `
SELECT CASE WHEN EXISTS (
  SELECT 1
  FROM dbo.schedule_runs
  WHERE schedule_id = CONVERT(uniqueidentifier, @p1)
    AND status = 1
) THEN 1 ELSE 0 END;
`

const qAddScheduleJob = `
INSERT INTO dbo.schedule_jobs (
  schedule_job_id,
  schedule_id,
  ordinal,
  offset_seconds,
  payload,
  is_enabled,
  created_at,
  updated_at
)
VALUES (
  NEWID(),
  CONVERT(uniqueidentifier, @p1),
  @p2,
  @p3,
  @p4,
  @p5,
  SYSUTCDATETIME(),
  SYSUTCDATETIME()
);
`

// Stored procedure calls
const qExecStartSchedule = `
EXEC dbo.sp_start_schedule @schedule_id=@p1, @now=@p2;
`

const qExecPauseSchedule = `
EXEC dbo.sp_pause_schedule @schedule_id=@p1;
`

const qExecResumeSchedule = `
EXEC dbo.sp_resume_schedule @schedule_id=@p1;
`

const qExecStopResetSchedule = `
EXEC dbo.sp_stop_reset_schedule @schedule_id=@p1;
`

const qExecClaimNextRun = `
EXEC dbo.sp_claim_next_run @worker_id=@p1, @now=@p2, @started=@p3;
`

const qExecCompleteRun = `
EXEC dbo.sp_complete_run @run_id=@p1, @status=@p2, @last_error=@p3, @finished_at=@p4;
`

const qListRunsForSchedule = `
SELECT TOP (@p1)
  run_id,
  CONVERT(nvarchar(36), schedule_id) AS schedule_id,
  CONVERT(nvarchar(36), schedule_job_id) AS schedule_job_id,
  ordinal,
  due_at,
  status,
  status_name,
  attempt,
  locked_by,
  locked_at,
  started_at,
  finished_at,
  last_error
FROM dbo.v_schedule_run_history
WHERE schedule_id = CONVERT(uniqueidentifier, @p2)
ORDER BY due_at DESC, run_id DESC;
`