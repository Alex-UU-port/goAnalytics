package analytics

import (
	"sync"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

// Snapshot — результат анализа на текущем окне.
type Snapshot struct {
	WindowSize    int     `json:"window_size"`
	RollingAvgRPS float64 `json:"rolling_avg_rps"`
	StdDevRPS     float64 `json:"stddev_rps"`
	LastRPS       float64 `json:"last_rps"`
	LastZScore    float64 `json:"last_zscore"`
	LastAnomaly   bool    `json:"last_anomaly"`
}

// Analyzer — потокобезопасный анализатор на скользящем окне.
type Analyzer struct {
	mu        sync.RWMutex
	ring      *Ring
	threshold float64
}

// NewAnalyzer создаёт анализатор с окном windowSize и порогом threshold.
func NewAnalyzer(windowSize int, threshold float64) *Analyzer {
	return &Analyzer{
		ring:      NewRing(windowSize),
		threshold: threshold,
	}
}

// Push добавляет событие и возвращает z-score/флаг аномалии для него.
// Флаг считается по окну ДО добавления, чтобы не сравнивать событие с самим собой.
func (a *Analyzer) Push(e model.Event) (z float64, anomaly bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	prev := a.ring.Values()
	z = ZScore(e.RPS, prev)
	anomaly = IsAnomaly(e.RPS, prev, a.threshold)

	a.ring.Push(e)
	return z, anomaly
}

// Snapshot возвращает текущее состояние окна.
func (a *Analyzer) Snapshot() Snapshot {
	a.mu.RLock()
	defer a.mu.RUnlock()

	vals := a.ring.Values()
	s := Snapshot{
		WindowSize:    len(vals),
		RollingAvgRPS: Mean(vals),
		StdDevRPS:     StdDev(vals),
	}
	if len(vals) > 0 {
		last := vals[len(vals)-1]
		s.LastRPS = last.RPS
		s.LastZScore = ZScore(last.RPS, vals[:len(vals)-1])
		s.LastAnomaly = IsAnomaly(last.RPS, vals[:len(vals)-1], a.threshold)
	}
	return s
}
