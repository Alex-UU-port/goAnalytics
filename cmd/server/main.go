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
	//"github.com/Alex-UU-port/goAnalytics/internal/model"
)

// simpleCollector — временный коллектор: считает аномалии и логирует их.
// Заменим на Prometheus.
type simpleCollector struct{ anomalies uint64 }

func (c *simpleCollector) OnResult(r analytics.Result) {
	if r.Anomaly {
		c.anomalies++
	}
}

func main() {
	var (
		addr      = flag.String("addr", ":8080", "HTTP listen address")
		window    = flag.Int("window", 50, "rolling window size")
		threshold = flag.Float64("threshold", 2.0, "z-score anomaly threshold")
		workers   = flag.Int("workers", 4, "worker pool size")
		queueSize = flag.Int("queue", 1024, "input channel buffer size")
	)
	flag.Parse()

	analyzer := analytics.NewAnalyzer(*window, *threshold)
	pool := analytics.NewPool(analyzer, *workers, *queueSize)
	collector := &simpleCollector{}

	// Читаем результаты пула и передаём коллектору.
	go func() {
		for r := range pool.Results() {
			collector.OnResult(r)
			if r.Anomaly {
				log.Printf("ANOMALY rps=%.2f z=%.2f ts=%d",
					r.Event.RPS, r.ZScore, r.Event.Timestamp)
			}
		}
	}()

	h := api.NewHandler(pool, analyzer, collector)
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", h.PostMetrics) // POST — приём событий
	mux.HandleFunc("/analyze", h.GetAnalyze)  // GET — снапшот окна
	mux.HandleFunc("/healthz", h.GetHealthz)  // GET — статус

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

	// Graceful shutdown по SIGINT/SIGTERM.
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
