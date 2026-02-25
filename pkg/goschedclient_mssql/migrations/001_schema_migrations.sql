IF OBJECT_ID('dbo.schema_migrations', 'U') IS NULL
BEGIN
  CREATE TABLE dbo.schema_migrations (
    version int NOT NULL CONSTRAINT PK_schema_migrations PRIMARY KEY,
    applied_at datetime2(3) NOT NULL CONSTRAINT DF_schema_migrations_applied_at DEFAULT (SYSUTCDATETIME())
  );
END
GO