// Package spectracost is the Go SDK for Spectracost AI cost observability.
//
// Usage:
//
//	client := spectracost.InstrumentOpenAI(
//	    openai.NewClient("sk-..."),
//	    spectracost.Options{APIKey: "sprc_..."},
//	)
//	resp, err := client.CreateChatCompletion(ctx, req)
package spectracost

import (
	"time"

	"github.com/google/uuid"
)

// Options configures an instrumented client.
type Options struct {
	// APIKey is the Spectracost key that begins with sprc_.
	APIKey string

	// Endpoint overrides the default ingestion URL. Empty = hosted.
	Endpoint string

	// Provider overrides auto-detection. One of openai, anthropic, google,
	// cohere, groq, deepseek, together, mistral, xai, openrouter, fireworks,
	// or any custom label.
	Provider string

	// Attribution defaults. Can be overridden per-call via WithAttribution.
	Team        string
	Service     string
	Feature     string
	Environment string
	CustomerID  string

	// Tags are custom string tags applied to every event.
	Tags map[string]string
}

// Attribution tags apply to a single call scope via WithAttribution.
// Any non-empty field overrides the client-level default.
type Attribution struct {
	Team        string
	Service     string
	Feature     string
	Environment string
	CustomerID  string
}

// UsageEvent is the wire format serialized to the ingestion endpoint.
// Matches sdk/SPEC.md exactly so all SDKs produce the same JSON.
type UsageEvent struct {
	ID                 uuid.UUID         `json:"id"`
	Timestamp          time.Time         `json:"timestamp"`
	Provider           string            `json:"provider"`
	Model              string            `json:"model"`
	ModelVersion       string            `json:"model_version,omitempty"`
	Endpoint           string            `json:"endpoint"`
	InputTokens        uint32            `json:"input_tokens"`
	OutputTokens       uint32            `json:"output_tokens"`
	TotalTokens        uint32            `json:"total_tokens"`
	CachedTokens       uint32            `json:"cached_tokens,omitempty"`
	LatencyMs          uint32            `json:"latency_ms"`
	TimeToFirstTokenMs uint32            `json:"time_to_first_token_ms,omitempty"`
	Status             string            `json:"status"`
	ErrorCode          string            `json:"error_code,omitempty"`
	Team               string            `json:"team,omitempty"`
	Service            string            `json:"service,omitempty"`
	Feature            string            `json:"feature,omitempty"`
	Environment        string            `json:"environment,omitempty"`
	CustomerID         string            `json:"customer_id,omitempty"`
	Tags               map[string]string `json:"tags,omitempty"`
	IdempotencyKey     string            `json:"idempotency_key,omitempty"`
	ProviderRequestID  string            `json:"provider_request_id,omitempty"`
}

const (
	defaultEndpoint = "https://spectracost.com/ingest"
	sdkVersion      = "0.1.0"
)
