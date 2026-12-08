package analytics

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

func TestPoolProcessesAllEvents(t *testing.T) {
	analyzer := NewAnalyzer(50, AnomalyThreshold)
	pool := NewPool(analyzer, 4, 100)

	const n = 1000
	var wg sync.WaitGroup
	wg.Add(1)
	got := 0
	go func() {
		defer wg.Done()
		for range pool.Results() {
			got++
		}
	}()

	ctx := context.Background()
	for i := 0; i < n; i++ {
		if !pool.Submit(ctx, model.Event{Timestamp: int64(i), RPS: 100}) {
			t.Fatalf("Submit вернул false на событии %d", i)
		}
	}
	pool.Close()
	wg.Wait()

	if got != n {
		t.Fatalf("получено %d результатов, хотим %d", got, n)
	}
	if analyzer.Snapshot().WindowSize != 50 {
		t.Fatalf("окно=%d, хотим 50", analyzer.Snapshot().WindowSize)
	}
}

func TestPoolSubmitRespectsContext(t *testing.T) {
	analyzer := NewAnalyzer(50, AnomalyThreshold)
	pool := NewPool(analyzer, 1, 1)
	defer pool.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if pool.Submit(ctx, model.Event{RPS: 1}) {
		t.Fatal("Submit должен вернуть false при отменённом контексте")
	}
}

func TestPoolDoubleClose(t *testing.T) {
	analyzer := NewAnalyzer(50, AnomalyThreshold)
	pool := NewPool(analyzer, 2, 10)
	pool.Close()
	pool.Close()

	deadline := time.After(2 * time.Second)
	select {
	case _, ok := <-pool.Results():
		if ok {
			t.Fatal("ожидали закрытый канал результатов")
		}
	case <-deadline:
		t.Fatal("канал результатов не закрылся после Close")
	}
}
