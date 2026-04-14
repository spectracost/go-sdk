package spectracost

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"
)

const (
	maxBufferBytes   = 10 * 1024 * 1024 // 10 MB
	maxBatchSize     = 100
	flushInterval    = 1 * time.Second
	maxRetryDelay    = 60 * time.Second
	shutdownDrainMax = 5 * time.Second
)

// transport is the background batcher that POSTs events to the ingestion
// endpoint. It never blocks the caller and never propagates errors.
type transport struct {
	endpoint string
	apiKey   string
	logger   *slog.Logger

	events chan UsageEvent
	done   chan struct{}
	wg     sync.WaitGroup

	mu          sync.Mutex
	bufferBytes int
	retryDelay  time.Duration
}

// allTransports tracks every live transport so tests can shut them all
// down between cases. Never used from production code.
var (
	allTransportsMu sync.Mutex
	allTransports   = map[*transport]struct{}{}
)

func newTransport(endpoint, apiKey string) *transport {
	if endpoint == "" {
		endpoint = defaultEndpoint
	}
	t := &transport{
		endpoint:   endpoint + "/v1/events",
		apiKey:     apiKey,
		logger:     slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})),
		events:     make(chan UsageEvent, 1024),
		done:       make(chan struct{}),
		retryDelay: time.Second,
	}
	t.wg.Add(1)
	go t.run()

	allTransportsMu.Lock()
	allTransports[t] = struct{}{}
	allTransportsMu.Unlock()

	return t
}

// enqueue adds an event to the send queue. Never blocks the caller beyond
// the channel send; channel is buffered at 1024 so a slow backend only
// affects the transport goroutine.
func (t *transport) enqueue(event UsageEvent) {
	select {
	case t.events <- event:
	default:
		// Buffer full - drop oldest by trying to dequeue one then enqueue.
		select {
		case <-t.events:
		default:
		}
		select {
		case t.events <- event:
		default:
		}
	}
}

// stop signals the background goroutine to exit. It does NOT wait; the
// goroutine drains its batch on exit but callers can move on immediately.
func (t *transport) stop() {
	select {
	case <-t.done:
		return
	default:
	}
	close(t.done)
	allTransportsMu.Lock()
	delete(allTransports, t)
	allTransportsMu.Unlock()
}

func (t *transport) run() {
	defer t.wg.Done()
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	var batch []UsageEvent
	flush := func() {
		if len(batch) == 0 {
			return
		}
		t.sendBatch(batch)
		batch = nil
	}

	for {
		select {
		case <-t.done:
			// Drain whatever is buffered in the channel, then flush once.
			for {
				select {
				case ev := <-t.events:
					batch = append(batch, ev)
					if len(batch) >= maxBatchSize {
						flush()
					}
				default:
					flush()
					return
				}
			}
		case ev := <-t.events:
			batch = append(batch, ev)
			if len(batch) >= maxBatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func (t *transport) sendBatch(batch []UsageEvent) {
	payload, err := json.Marshal(batch)
	if err != nil {
		t.logger.Debug("marshal failed", "err", err)
		return
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, t.endpoint, bytes.NewReader(payload))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+t.apiKey)
	req.Header.Set("User-Agent", fmt.Sprintf("spectracost-sdk-go/%s", sdkVersion))

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.logger.Debug("post failed", "err", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		t.logger.Debug("ingest non-2xx", "status", resp.StatusCode)
	}
}

// shutdownAllActiveTransports stops every live transport. Exported within
// the package for tests; never called from production code paths.
func shutdownAllActiveTransports() {
	allTransportsMu.Lock()
	ts := make([]*transport, 0, len(allTransports))
	for t := range allTransports {
		ts = append(ts, t)
	}
	allTransportsMu.Unlock()
	for _, t := range ts {
		t.stop()
	}
}
