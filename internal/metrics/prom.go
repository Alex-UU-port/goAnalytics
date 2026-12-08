package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/Alex-UU-port/goAnalytics/internal/analytics"
)

// Collector — Prometheus-коллектор результатов аналитики.
type Collector struct {
	RPS              prometheus.Counter
	Anomalies        prometheus.Counter
	AnomalyRate      prometheus.Gauge
	Latency          prometheus.Histogram
	QueueLength      prometheus.Gauge
	HTTPRequests     *prometheus.CounterVec
	WindowSize       prometheus.Gauge
	RollingAvgRPS    prometheus.Gauge

	// счётчики для расчёта anomaly_rate на лету
	total   uint64
	anomaly uint64
}

func NewCollector(reg prometheus.Registerer) *Collector {
	f := promauto.With(reg)
	return &Collector{
		RPS: f.NewCounter(prometheus.CounterOpts{
			Name: "iot_rps_total",
			Help: "Total number of ingested RPS events.",
		}),
		Anomalies: f.NewCounter(prometheus.CounterOpts{
			Name: "iot_anomalies_total",
			Help: "Total number of detected anomalies.",
		}),
		AnomalyRate: f.NewGauge(prometheus.GaugeOpts{
			Name: "iot_anomaly_rate",
			Help: "Share of anomalous events in total (0..1).",
		}),
		Latency: f.NewHistogram(prometheus.HistogramOpts{
			Name:    "iot_event_latency_seconds",
			Help:    "Time from event ingest to analysis result.",
			Buckets: prometheus.DefBuckets,
		}),
		QueueLength: f.NewGauge(prometheus.GaugeOpts{
			Name: "iot_queue_length",
			Help: "Current input queue length.",
		}),
		HTTPRequests: f.NewCounterVec(prometheus.CounterOpts{
			Name: "iot_http_requests_total",
			Help: "HTTP requests by path and status.",
		}, []string{"path", "code"}),
		WindowSize: f.NewGauge(prometheus.GaugeOpts{
			Name: "iot_window_size",
			Help: "Current rolling window size.",
		}),
		RollingAvgRPS: f.NewGauge(prometheus.GaugeOpts{
			Name: "iot_rolling_avg_rps",
			Help: "Current rolling average RPS.",
		}),
	}
}

// OnResult реализует api.Collector.
func (c *Collector) OnResult(r analytics.Result, latency time.Duration) {
	c.RPS.Add(r.Event.RPS)
	c.total++
	if r.Anomaly {
		c.Anomalies.Inc()
		c.anomaly++
	}
	c.AnomalyRate.Set(float64(c.anomaly) / float64(c.total))
	c.Latency.Observe(latency.Seconds())
}

// UpdateSnapshot обновляет gauge'и из текущего снапшота анализатора.
func (c *Collector) UpdateSnapshot(s analytics.Snapshot) {
	c.WindowSize.Set(float64(s.WindowSize))
	c.RollingAvgRPS.Set(s.RollingAvgRPS)
}

// Handler — HTTP-хендлер для /metrics (формат Prometheus).
func Handler(reg prometheus.Gatherer) http.Handler {
	return promhttp.HandlerFor(reg, promhttp.HandlerOpts{})
}
