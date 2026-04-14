package spectracost

import (
	"context"
	"time"

	openai "github.com/sashabaranov/go-openai"
)

// OpenAIClient wraps *openai.Client and intercepts CreateChatCompletion
// and CreateEmbeddings to capture usage telemetry. It embeds the original
// client so callers can use any unwrapped method as a drop-in.
type OpenAIClient struct {
	*openai.Client
	cfg      *instrumentedConfig
	provider string
}

// InstrumentOpenAI wraps an *openai.Client with Spectracost telemetry.
func InstrumentOpenAI(client *openai.Client, opts Options) *OpenAIClient {
	if opts.APIKey == "" {
		panic("spectracost: instrument requires Options.APIKey")
	}
	cfg := newInstrumentedConfig(opts)
	provider := detectProvider(openAIClientBaseURL(client), opts.Provider, "openai")
	return &OpenAIClient{Client: client, cfg: cfg, provider: provider}
}

// CreateChatCompletion forwards the request to the underlying client and
// emits a UsageEvent with the model, token counts, and latency.
func (c *OpenAIClient) CreateChatCompletion(
	ctx context.Context,
	req openai.ChatCompletionRequest,
) (openai.ChatCompletionResponse, error) {
	start := time.Now()
	resp, err := c.Client.CreateChatCompletion(ctx, req)
	latencyMs := uint32(time.Since(start).Milliseconds())

	if err != nil {
		c.emit(ctx, UsageEvent{
			Model:     req.Model,
			Endpoint:  "chat.completions",
			LatencyMs: latencyMs,
			Status:    "error",
			ErrorCode: errorClass(err),
		})
		return resp, err
	}

	c.emit(ctx, UsageEvent{
		Model:        req.Model,
		Endpoint:     "chat.completions",
		InputTokens:  uint32(resp.Usage.PromptTokens),
		OutputTokens: uint32(resp.Usage.CompletionTokens),
		LatencyMs:    latencyMs,
		Status:       "success",
	})
	return resp, nil
}

// CreateEmbeddings forwards the request to the underlying client and
// emits a UsageEvent with token counts.
func (c *OpenAIClient) CreateEmbeddings(
	ctx context.Context,
	req openai.EmbeddingRequestConverter,
) (openai.EmbeddingResponse, error) {
	start := time.Now()
	resp, err := c.Client.CreateEmbeddings(ctx, req)
	latencyMs := uint32(time.Since(start).Milliseconds())

	model := string(req.Convert().Model)

	if err != nil {
		c.emit(ctx, UsageEvent{
			Model:     model,
			Endpoint:  "embeddings",
			LatencyMs: latencyMs,
			Status:    "error",
			ErrorCode: errorClass(err),
		})
		return resp, err
	}

	c.emit(ctx, UsageEvent{
		Model:       model,
		Endpoint:    "embeddings",
		InputTokens: uint32(resp.Usage.PromptTokens),
		LatencyMs:   latencyMs,
		Status:      "success",
	})
	return resp, nil
}

func (c *OpenAIClient) emit(ctx context.Context, e UsageEvent) {
	c.cfg.emit(ctx, c.provider, e)
}

// openAIClientBaseURL reads the (unexported) base URL from an openai
// client via a best-effort heuristic. The go-openai library stores config
// privately, so we only detect providers when the caller builds the
// client with a non-default config via openai.NewClientWithConfig.
//
// For clients built with openai.NewClient(token), we can't see the
// base URL and fall back to "openai".
func openAIClientBaseURL(_ *openai.Client) string {
	// The library exposes no accessor. Callers using a custom base URL
	// should pass Options.Provider explicitly, or use the Spectracost
	// proxy path pattern which we'll detect on the next update when
	// go-openai adds a public BaseURL accessor.
	return ""
}
