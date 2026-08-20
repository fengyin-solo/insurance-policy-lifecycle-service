package renewalworker

import (
	"context"
	"sync"
)

type Worker struct {
	mu        sync.Mutex
	processed []string
	request   context.Context
}

func (w *Worker) Bind(ctx context.Context) { w.request = ctx }

func (w *Worker) Run(policyID string) error {
	select {
	case <-w.request.Done():
		return w.request.Err()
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
