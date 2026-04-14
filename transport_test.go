package spectracost

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

type capturedEvents struct {
	mu     sync.Mutex
	events []map[string]any
}

func (c *capturedEvents) all() []map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]map[string]any, len(c.events))
	copy(out, c.events)
	return out
}

// newTestServer spins up an httptest.Server that records posted events.
// Returns the server URL and a handle to read captured events.
func newTestServer(t *testing.T) (string, *capturedEvents) {
	t.Helper()
	capture := &capturedEvents{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "only POST", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		var events []map[string]any
		if err := json.Unmarshal(body, &events); err == nil {
			capture.mu.Lock()
			capture.events = append(capture.events, events...)
			capture.mu.Unlock()
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	t.Cleanup(func() {
		server.Close()
		shutdownAllActiveTransports()
	})
	return server.URL, capture
}

func waitForEvents(t *testing.T, capture *capturedEvents, n int) []map[string]any {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		events := capture.all()
		if len(events) >= n {
			return events
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %d events; got %d", n, len(capture.all()))
	return nil
}

func TestTransport_EnqueueAndFlush(t *testing.T) {
	url, capture := newTestServer(t)

	tp := newTransport(url, "sprc_test")
	defer tp.stop()

	tp.enqueue(UsageEvent{
		ID:           uuid.New(),
		Timestamp:    time.Now(),
		Provider:     "openai",
		Model:        "gpt-4o-mini",
		Endpoint:     "chat.completions",
		InputTokens:  120,
		OutputTokens: 45,
		Status:       "success",
	})

	events := waitForEvents(t, capture, 1)
	if got := events[0]["provider"]; got != "openai" {
		t.Fatalf("provider = %v, want openai", got)
	}
}

func TestTransport_DoesNotBlockOnDeadEndpoint(t *testing.T) {
	tp := newTransport("http://127.0.0.1:1", "sprc_test")
	defer tp.stop()

	done := make(chan struct{})
	go func() {
		for i := 0; i < 50; i++ {
			tp.enqueue(UsageEvent{Provider: "openai", Status: "success"})
		}
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("enqueue blocked on dead endpoint")
	}
}

func TestSendBatchUsesBearerToken(t *testing.T) {
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()
	defer shutdownAllActiveTransports()

	tp := newTransport(server.URL, "sprc_test_key")
	defer tp.stop()

	tp.sendBatch([]UsageEvent{{
		ID:       uuid.New(),
		Provider: "openai",
		Model:    "gpt-4o-mini",
		Endpoint: "chat.completions",
		Status:   "success",
	}})

	if want := "Bearer sprc_test_key"; gotAuth != want {
		t.Fatalf("Authorization = %q, want %q", gotAuth, want)
	}
}

// Sanity: ensure UsageEvent marshals to the wire-format JSON keys.
func TestUsageEventJSONKeys(t *testing.T) {
	ev := UsageEvent{
		Provider:     "openai",
		Model:        "gpt-4o-mini",
		Endpoint:     "chat.completions",
		InputTokens:  10,
		OutputTokens: 5,
		TotalTokens:  15,
		LatencyMs:    100,
		Status:       "success",
		Team:         "search",
	}
	body, err := json.Marshal(ev)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, want := range []string{
		`"provider":"openai"`,
		`"input_tokens":10`,
		`"output_tokens":5`,
		`"total_tokens":15`,
		`"team":"search"`,
		`"endpoint":"chat.completions"`,
	} {
		if !bytes.Contains(body, []byte(want)) {
			t.Errorf("missing %q in %s", want, body)
		}
	}
}
