package analytics

import (
	"math"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

// AnomalyThreshold — порог z-score из задания (2σ).
const AnomalyThreshold = 2.0

// ZScore возвращает z-score значения value относительно выборки events
// Если выборка пуста — 0
// Если σ == 0 (все значения одинаковы):
//   - value == mean → 0 (отклонения нет)
//   - value != mean → +Inf/-Inf (любое отличие — «бесконечная» аномалия)
func ZScore(value float64, events []model.Event) float64 {
	if len(events) == 0 {
		return 0
	}
	mean := Mean(events)
	sd := StdDev(events)
	if sd == 0 {
		if value == mean {
			return 0
		}
		return math.Inf(1) * math.Copysign(1, value-mean)
	}
	return (value - mean) / sd
}

// IsAnomaly — true, если |z| > threshold.
// При σ == 0 аномалия — это любое значение, отличное от среднего.
func IsAnomaly(value float64, events []model.Event, threshold float64) bool {
	if len(events) == 0 {
		return false
	}
	mean := Mean(events)
	sd := StdDev(events)
	if sd == 0 {
		return value != mean
	}
	return math.Abs((value-mean)/sd) > threshold
}
