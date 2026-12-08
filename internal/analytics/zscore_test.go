package analytics

import (
	"testing"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

func TestZScoreBasic(t *testing.T) {
	events := []model.Event{{RPS: 10}, {RPS: 20}, {RPS: 30}}
	if !IsAnomaly(40, events, AnomalyThreshold) {
		t.Fatal("40 при окне 10,20,30 должен быть аномалией (z≈2.45)")
	}
	if IsAnomaly(25, events, AnomalyThreshold) {
		t.Fatal("25 при окне 10,20,30 не должен быть аномалией (z≈0.61)")
	}
}

func TestZScoreZeroStdDev(t *testing.T) {
	events := []model.Event{{RPS: 10}, {RPS: 10}, {RPS: 10}}
	if got := ZScore(10, events); got != 0 {
		t.Fatalf("ZScore при σ=0 = %v, хотим 0", got)
	}
}
