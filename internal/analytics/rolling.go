package analytics

import (
	"math"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

// Mean возвращает среднее арифметическое RPS по событиям.
// На пустой выборке — 0.
func Mean(events []model.Event) float64 {
	if len(events) == 0 {
		return 0
	}
	var sum float64
	for _, e := range events {
		sum += e.RPS
	}
	return sum / float64(len(events))
}

// StdDev возвращает стандартное отклонение RPS (population, делим на N).
// На выборке < 2 элементов — 0.
func StdDev(events []model.Event) float64 {
	n := len(events)
	if n < 2 {
		return 0
	}
	mean := Mean(events)
	var sumSq float64
	for _, e := range events {
		d := e.RPS - mean
		sumSq += d * d
	}
	return math.Sqrt(sumSq / float64(n))
}
