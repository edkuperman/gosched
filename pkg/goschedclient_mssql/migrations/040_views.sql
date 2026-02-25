IF OBJECT_ID('dbo.v_job_overview', 'V') IS NOT NULL
  DROP VIEW dbo.v_job_overview;
GO

CREATE VIEW dbo.v_job_overview
AS
WITH last_run AS (
  SELECT
    r.job_id,
    r.run_id,
    r.status,
    dbo.fn_run_status_name(r.status) AS status_name,
    r.started_at,
    r.finished_at,
    ROW_NUMBER() OVER (
      PARTITION BY r.job_id
      ORDER BY COALESCE(r.finished_at, r.started_at, r.due_at) DESC, r.run_id DESC
    ) AS rn
  FROM dbo.job_runs r
),
counts AS (
  SELECT
    r.job_id,
    SUM(CASE WHEN r.status = 0 THEN 1 ELSE 0 END) AS queued_count,
    SUM(CASE WHEN r.status = 1 THEN 1 ELSE 0 END) AS running_count,
    SUM(CASE WHEN r.status = 2 THEN 1 ELSE 0 END) AS succeeded_count,
    SUM(CASE WHEN r.status = 3 THEN 1 ELSE 0 END) AS failed_count
  FROM dbo.job_runs r
  GROUP BY r.job_id
)
SELECT
  j.job_id,
  j.name,
  j.interval_seconds,
  j.is_enabled,
  j.created_at,
  j.updated_at,
  nd.next_due_at,
  lr.run_id AS last_run_id,
  lr.status AS last_status,
  lr.status_name AS last_status_name,
  lr.started_at AS last_started_at,
  lr.finished_at AS last_finished_at,
  COALESCE(c.queued_count, 0) AS queued_count,
  COALESCE(c.running_count, 0) AS running_count,
  COALESCE(c.succeeded_count, 0) AS succeeded_count,
  COALESCE(c.failed_count, 0) AS failed_count
FROM dbo.jobs j
CROSS APPLY dbo.fn_next_due_at(j.updated_at, j.interval_seconds) nd
LEFT JOIN last_run lr ON lr.job_id = j.job_id AND lr.rn = 1
LEFT JOIN counts c ON c.job_id = j.job_id;
GO

IF OBJECT_ID('dbo.v_job_run_history', 'V') IS NOT NULL
  DROP VIEW dbo.v_job_run_history;
GO

CREATE VIEW dbo.v_job_run_history
AS
SELECT
  r.run_id,
  r.job_id,
  r.due_at,
  r.status,
  dbo.fn_run_status_name(r.status) AS status_name,
  r.attempt,
  r.locked_by,
  r.locked_at,
  r.started_at,
  r.finished_at,
  r.last_error
FROM dbo.job_runs r;
GO

CREATE OR ALTER VIEW dbo.v_schedule_overview
AS
SELECT
  s.schedule_id,
  s.name,
  s.state,
  s.start_at,
  s.paused_at,
  s.created_at,
  s.updated_at,

  -- next due queued run (if any)
  (SELECT MIN(r.due_at)
   FROM dbo.schedule_runs r
   WHERE r.schedule_id = s.schedule_id AND r.status = 0) AS next_due_at,

  -- counts
  (SELECT COUNT(*) FROM dbo.schedule_runs r WHERE r.schedule_id = s.schedule_id AND r.status = 0) AS queued_count,
  (SELECT COUNT(*) FROM dbo.schedule_runs r WHERE r.schedule_id = s.schedule_id AND r.status = 1) AS running_count,
  (SELECT COUNT(*) FROM dbo.schedule_runs r WHERE r.schedule_id = s.schedule_id AND r.status = 2) AS succeeded_count,
  (SELECT COUNT(*) FROM dbo.schedule_runs r WHERE r.schedule_id = s.schedule_id AND r.status = 3) AS failed_count
FROM dbo.schedules s;
GO

CREATE OR ALTER VIEW dbo.v_schedule_run_history
AS
SELECT
  r.run_id,
  r.schedule_id,
  r.schedule_job_id,
  j.ordinal,
  r.due_at,
  r.status,
  CASE r.status
    WHEN 0 THEN 'queued'
    WHEN 1 THEN 'running'
    WHEN 2 THEN 'succeeded'
    WHEN 3 THEN 'failed'
    WHEN 4 THEN 'cancelled'
    ELSE 'unknown'
  END AS status_name,
  r.attempt,
  r.locked_by,
  r.locked_at,
  r.started_at,
  r.finished_at,
  r.last_error
FROM dbo.schedule_runs r
JOIN dbo.schedule_jobs j ON j.schedule_job_id = r.schedule_job_id;
GO