package goschedclient

import "time"

type Schedule struct {
	ScheduleID string    `json:"schedule_id"`
	Name       string    `json:"name"`
	State      int       `json:"state"` // 0=draft,1=running,2=paused,3=stopped
	StartAt    *time.Time `json:"start_at,omitempty"`
	PausedAt   *time.Time `json:"paused_at,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type ScheduleOverview struct {
	ScheduleID string     `json:"schedule_id"`
	Name       string     `json:"name"`
	State      int        `json:"state"`
	StartAt    *time.Time `json:"start_at,omitempty"`
	PausedAt   *time.Time `json:"paused_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	NextDueAt *time.Time `json:"next_due_at,omitempty"`

	QueuedCount    int `json:"queued_count"`
	RunningCount   int `json:"running_count"`
	SucceededCount int `json:"succeeded_count"`
	FailedCount    int `json:"failed_count"`
}

type CreateScheduleInput struct {
	Name string `json:"name"`
}

type AddScheduleJobInput struct {
	ScheduleID    string `json:"schedule_id"`
	Ordinal       int    `json:"ordinal"`
	OffsetSeconds int    `json:"offset_seconds"`
	IsEnabled     bool   `json:"is_enabled"`
	Payload       string `json:"payload"` // required JSON string
}

type ClaimedRun struct {
	RunID       int64     `json:"run_id"`
	ScheduleID  string    `json:"schedule_id"`
	ScheduleJobID string  `json:"schedule_job_id"`
	Ordinal     int       `json:"ordinal"`
	DueAt       time.Time `json:"due_at"`
	Status      int       `json:"status"`
	Attempt     int       `json:"attempt"`
	Payload     string    `json:"payload"` // from schedule_jobs
	LockedBy    *string   `json:"locked_by"`
	LockedAt    *time.Time `json:"locked_at"`
	StartedAt   *time.Time `json:"started_at"`
}

type RunHistoryRow struct {
	RunID        int64      `json:"run_id"`
	ScheduleID   string     `json:"schedule_id"`
	ScheduleJobID string    `json:"schedule_job_id"`
	Ordinal      int        `json:"ordinal"`
	DueAt        time.Time  `json:"due_at"`
	Status       int        `json:"status"`
	StatusName   string     `json:"status_name"`
	Attempt      int        `json:"attempt"`
	LockedBy     *string    `json:"locked_by"`
	LockedAt     *time.Time `json:"locked_at"`
	StartedAt    *time.Time `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	LastError    *string    `json:"last_error"`
}

type StartResult struct {
	Enqueued int `json:"enqueued"`
}