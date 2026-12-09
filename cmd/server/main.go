package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	_ "net/http/pprof" // регистрирует /debug/pprof/* на DefaultServeMux
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/Alex-UU-port/goAnalytics/internal/analytics"
	"github.com/Alex-UU-port/goAnalytics/internal/api"
	"github.com/Alex-UU-port/goAnalytics/internal/cache"
	"github.com/Alex-UU-port/goAnalytics/internal/metrics"
)

func main() {
	var (
		addr      = flag.String("addr", ":8080", "HTTP listen address")
		window    = flag.Int("window", 50, "rolling window size")
		threshold = flag.Float64("threshold", 2.0, "z-score anomaly threshold")
		workers   = flag.Int("workers", 4, "worker pool size")
		queueSize = flag.Int("queue", 1024, "input channel buffer size")
		redisAddr = flag.String("redis-addr", "localhost:6379", "Redis address (empty = disable cache)")
		redisKey  = flag.String("redis-key", "events:recent", "Redis list key")
		redisTTL  = flag.Duration("redis-ttl", 10*time.Minute, "Redis key TTL")
	)
	flag.Parse()

	analyzer := analytics.NewAnalyzer(*window, *threshold)
	pool := analytics.NewPool(analyzer, *workers, *queueSize)

	registry := prometheus.NewRegistry()
	collector := metrics.NewCollector(registry)

	var cacheClient *cache.Client
	if *redisAddr != "" {
		c := cache.NewClient(*redisAddr, "", 0, *redisKey, int64(*window), *redisTTL)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		if err := c.Ping(ctx); err != nil {
			log.Printf("redis unavailable (%s): %v — работаем без кэша", *redisAddr, err)
			_ = c.Close()
		} else {
			log.Printf("redis connected: %s (key=%s ttl=%s)", *redisAddr, *redisKey, *redisTTL)
			cacheClient = c
			defer func() { _ = c.Close() }()
		}
		cancel()
	}

	// Читаем результаты: обновляем Prometheus, пишем в Redis.
	go func() {
		for r := range pool.Results() {
			collector.OnResult(r, r.DoneAt.Sub(r.StartedAt))
			collector.UpdateSnapshot(analyzer.Snapshot())
			if r.Anomaly {
				log.Printf("ANOMALY rps=%.2f z=%.2f ts=%d", r.Event.RPS, r.ZScore, r.Event.Timestamp)
			}
			if cacheClient != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
				if err := cacheClient.SaveEvent(ctx, r.Event); err != nil {
					log.Printf("cache save error: %v", err)
				}
				cancel()
			}
		}
	}()

	// pprof-сервер на отдельном порту (6060), чтобы не мешать основному.
	// Профили доступны на /debug/pprof/ (CPU, heap, goroutine, block, mutex).
	go func() {
		log.Println("pprof listening on :6060")
		if err := http.ListenAndServe(":6060", nil); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("pprof server error: %v", err)
		}
	}()

	h := api.NewHandler(pool, analyzer, cacheClient)
	mux := http.NewServeMux()
	mux.HandleFunc("/ingest", api.Middleware(collector, "/ingest", h.PostIngest))
	mux.HandleFunc("/analyze", api.Middleware(collector, "/analyze", h.GetAnalyze))
	mux.HandleFunc("/healthz", api.Middleware(collector, "/healthz", h.GetHealthz))
	mux.Handle("/metrics", metrics.Handler(registry))

	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("listening on %s (window=%d threshold=%.1f workers=%d)",
			*addr, *window, *threshold, *workers)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	pool.Close()
	log.Println("bye")
}
