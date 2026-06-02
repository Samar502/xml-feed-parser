package worker

import (
	"context"
	"sync"
)

type WorkItem struct {
	JobID  string
	TaskID string
	URL    string
	Done   *sync.WaitGroup
}

type Processor interface {
	Process(ctx context.Context, item WorkItem) error
}

type Pool struct {
	numWorkers int
	workCh     chan WorkItem
	processor  Processor
	wg         sync.WaitGroup
}

func NewPool(numWorkers int, processor Processor) *Pool {
	return &Pool{
		numWorkers: numWorkers,
		workCh:     make(chan WorkItem, numWorkers),
		processor:  processor,
	}
}

func (p *Pool) Start(ctx context.Context) {
	for range p.numWorkers {
		p.wg.Add(1)
		go p.work(ctx)
	}
}

func (p *Pool) work(ctx context.Context) {
	defer p.wg.Done()
	for item := range p.workCh {
		p.processor.Process(ctx, item) //nolint:errcheck
		if item.Done != nil {
			item.Done.Done()
		}
	}
}

func (p *Pool) Submit(ctx context.Context, item WorkItem) error {
	select {
	case p.workCh <- item:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *Pool) Shutdown() {
	close(p.workCh)
	p.wg.Wait()
}

func (p *Pool) Workers() int { return p.numWorkers }
