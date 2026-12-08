package analytics

import (
	"testing"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

func TestAnalyzerPushAndSnapshot(t *testing.T) {
	// Однородное окно: σ=0, спайк по определению не ловится.
	a := NewAnalyzer(3, AnomalyThreshold)
	for i := 0; i < 3; i++ {
		if _, an := a.Push(model.Event{RPS: 100}); an {
			t.Fatalf("шаг %d: неожиданная аномалия на постоянном RPS", i)
		}
	}
	_, an := a.Push(model.Event{RPS: 1000})
	t.Logf("спайк на однородном окне: anomaly=%v (ожидаемо false)", an)

	// Окно с разбросом: спайк 5000 должен пойматься.
	b := NewAnalyzer(3, AnomalyThreshold)
	for _, v := range []float64{100, 1000, 100} {
		b.Push(model.Event{RPS: v})
	}
	z, an := b.Push(model.Event{RPS: 5000})
	if !an {
		t.Fatalf("спайк 5000 при окне {100,1000,100} должен ловиться, z=%v", z)
	}
	if z < 2 {
		t.Fatalf("z=%v, ожидали > 2", z)
	}
}

func TestAnalyzerSnapshot(t *testing.T) {
	a := NewAnalyzer(5, AnomalyThreshold)
	for _, v := range []float64{10, 20, 30} {
		a.Push(model.Event{RPS: v})
	}
	s := a.Snapshot()
	if s.WindowSize != 3 {
		t.Fatalf("WindowSize=%d, хотим 3", s.WindowSize)
	}
	if s.RollingAvgRPS != 20 {
		t.Fatalf("RollingAvgRPS=%v, хотим 20", s.RollingAvgRPS)
	}
}
