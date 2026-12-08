package analytics

import (
	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

// EvalResult — метрики качества детектора.
type EvalResult struct {
	Total     int
	TP, FP    int
	FN, TN    int
	Precision float64
	Recall    float64
	F1        float64
	FPRate    float64 // FP / (FP+TN)
	Accuracy  float64 // (TP+TN) / Total
}

// Evaluate прогоняет поток событий через анализатор с окном window и порогом threshold,
// сравнивая предсказание с эталоном e.IsAnomaly.
func Evaluate(events []model.Event, window int, threshold float64) EvalResult {
	a := NewAnalyzer(window, threshold)
	res := EvalResult{Total: len(events)}

	for i, e := range events {
		// Первые несколько событий не могут быть оценены корректно:
		// окно ещё не набралось, σ мала. Пропускаем их из метрик,
		// чтобы не занижать precision искусственно.
		_, pred := a.Push(e)
		if i < window {
			continue
		}
		truth := e.IsAnomaly
		switch {
		case pred && truth:
			res.TP++
		case pred && !truth:
			res.FP++
		case !pred && truth:
			res.FN++
		case !pred && !truth:
			res.TN++
		}
	}
	evaluated := res.TP + res.FP + res.FN + res.TN
	if evaluated > 0 {
		res.Accuracy = float64(res.TP+res.TN) / float64(evaluated)
	}
	if res.TP+res.FP > 0 {
		res.Precision = float64(res.TP) / float64(res.TP+res.FP)
	}
	if res.TP+res.FN > 0 {
		res.Recall = float64(res.TP) / float64(res.TP+res.FN)
	}
	if res.Precision+res.Recall > 0 {
		res.F1 = 2 * res.Precision * res.Recall / (res.Precision + res.Recall)
	}
	if res.FP+res.TN > 0 {
		res.FPRate = float64(res.FP) / float64(res.FP+res.TN)
	}
	return res
}
