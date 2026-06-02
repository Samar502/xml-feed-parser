package worker

import (
	"context"
	"fmt"
	"sync"
)

type DispatchTask struct {
	ID  string
	URL string
}

type Dispatcher struct {
	pool *Pool
}

func NewDispatcher(pool *Pool) *Dispatcher {
	return &Dispatcher{pool: pool}
}

func (d *Dispatcher) Dispatch(ctx context.Context, jobID string, tasks []DispatchTask) error {
	var wg sync.WaitGroup

	for i, t := range tasks {
		wg.Add(1)
		err := d.pool.Submit(ctx, WorkItem{
			JobID:  jobID,
			TaskID: t.ID,
			URL:    t.URL,
			Done:   &wg,
		})
		if err != nil {
			wg.Done()
			wg.Wait()
			return fmt.Errorf("dispatch cancelled after %d/%d tasks: %w", i, len(tasks), err)
		}
	}

	wg.Wait()
	return nil
}
