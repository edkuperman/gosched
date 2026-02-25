IF OBJECT_ID('dbo.fn_run_status_name', 'FN') IS NOT NULL
  DROP FUNCTION dbo.fn_run_status_name;
GO

CREATE FUNCTION dbo.fn_run_status_name(@status tinyint)
RETURNS nvarchar(20)
AS
BEGIN
  RETURN (
    SELECT CASE @status
      WHEN 0 THEN N'queued'
      WHEN 1 THEN N'running'
      WHEN 2 THEN N'succeeded'
      WHEN 3 THEN N'failed'
      ELSE N'unknown'
    END
  );
END;
GO

IF OBJECT_ID('dbo.fn_next_due_at', 'IF') IS NOT NULL
  DROP FUNCTION dbo.fn_next_due_at;
GO

CREATE FUNCTION dbo.fn_next_due_at(
  @base datetime2(3),
  @interval_seconds int
)
RETURNS TABLE
AS
RETURN
(
  SELECT DATEADD(second, @interval_seconds, @base) AS next_due_at
);
GO

-- schedule due time = start_at + offset_seconds
CREATE OR ALTER FUNCTION dbo.fn_schedule_due_at(
  @start_at datetime2(3),
  @offset_seconds int
)
RETURNS TABLE
AS
RETURN
  SELECT DATEADD(second, @offset_seconds, @start_at) AS due_at;
GO

