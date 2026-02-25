IF OBJECT_ID('dbo.jobs', 'U') IS NULL
BEGIN
  CREATE TABLE dbo.jobs (
    job_id uniqueidentifier NOT NULL CONSTRAINT PK_jobs PRIMARY KEY,
    name nvarchar(200) NOT NULL CONSTRAINT CK_jobs_name_not_empty CHECK (LEN(name) > 0),
    payload nvarchar(max) NOT NULL CONSTRAINT CK_jobs_payload_not_empty CHECK (LEN(payload) > 0),
    interval_seconds int NOT NULL,
    is_enabled bit NOT NULL CONSTRAINT DF_jobs_is_enabled DEFAULT (1),
    created_at datetime2(3) NOT NULL CONSTRAINT DF_jobs_created_at DEFAULT (SYSUTCDATETIME()),
    updated_at datetime2(3) NOT NULL CONSTRAINT DF_jobs_updated_at DEFAULT (SYSUTCDATETIME())
  );
END
GO

IF OBJECT_ID('dbo.job_runs', 'U') IS NULL
BEGIN
  CREATE TABLE dbo.job_runs (
    run_id bigint IDENTITY(1,1) NOT NULL CONSTRAINT PK_job_runs PRIMARY KEY,
    job_id uniqueidentifier NOT NULL,
    due_at datetime2(3) NOT NULL,
    status tinyint NOT NULL, -- 0 queued, 1 running, 2 succeeded, 3 failed
    attempt int NOT NULL CONSTRAINT DF_job_runs_attempt DEFAULT (0),
    locked_by nvarchar(128) NULL,
    locked_at datetime2(3) NULL,
    started_at datetime2(3) NULL,
    finished_at datetime2(3) NULL,
    last_error nvarchar(max) NULL,
    created_at datetime2(3) NOT NULL CONSTRAINT DF_job_runs_created_at DEFAULT (SYSUTCDATETIME()),
    CONSTRAINT FK_job_runs_jobs FOREIGN KEY (job_id) REFERENCES dbo.jobs(job_id)
  );
END
GO

IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = 'UX_job_runs_job_due' AND object_id = OBJECT_ID('dbo.job_runs'))
BEGIN
  CREATE UNIQUE INDEX UX_job_runs_job_due ON dbo.job_runs(job_id, due_at);
END
GO

IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = 'IX_job_runs_status_due' AND object_id = OBJECT_ID('dbo.job_runs'))
BEGIN
  CREATE INDEX IX_job_runs_status_due ON dbo.job_runs(status, due_at)
  INCLUDE (job_id, attempt);
END
GO

IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = 'IX_job_runs_job_due_desc' AND object_id = OBJECT_ID('dbo.job_runs'))
BEGIN
  CREATE INDEX IX_job_runs_job_due_desc ON dbo.job_runs(job_id, due_at DESC, run_id DESC);
END
GO