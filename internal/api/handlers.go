package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	chi "github.com/go-chi/chi/v5"

	"github.com/edkuperman/gosched/pkg/goschedclient"
)

type Handlers struct {
	C goschedclient.Client
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (h *Handlers) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	var req CreateScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	s, err := h.C.CreateSchedule(r.Context(), goschedclient.CreateScheduleInput{Name: req.Name})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, s)
}

func (h *Handlers) ListSchedules(w http.ResponseWriter, r *http.Request) {
	items, err := h.C.ListSchedules(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handlers) AddScheduleJob(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleID")
	if scheduleID == "" {
		http.Error(w, "scheduleID required", http.StatusBadRequest)
		return
	}

	var req AddScheduleJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.Ordinal <= 0 {
		http.Error(w, "ordinal must be > 0", http.StatusBadRequest)
		return
	}
	if req.OffsetSeconds < 0 {
		http.Error(w, "offset_seconds must be >= 0", http.StatusBadRequest)
		return
	}
	if len(req.Payload) == 0 {
		http.Error(w, "payload required", http.StatusBadRequest)
		return
	}
	payloadStr := string(req.Payload)

	enabled := true
	if req.IsEnabled != nil {
		enabled = *req.IsEnabled
	}

	err := h.C.AddScheduleJob(r.Context(), goschedclient.AddScheduleJobInput{
		ScheduleID:    scheduleID,
		Ordinal:       req.Ordinal,
		OffsetSeconds: req.OffsetSeconds,
		IsEnabled:     enabled,
		Payload:       payloadStr,
	})
	if err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "busy") {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) StartSchedule(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleID")
	if scheduleID == "" {
		http.Error(w, "scheduleID required", http.StatusBadRequest)
		return
	}

	res, err := h.C.StartSchedule(r.Context(), scheduleID, time.Now().UTC())
	if err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "busy") {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *Handlers) PauseSchedule(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleID")
	if scheduleID == "" {
		http.Error(w, "scheduleID required", http.StatusBadRequest)
		return
	}

	err := h.C.PauseSchedule(r.Context(), scheduleID)
	if err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "busy") {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) ResumeSchedule(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleID")
	if scheduleID == "" {
		http.Error(w, "scheduleID required", http.StatusBadRequest)
		return
	}

	err := h.C.ResumeSchedule(r.Context(), scheduleID)
	if err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "busy") {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) StopAndResetSchedule(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleID")
	if scheduleID == "" {
		http.Error(w, "scheduleID required", http.StatusBadRequest)
		return
	}

	err := h.C.StopAndResetSchedule(r.Context(), scheduleID)
	if err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "busy") {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) ListRunsForSchedule(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleID")
	if scheduleID == "" {
		http.Error(w, "scheduleID required", http.StatusBadRequest)
		return
	}

	limit := 50
	if s := r.URL.Query().Get("limit"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			limit = v
		}
	}

	items, err := h.C.ListRunsForSchedule(r.Context(), scheduleID, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
