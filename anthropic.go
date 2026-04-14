package spectracost

import (
	"context"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

// AnthropicClient wraps the official Anthropic Go client and intercepts
// Messages.New to capture usage telemetry. Any unwrapped method is
// available via the embedded *anthropic.Client pointer.
type AnthropicClient struct {
	*anthropic.Client
	cfg      *instrumentedConfig
	provider string
}

// InstrumentAnthropic wraps an Anthropic client with Spectracost telemetry.
func InstrumentAnthropic(client *anthropic.Client, opts Options) *AnthropicClient {
	if opts.APIKey == "" {
		panic("spectracost: instrument requires Options.APIKey")
	}
	cfg := newInstrumentedConfig(opts)
	provider := detectProvider("", opts.Provider, "anthropic")
	return &AnthropicClient{Client: client, cfg: cfg, provider: provider}
}

// Messages returns a wrapped messages service that tracks usage on each
// New() call. Use this instead of the embedded client.Messages to get
// telemetry capture.
func (c *AnthropicClient) Messages() *AnthropicMessages {
	return &AnthropicMessages{parent: c}
}

// AnthropicMessages wraps the Messages service for telemetry.
type AnthropicMessages struct {
	parent *AnthropicClient
}

// New calls the underlying Messages.New and emits a telemetry event.
func (m *AnthropicMessages) New(
	ctx context.Context,
	params anthropic.MessageNewParams,
) (*anthropic.Message, error) {
	start := time.Now()
	resp, err := m.parent.Client.Messages.New(ctx, params)
	latencyMs := uint32(time.Since(start).Milliseconds())

	model := string(params.Model)
	if resp != nil && resp.Model != "" {
		model = string(resp.Model)
	}

	if err != nil {
		m.parent.cfg.emit(ctx, m.parent.provider, UsageEvent{
			Model:     model,
			Endpoint:  "messages",
			LatencyMs: latencyMs,
			Status:    "error",
			ErrorCode: errorClass(err),
		})
		return resp, err
	}

	var inputTokens, outputTokens, cached uint32
	if resp != nil {
		inputTokens = uint32(resp.Usage.InputTokens)
		outputTokens = uint32(resp.Usage.OutputTokens)
		cached = uint32(resp.Usage.CacheReadInputTokens)
	}

	m.parent.cfg.emit(ctx, m.parent.provider, UsageEvent{
		Model:        model,
		Endpoint:     "messages",
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		CachedTokens: cached,
		LatencyMs:    latencyMs,
		Status:       "success",
	})
	return resp, nil
}
