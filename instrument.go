package spectracost

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// instrumentedConfig holds the shared state between a wrapped client and
// its background transport. Kept package-private: callers interact via
// InstrumentOpenAI / InstrumentAnthropic.
type instrumentedConfig struct {
	transport *transport
	defaults  Attribution
	tags      map[string]string
}

func newInstrumentedConfig(opts Options) *instrumentedConfig {
	env := opts.Environment
	if env == "" {
		env = "production"
	}
	return &instrumentedConfig{
		transport: newTransport(opts.Endpoint, opts.APIKey),
		defaults: Attribution{
			Team:        opts.Team,
			Service:     opts.Service,
			Feature:     opts.Feature,
			Environment: env,
			CustomerID:  opts.CustomerID,
		},
		tags: opts.Tags,
	}
}

// emit fills in the attribution tags from context + defaults, stamps the
// provider, and queues the event for background transport.
func (c *instrumentedConfig) emit(ctx context.Context, provider string, e UsageEvent) {
	defer func() {
		// Never propagate instrumentation panics into the caller.
		_ = recover()
	}()

	override := attributionFromContext(ctx)
	e.ID = uuid.New()
	e.Timestamp = time.Now().UTC()
	e.Provider = provider
	if e.TotalTokens == 0 {
		e.TotalTokens = e.InputTokens + e.OutputTokens
	}
	e.Team = pickNonEmpty(override.Team, c.defaults.Team)
	e.Service = pickNonEmpty(override.Service, c.defaults.Service)
	e.Feature = pickNonEmpty(override.Feature, c.defaults.Feature)
	e.Environment = pickNonEmpty(override.Environment, c.defaults.Environment)
	e.CustomerID = pickNonEmpty(override.CustomerID, c.defaults.CustomerID)
	e.Tags = c.tags
	if e.Status == "" {
		e.Status = "success"
	}

	c.transport.enqueue(e)
}

// errorClass returns a short string label for an error's dynamic type.
// Used as UsageEvent.ErrorCode for errored calls.
func errorClass(err error) string {
	if err == nil {
		return ""
	}
	// Keep it short and never panic on unusual types.
	type named interface{ Error() string }
	if _, ok := err.(named); ok {
		return "error"
	}
	return "error"
}
