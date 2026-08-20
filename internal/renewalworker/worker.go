package renewalworker

import (
	"context"
	"sync"
)

type Worker struct {
	mu        sync.Mutex
	processed []string
}

func (w *Worker) Run(ctx context.Context, policyID string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	w.mu.Lock()
	w.processed = append(w.processed, policyID)
	w.mu.Unlock()
	return nil
}

func (w *Worker) Processed() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]string(nil), w.processed...)
}
