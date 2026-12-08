package api

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/Alex-UU-port/goAnalytics/internal/analytics"
	"github.com/Alex-UU-port/goAnalytics/internal/cache"
	"github.com/Alex-UU-port/goAnalytics/internal/metrics"
	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

type Handler struct {
	pool      *analytics.Pool
	analyzer  *analytics.Analyzer
	cache     *cache.Client
	startedAt time.Time
	totalIn   atomic.Uint64
}

func NewHandler(pool *analytics.Pool, analyzer *analytics.Analyzer, ch *cache.Client) *Handler {
	return &Handler{
		pool:      pool,
		analyzer:  analyzer,
		cache:     ch,
		startedAt: time.Now(),
	}
}

func (h *Handler) PostIngest(w http.ResponseWriter, r *http.Request) {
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

func (h *Handler) GetAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s := h.analyzer.Snapshot()
	if s.WindowSize == 0 && h.cache != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 200*time.Millisecond)
		defer cancel()
		if recent, err := h.cache.Recent(ctx, 50); err == nil && len(recent) > 0 {
			for i, j := 0, len(recent)-1; i < j; i, j = i+1, j-1 {
				recent[i], recent[j] = recent[j], recent[i]
			}
			s.WindowSize = len(recent)
			s.RollingAvgRPS = analytics.Mean(recent)
			s.StdDevRPS = analytics.StdDev(recent)
			last := recent[len(recent)-1]
			s.LastRPS = last.RPS
			s.LastZScore = analytics.ZScore(last.RPS, recent[:len(recent)-1])
			s.LastAnomaly = analytics.IsAnomaly(last.RPS, recent[:len(recent)-1], analytics.AnomalyThreshold)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s)
}

func (h *Handler) GetHealthz(w http.ResponseWriter, r *http.Request) {
	status := "ok"
	cacheOK := false
	if h.cache != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 100*time.Millisecond)
		defer cancel()
		if err := h.cache.Ping(ctx); err == nil {
			cacheOK = true
		} else {
			status = "degraded"
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":       status,
		"uptime_sec":   int64(time.Since(h.startedAt).Seconds()),
		"events_total": h.totalIn.Load(),
		"cache_ok":     cacheOK,
	})
}

// Middleware считает HTTP-запросы в Prometheus-коллектор.
func Middleware(c *metrics.Collector, path string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next(rw, r)
		c.HTTPRequests.WithLabelValues(path, http.StatusText(rw.status)).Inc()
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}
