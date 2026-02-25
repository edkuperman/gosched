package goschedclient_mssql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/edkuperman/gosched/pkg/goschedclient"
)

type Client struct {
	db *sql.DB
}

func New(db *sql.DB) *Client {
	return &Client{db: db}
}

func (c *Client) CreateSchedule(ctx context.Context, in goschedclient.CreateScheduleInput) (goschedclient.Schedule, error) {
	if in.Name == "" {
		return goschedclient.Schedule{}, fmt.Errorf("name is required")
	}

	var out goschedclient.Schedule
	var startAt sql.NullTime
	var pausedAt sql.NullTime

	err := c.db.QueryRowContext(ctx, qCreateSchedule, in.Name).Scan(
		&out.ScheduleID,
		&out.Name,
		&out.State,
		&startAt,
		&pausedAt,
		&out.CreatedAt,
		&out.UpdatedAt,
	)
	if err != nil {
		return goschedclient.Schedule{}, err
	}

	if startAt.Valid {
		t := startAt.Time
		out.StartAt = &t
	}
	if pausedAt.Valid {
		t := pausedAt.Time
		out.PausedAt = &t
	}

	return out, nil
}

func (c *Client) ListSchedules(ctx context.Context) ([]goschedclient.ScheduleOverview, error) {
	rows, err := c.db.QueryContext(ctx, qListSchedulesOverview)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []goschedclient.ScheduleOverview
	for rows.Next() {
		var r goschedclient.ScheduleOverview

		var startAt sql.NullTime
		var pausedAt sql.NullTime
		var nextDueAt sql.NullTime

		if err := rows.Scan(
			&r.ScheduleID,
			&r.Name,
			&r.State,
			&startAt,
			&pausedAt,
			&r.CreatedAt,
			&r.UpdatedAt,
			&nextDueAt,
			&r.QueuedCount,
			&r.RunningCount,
			&r.SucceededCount,
			&r.FailedCount,
		); err != nil {
			return nil, err
		}

		if startAt.Valid {
			t := startAt.Time
			r.StartAt = &t
		}
		if pausedAt.Valid {
			t := pausedAt.Time
			r.PausedAt = &t
		}
		if nextDueAt.Valid {
			t := nextDueAt.Time
			r.NextDueAt = &t
		}

		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) AddScheduleJob(ctx context.Context, in goschedclient.AddScheduleJobInput) error {
	if in.ScheduleID == "" {
		return fmt.Errorf("schedule_id is required")
	}
	if in.Ordinal <= 0 {
		return fmt.Errorf("ordinal must be > 0")
	}
	if in.OffsetSeconds < 0 {
		return fmt.Errorf("offset_seconds must be >= 0")
	}
	if in.Payload == "" {
		return fmt.Errorf("payload is required")
	}

	// Enforce "must be idle to modify" (optional guard; DB procs also enforce for pause/stop/start)
	var busy int
	if err := c.db.QueryRowContext(ctx, qScheduleHasRunning, in.ScheduleID).Scan(&busy); err != nil {
		return err
	}
	if busy == 1 {
		return fmt.Errorf("schedule busy (run in progress)")
	}

	_, err := c.db.ExecContext(
		ctx,
		qAddScheduleJob,
		in.ScheduleID,
		in.Ordinal,
		in.OffsetSeconds,
		in.Payload,
		in.IsEnabled,
	)
	return err
}

func (c *Client) StartSchedule(ctx context.Context, scheduleID string, now time.Time) (goschedclient.StartResult, error) {
	if scheduleID == "" {
		return goschedclient.StartResult{}, fmt.Errorf("schedule_id is required")
	}

	var res goschedclient.StartResult
	// stored proc returns a single row with "enqueued"
	err := c.db.QueryRowContext(ctx, qExecStartSchedule, scheduleID, now.UTC()).Scan(&res.Enqueued)
	if err != nil {
		return goschedclient.StartResult{}, err
	}
	return res, nil
}

func (c *Client) PauseSchedule(ctx context.Context, scheduleID string) error {
	if scheduleID == "" {
		return fmt.Errorf("schedule_id is required")
	}
	_, err := c.db.ExecContext(ctx, qExecPauseSchedule, scheduleID)
	return err
}

func (c *Client) ResumeSchedule(ctx context.Context, scheduleID string) error {
	if scheduleID == "" {
		return fmt.Errorf("schedule_id is required")
	}
	_, err := c.db.ExecContext(ctx, qExecResumeSchedule, scheduleID)
	return err
}

func (c *Client) StopAndResetSchedule(ctx context.Context, scheduleID string) error {
	if scheduleID == "" {
		return fmt.Errorf("schedule_id is required")
	}
	_, err := c.db.ExecContext(ctx, qExecStopResetSchedule, scheduleID)
	return err
}

func (c *Client) ClaimNextRun(ctx context.Context, workerID string, now time.Time) (*goschedclient.ClaimedRun, error) {
	if workerID == "" {
		return nil, fmt.Errorf("worker_id is required")
	}

	row := c.db.QueryRowContext(ctx, qExecClaimNextRun, workerID, now.UTC(), now.UTC())

	var r goschedclient.ClaimedRun
	var lockedBy sql.NullString
	var lockedAt sql.NullTime
	var startedAt sql.NullTime

	err := row.Scan(
		&r.RunID,
		&r.ScheduleID,
		&r.ScheduleJobID,
		&r.Ordinal,
		&r.DueAt,
		&r.Status,
		&r.Attempt,
		&lockedBy,
		&lockedAt,
		&startedAt,
		&r.Payload,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // no work
		}
		return nil, err
	}

	if lockedBy.Valid {
		s := lockedBy.String
		r.LockedBy = &s
	}
	if lockedAt.Valid {
		t := lockedAt.Time
		r.LockedAt = &t
	}
	if startedAt.Valid {
		t := startedAt.Time
		r.StartedAt = &t
	}

	return &r, nil
}

