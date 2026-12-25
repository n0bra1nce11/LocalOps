package httpapi

import (
	"context"
	"encoding/json"
	"sync"
	"time"
)

// systemStreamHub collects once while streams are connected and distributes the
// latest immutable SSE frame. Slow readers receive the newest frame only.
type systemStreamHub struct {
	mu          sync.Mutex
	subscribers map[chan []byte]struct{}
	latest      []byte
	cancel      context.CancelFunc
	generation  uint64
	collector   SystemCollector
	interval    time.Duration
	shutdown    <-chan struct{}
	errors      *readErrorReporter
}

func newSystemStreamHub(collector SystemCollector, interval time.Duration, shutdown <-chan struct{}, errors *readErrorReporter) *systemStreamHub {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	return &systemStreamHub{collector: collector, interval: interval, shutdown: shutdown, errors: errors, subscribers: make(map[chan []byte]struct{})}
}

func (h *systemStreamHub) subscribe() chan []byte {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch := make(chan []byte, 1)
	h.subscribers[ch] = struct{}{}
	if h.latest != nil {
		ch <- h.latest
	}
	if h.cancel == nil {
		ctx, cancel := context.WithCancel(context.Background())
		h.cancel = cancel
		h.generation++
		go h.run(ctx, h.generation)
	}
	return ch
}

func (h *systemStreamHub) unsubscribe(ch chan []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subscribers, ch)
	if len(h.subscribers) == 0 && h.cancel != nil {
		h.cancel()
		h.cancel = nil
		h.latest = nil
	}
}

func (h *systemStreamHub) run(ctx context.Context, generation uint64) {
	h.collect(ctx, generation)
	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-h.shutdown:
			return
		case <-ticker.C:
			h.collect(ctx, generation)
		}
	}
}

func (h *systemStreamHub) collect(ctx context.Context, generation uint64) {
	if ctx.Err() != nil {
		return
	}
	sampleCtx, cancel := context.WithTimeout(ctx, h.interval)
	snapshot, err := h.collector.Snapshot(sampleCtx)
	cancel()
	if ctx.Err() != nil {
		return
	}
	var frame []byte
	if err != nil {
		h.errors.Record(ctx, "system")
		frame = []byte("event: unavailable\ndata: {}\n\n")
	} else if payload, marshalErr := json.Marshal(snapshot); marshalErr != nil {
		frame = []byte("event: unavailable\ndata: {}\n\n")
	} else {
		frame = append(append([]byte("event: system\ndata: "), payload...), '\n', '\n')
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if generation != h.generation || ctx.Err() != nil {
		return
	}
	h.latest = frame
	for ch := range h.subscribers {
		select {
		case ch <- frame:
		default:
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- frame:
			default:
			}
		}
	}
}
