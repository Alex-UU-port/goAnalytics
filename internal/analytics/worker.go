package analytics

import (
	"context"
	"sync"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

// Result — результат обработки одного события воркером.
type Result struct {
	Event   model.Event
	ZScore  float64
	Anomaly bool
}

// Pool — пул воркеров, читающих события из канала и прогоняющих их через Analyzer.
type Pool struct {
	analyzer  *Analyzer
	in        chan model.Event
	out       chan Result
	wg        sync.WaitGroup
	closeOnce sync.Once
}

// NewPool создаёт пул из workers воркеров с буфером канала входа queueSize.
func NewPool(analyzer *Analyzer, workers, queueSize int) *Pool {
	p := &Pool{
		analyzer: analyzer,
		in:       make(chan model.Event, queueSize),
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
	for e := range p.in {
		z, an := p.analyzer.Push(e)
		p.out <- Result{Event: e, ZScore: z, Anomaly: an}
	}
}

// Submit отправляет событие в пул. Возвращает false, если пул закрыт или ctx отменён.
func (p *Pool) Submit(ctx context.Context, e model.Event) bool {
	if err := ctx.Err(); err != nil {
		return false
	}
	select {
	case p.in <- e:
		return true
	case <-ctx.Done():
		return false
	}
}

// Results возвращает канал результатов. Закрывается после Close.
func (p *Pool) Results() <-chan Result {
	return p.out
}

// Close закрывает входной канал и ждёт завершения воркеров,
// затем закрывает канал результатов. Идемпотентен.
func (p *Pool) Close() {
	p.closeOnce.Do(func() {
		close(p.in)
		go func() {
			p.wg.Wait()
			close(p.out)
		}()
	})
}
