package api

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/Alex-UU-port/goAnalytics/internal/analytics"
	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

// Collector — куда уходят результаты анализа.
// Пока это простой счётчик; на шаге 7 заменим на Prometheus-коллектор.
type Collector interface {
	OnResult(r analytics.Result)
}

// Handler — HTTP-хендлеры сервиса.
type Handler struct {
	pool      *analytics.Pool
	analyzer  *analytics.Analyzer
	collector Collector
	startedAt time.Time
	totalIn   atomic.Uint64
}

func NewHandler(pool *analytics.Pool, analyzer *analytics.Analyzer, c Collector) *Handler {
	return &Handler{
		pool:      pool,
		analyzer:  analyzer,
		collector: c,
		startedAt: time.Now(),
	}
}

// PostMetrics принимает одно событие в JSON.
func (h *Handler) PostMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var e model.Event
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		http.Error(w, "bad json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if e.Timestamp == 0 {
		e.Timestamp = time.Now().Unix()
	}

	ctx, cancel := context.WithTimeout(r.Context(), 100*time.Millisecond)
	defer cancel()

	if !h.pool.Submit(ctx, e) {
		http.Error(w, "service overloaded", http.StatusServiceUnavailable)
		return
	}
	h.totalIn.Add(1)
	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte(`{"status":"accepted"}`))
}

// GetAnalyze возвращает снапшот текущего окна.
func (h *Handler) GetAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s := h.analyzer.Snapshot()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s)
}

// GetHealthz — liveness/readiness.
func (h *Handler) GetHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":       "ok",
		"uptime_sec":   int64(time.Since(h.startedAt).Seconds()),
		"events_total": h.totalIn.Load(),
	})
}
