package api

import (
	"net/http"

	chi "github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/edkuperman/gosched/pkg/goschedclient"
)

func Routes(c goschedclient.Client) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer)

	h := &Handlers{C: c}

	r.Post("/schedules", h.CreateSchedule)
	r.Get("/schedules", h.ListSchedules)

	r.Post("/schedules/{scheduleID}/jobs", h.AddScheduleJob)

	r.Post("/schedules/{scheduleID}/start", h.StartSchedule)
	r.Post("/schedules/{scheduleID}/pause", h.PauseSchedule)
	r.Post("/schedules/{scheduleID}/resume", h.ResumeSchedule)
	r.Post("/schedules/{scheduleID}/stop-reset", h.StopAndResetSchedule)

	r.Get("/schedules/{scheduleID}/runs", h.ListRunsForSchedule)

	return r
}