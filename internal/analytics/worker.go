package analytics

import (
	"context"
	"sync"
	"time"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

type Result struct {
	Event     model.Event
	ZScore    float64
	Anomaly   bool
	StartedAt time.Time
	DoneAt    time.Time
}

type queuedEvent struct {
	event     model.Event
	startedAt time.Time
}

type Pool struct {
	analyzer  *Analyzer
	in        chan queuedEvent
	out       chan Result
	wg        sync.WaitGroup
	closeOnce sync.Once
}

func NewPool(analyzer *Analyzer, workers, queueSize int) *Pool {
	p := &Pool{
		analyzer: analyzer,
		in:       make(chan queuedEvent, queueSize),
		out:      make(chan Result, queueSize),
	}
	p.wg.Add(workers)
	for i := 0; i < workers; i++ {
		go p.worker()
	}
	return p
}

func (p *Pool) worker() {
	defer p.wg.Done()
	for qe := range p.in {
		z, an := p.analyzer.Push(qe.event)
		p.out <- Result{
			Event:     qe.event,
			ZScore:    z,
			Anomaly:   an,
			StartedAt: qe.startedAt,
			DoneAt:    time.Now(),
		}
	}
}

func (p *Pool) Submit(ctx context.Context, e model.Event) bool {
	if err := ctx.Err(); err != nil {
		return false
	}
	select {
	case p.in <- queuedEvent{event: e, startedAt: time.Now()}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (p *Pool) Results() <-chan Result {
	return p.out
}

func (p *Pool) Close() {
	p.closeOnce.Do(func() {
		close(p.in)
		go func() {
			p.wg.Wait()
			close(p.out)
		}()
	})
}
