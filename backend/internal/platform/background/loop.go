package background

import (
	"context"
	"sync"
	"time"
)

const pollInterval = 15 * time.Second

func Loop(ctx context.Context, workers int, due <-chan struct{}, drain func(worker int)) {
	Once(workers, func(worker int) {
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()
		for {
			drain(worker)
			select {
			case <-ctx.Done():
				return
			case <-due:
			case <-ticker.C:
			}
		}
	})
}

func Once(workers int, drain func(worker int)) {
	var group sync.WaitGroup
	for worker := range workers {
		group.Go(func() { drain(worker) })
	}
	group.Wait()
}
