# gosched

A small Go + Microsoft SQL Server scheduling/run-queue demo.

At a high level:

- `pkg/goschedclient` defines a backend-agnostic `Client` interface + models.
- `pkg/goschedclient_mssql` implements that interface for SQL Server and ships embedded migrations.
- `cmd/gosched` is a REST API service. It can also optionally start an **in-process runner** (`GOSCHED_INTERNAL_RUNNER=1`) that claims and executes runs.

> Note: In this repo a **Schedule** is a *one-shot schedule set*: when you **start** a schedule, it enqueues one run per enabled job with `due_at = now + offset_seconds`. There is no cron/recurring scheduler in this codebase.

---

## Project layout

- `cmd/gosched` – CLI + HTTP service (`migrate up`, `serve`)
- `internal/api` – Chi router + handlers
- `internal/runner` – in-process loop that claims runs and executes supported payloads
- `pkg/goschedclient` – interface + models
- `pkg/goschedclient_mssql` – SQL Server client + migrations + queries

---

## Requirements

- Go (see `go.mod`)
- SQL Server (local or remote)

---

## Environment variables

### Backend selection

- `GOSCHED_BACKEND` (default: `mssql`)

### SQL Server connection (required for `mssql`)

- `MSSQL_CONN` (required)

Example:

```bash
# Linux/macOS
export GOSCHED_BACKEND=mssql
export MSSQL_CONN='sqlserver://sa:YourStrong!Passw0rd@localhost:1433?database=gosched&encrypt=disable'
```

```powershell
# Windows PowerShell
$env:GOSCHED_BACKEND = "mssql"
$env:MSSQL_CONN = "sqlserver://sa:YourStrong!Passw0rd@localhost:1433?database=gosched&encrypt=disable"
```

### HTTP listener

- `HTTP_ADDR` (default: `:8080`)

If port 8080 is taken on your machine (common on Windows), set something else:

```powershell
$env:HTTP_ADDR=":18080"
```

### In-process runner (optional)

- `GOSCHED_INTERNAL_RUNNER=1` to start the internal runner in the same process as the HTTP API.

---

## Database migrations

Run embedded migrations:

```bash
go run ./cmd/gosched migrate up
```

---

## Run the service

### API only

```bash
go run ./cmd/gosched serve
```

### API + internal runner (recommended for the “end-to-end” demo)

```bash
# Linux/macOS
export GOSCHED_INTERNAL_RUNNER=1
go run ./cmd/gosched serve
```

```powershell
# Windows PowerShell
$env:GOSCHED_INTERNAL_RUNNER="1"
go run ./cmd/gosched serve
```

---

## HTTP API

The router is defined in `internal/api/routes.go`.

### Schedules

- `POST /schedules` — create schedule (draft)
- `GET /schedules` — list schedule overviews (includes counts + next due time)
- `POST /schedules/{scheduleID}/jobs` — add a job to a schedule
- `POST /schedules/{scheduleID}/start` — start schedule (enqueues runs)
- `POST /schedules/{scheduleID}/pause` — pause schedule
- `POST /schedules/{scheduleID}/resume` — resume schedule
- `POST /schedules/{scheduleID}/stop-reset` — stop and reset schedule
- `GET /schedules/{scheduleID}/runs?limit=50` — run history for a schedule

### Runs (mainly for external workers / testing)

- `POST /runs/claim` — claim next runnable run
- `POST /runs/{runID}/complete` — mark run complete (success/failure)

The internal runner **does not** use these HTTP endpoints; it calls the `goschedclient.Client` directly.

---

## Payloads

The internal runner currently supports only one payload type:

### `exec`

Executed by `internal/runner` as:

- `command` + `args` (no shell parsing)
- optional `timeout_seconds`, `working_dir`, `env`

Example JSON:

```json
{
  "type": "exec",
  "command": "bash",
  "args": ["-lc", "echo hello from gosched"],
  "timeout_seconds": 10
}
```

Windows example:

```json
{
  "type": "exec",
  "command": "cmd",
  "args": ["/c", "echo hello from gosched"],
  "timeout_seconds": 10
}
```

---

## Example workflow (correct for this repo)

Assuming the service is running at `http://localhost:18080` (adjust if you use `HTTP_ADDR`).

### 1) Create a schedule

```bash
curl -s -X POST http://localhost:18080/schedules   -H 'Content-Type: application/json'   -d '{"name":"demo-schedule"}'
```

Response includes `schedule_id`:

```json
{
  "schedule_id": "…",
  "name": "demo-schedule",
  "state": 0,
  "created_at": "…",
  "updated_at": "…"
}
```

Save the `schedule_id` as `SCHEDULE_ID`.

### 2) Add jobs to the schedule

Each job needs:

- `ordinal` (must be > 0)
- `offset_seconds` (>= 0) — due time relative to *when you start the schedule*
- `payload` (required JSON object)

#### Job 1: run immediately

Linux/macOS payload:

```bash
curl -i -X POST http://localhost:18080/schedules/$SCHEDULE_ID/jobs   -H 'Content-Type: application/json'   -d '{
        "ordinal": 1,
        "offset_seconds": 0,
        "payload": { "type": "exec", "command": "bash", "args": ["-lc", "echo job1"] }
      }'
```

Windows payload (PowerShell; escape quotes accordingly):

```powershell
curl.exe -i -X POST "http://localhost:18080/schedules/$env:SCHEDULE_ID/jobs" `
  -H "Content-Type: application/json" `
  -d "{ `"ordinal`": 1, `"offset_seconds`": 0, `"payload`": { `"type`": `"exec`", `"command`": `"cmd`", `"args`": [ `"/c`", `"echo job1`" ] } }"
```

#### Job 2: due 5 seconds after start

```bash
curl -i -X POST http://localhost:18080/schedules/$SCHEDULE_ID/jobs   -H 'Content-Type: application/json'   -d '{
        "ordinal": 2,
        "offset_seconds": 5,
        "payload": { "type": "exec", "command": "bash", "args": ["-lc", "echo job2"] }
      }'
```

### 3) Start the schedule (enqueues runs)

```bash
curl -s -X POST http://localhost:18080/schedules/$SCHEDULE_ID/start
```

Response:

```json
{ "enqueued": 2 }
```

This enqueues one row in `schedule_runs` per enabled schedule job, with:

- `due_at = now + offset_seconds`
- `status = 0` (queued)

### 4) Let the internal runner execute runs

If you started the service with `GOSCHED_INTERNAL_RUNNER=1`, it will:

- claim due runs
- execute their payload
- complete them

### 5) View run history

```bash
curl -s "http://localhost:18080/schedules/$SCHEDULE_ID/runs?limit=50"
```

---

## Schedule states

`Schedule.state` is an int:

- `0` = draft
- `1` = running
- `2` = paused
- `3` = stopped

(See `pkg/goschedclient/models.go`.)

---

## Notes / limitations (as implemented)

- Starting a schedule enqueues runs **once** for the current start time; there is no recurring/cron logic.
- `sp_claim_next_run` prevents concurrent execution within a schedule: it won’t claim a queued run if that schedule already has a run in `status = 1` (running).
- Only `exec` payloads are supported by the internal runner right now.
