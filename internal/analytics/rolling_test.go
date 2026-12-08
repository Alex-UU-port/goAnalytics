package analytics

import (
	"math"
	"testing"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

func TestMean(t *testing.T) {
	events := []model.Event{{RPS: 10}, {RPS: 20}, {RPS: 30}}
	if got := Mean(events); got != 20 {
		t.Fatalf("Mean=%v, хотим 20", got)
	}
	if got := Mean(nil); got != 0 {
		t.Fatalf("Mean(nil)=%v, хотим 0", got)
	}
}

func TestStdDev(t *testing.T) {
	events := []model.Event{{RPS: 10}, {RPS: 20}, {RPS: 30}}
	want := math.Sqrt(200.0 / 3.0)
	if got := StdDev(events); math.Abs(got-want) > 1e-9 {
		t.Fatalf("StdDev=%v, хотим %v", got, want)
	}
	if got := StdDev(nil); got != 0 {
		t.Fatalf("StdDev(nil)=%v, хотим 0", got)
	}
}
