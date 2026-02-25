package api

import "encoding/json"

type CreateScheduleRequest struct {
	Name string `json:"name"`
}

type AddScheduleJobRequest struct {
	Ordinal       int             `json:"ordinal"`
	OffsetSeconds int             `json:"offset_seconds"`
	IsEnabled     *bool           `json:"is_enabled,omitempty"`
	Payload       json.RawMessage `json:"payload"`
}

type ClaimRunRequest struct {
	WorkerID string `json:"worker_id"`
}

type CompleteRunRequest struct {
	OK       bool    `json:"ok"`
	ErrorMsg *string `json:"error_msg,omitempty"`
}