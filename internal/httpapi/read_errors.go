package httpapi

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"localops/internal/store"
)

const readErrorCooldown = 5 * time.Minute

// readErrorReporter records a generic, bounded read failure per module. A
// target-specific read error does not imply the whole module is unavailable.
type readErrorReporter struct {
	mu    sync.Mutex
	last  map[string]time.Time
	write AuditWriter
	now   func() time.Time
}

func newReadErrorReporter(write AuditWriter, now func() time.Time) *readErrorReporter {
	return &readErrorReporter{last: make(map[string]time.Time), write: write, now: now}
}

func (r *readErrorReporter) Record(requestCtx context.Context, module string) {
	if r.write == nil || requestCtx.Err() != nil {
		return
	}
	at := r.now()
	r.mu.Lock()
	if last, ok := r.last[module]; ok && at.Sub(last) < readErrorCooldown {
		r.mu.Unlock()
		return
	}
	r.last[module] = at
	r.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := r.write(ctx, store.Event{At: at.UTC(), Type: "read_error", Module: module, Outcome: "failed"}); err != nil {
		r.mu.Lock()
		if r.last[module].Equal(at) {
			delete(r.last, module)
		}
		r.mu.Unlock()
		slog.Warn("read error audit failed", "module", module, "error", err)
	}
}
