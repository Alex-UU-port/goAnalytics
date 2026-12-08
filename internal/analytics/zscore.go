package analytics

import (
	"math"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

// AnomalyThreshold — порог z-score из задания (2σ).
const AnomalyThreshold = 2.0

// ZScore возвращает z-score значения value относительно выборки events.
// Если σ == 0 (все значения одинаковы) — возвращает 0: отклонение не определено.
func ZScore(value float64, events []model.Event) float64 {
	sd := StdDev(events)
	if sd == 0 {
		return 0
	}
	return (value - Mean(events)) / sd
}

// IsAnomaly — true, если |z| > threshold.
func IsAnomaly(value float64, events []model.Event, threshold float64) bool {
	return math.Abs(ZScore(value, events)) > threshold
}
