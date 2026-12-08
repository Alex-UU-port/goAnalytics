package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Alex-UU-port/goAnalytics/internal/analytics"
	"github.com/Alex-UU-port/goAnalytics/internal/api"
	"github.com/Alex-UU-port/goAnalytics/internal/cache"
)

// simpleCollector — временный коллектор: логирует аномалии и пишет события в Redis.
type simpleCollector struct {
	anomalies uint64
	cache     *cache.Client
}

func (c *simpleCollector) OnResult(r analytics.Result) {
	if r.Anomaly {
		c.anomalies++
		log.Printf("ANOMALY rps=%.2f z=%.2f ts=%d",
			r.Event.RPS, r.ZScore, r.Event.Timestamp)
	}
	if c.cache != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		if err := c.cache.SaveEvent(ctx, r.Event); err != nil {
			log.Printf("cache save error: %v", err)
		}
	}
}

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
	collector := &simpleCollector{}

	// Redis опционален: если не подключились — работаем без кэша.
	if *redisAddr != "" {
		c := cache.NewClient(*redisAddr, "", 0, *redisKey, int64(*window), *redisTTL)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		if err := c.Ping(ctx); err != nil {
			log.Printf("redis unavailable (%s): %v — работаем без кэша", *redisAddr, err)
			_ = c.Close()
		} else {
			log.Printf("redis connected: %s (key=%s ttl=%s)", *redisAddr, *redisKey, *redisTTL)
			collector.cache = c
			defer func() { _ = c.Close() }()
		}
		cancel()
	}

	go func() {
		for r := range pool.Results() {
			collector.OnResult(r)
		}
	}()

	h := api.NewHandler(pool, analyzer, collector, collector.cache)
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", h.PostMetrics)
	mux.HandleFunc("/analyze", h.GetAnalyze)
	mux.HandleFunc("/healthz", h.GetHealthz)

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
