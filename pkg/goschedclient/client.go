package goschedclient

import (
	"context"
	"time"
)

type Client interface {
	CreateSchedule(ctx context.Context, in CreateScheduleInput) (Schedule, error)
	ListSchedules(ctx context.Context) ([]ScheduleOverview, error)

	AddScheduleJob(ctx context.Context, in AddScheduleJobInput) error

	StartSchedule(ctx context.Context, scheduleID string, now time.Time) (StartResult, error)
	PauseSchedule(ctx context.Context, scheduleID string) error
	ResumeSchedule(ctx context.Context, scheduleID string) error
	StopAndResetSchedule(ctx context.Context, scheduleID string) error

	ClaimNextRun(ctx context.Context, workerID string, now time.Time) (*ClaimedRun, error)
	CompleteRun(ctx context.Context, runID int64, ok bool, errMsg *string, finishedAt time.Time) error

	ListRunsForSchedule(ctx context.Context, scheduleID string, limit int) ([]RunHistoryRow, error)
}