func (c *Client) CompleteRun(ctx context.Context, runID int64, ok bool, errMsg *string, finishedAt time.Time) error {
	if runID <= 0 {
		return fmt.Errorf("run_id must be > 0")
	}

	status := 2 // succeeded
	var lastErr any = nil

	if !ok {
		status = 3 // failed
		if errMsg != nil {
			lastErr = *errMsg
		} else {
			lastErr = "failed"
		}
	}

	_, err := c.db.ExecContext(ctx, qExecCompleteRun, runID, status, lastErr, finishedAt.UTC())
	return err
}

func (c *Client) ListRunsForSchedule(ctx context.Context, scheduleID string, limit int) ([]goschedclient.RunHistoryRow, error) {
	if scheduleID == "" {
		return nil, fmt.Errorf("schedule_id is required")
	}
	if limit <= 0 {
		limit = 50
	}

	rows, err := c.db.QueryContext(ctx, qListRunsForSchedule, limit, scheduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []goschedclient.RunHistoryRow
	for rows.Next() {
		var r goschedclient.RunHistoryRow

		var lockedBy sql.NullString
		var lockedAt sql.NullTime
		var startedAt sql.NullTime
		var finishedAt sql.NullTime
		var lastErr sql.NullString

		err := rows.Scan(
			&r.RunID,
			&r.ScheduleID,
			&r.ScheduleJobID,
			&r.Ordinal,
			&r.DueAt,
			&r.Status,
			&r.StatusName,
			&r.Attempt,
			&lockedBy,
			&lockedAt,
			&startedAt,
			&finishedAt,
			&lastErr,
		)
		if err != nil {
			return nil, err
		}

		if lockedBy.Valid {
			s := lockedBy.String
			r.LockedBy = &s
		}
		if lockedAt.Valid {
			t := lockedAt.Time
			r.LockedAt = &t
		}
		if startedAt.Valid {
			t := startedAt.Time
			r.StartedAt = &t
		}
		if finishedAt.Valid {
			t := finishedAt.Time
			r.FinishedAt = &t
		}
		if lastErr.Valid {
			s := lastErr.String
			r.LastError = &s
		}

		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}