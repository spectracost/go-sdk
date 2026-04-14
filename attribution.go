package spectracost

import "context"

// attributionKey is a typed key so consumers can't collide with our value.
type attributionKey struct{}

// WithAttribution returns a derived context that carries the attribution
// tags. Tags with empty values do not override the client-level defaults.
// Nested contexts merge: inner fields win over outer, both win over the
// client defaults.
//
//	ctx = spc.WithAttribution(ctx, spc.Attribution{Feature: "search"})
//	resp, err := client.CreateChatCompletion(ctx, req)
func WithAttribution(ctx context.Context, a Attribution) context.Context {
	existing, _ := ctx.Value(attributionKey{}).(Attribution)
	merged := Attribution{
		Team:        pickNonEmpty(a.Team, existing.Team),
		Service:     pickNonEmpty(a.Service, existing.Service),
		Feature:     pickNonEmpty(a.Feature, existing.Feature),
		Environment: pickNonEmpty(a.Environment, existing.Environment),
		CustomerID:  pickNonEmpty(a.CustomerID, existing.CustomerID),
	}
	return context.WithValue(ctx, attributionKey{}, merged)
}

// attributionFromContext reads the current attribution, if any.
func attributionFromContext(ctx context.Context) Attribution {
	if ctx == nil {
		return Attribution{}
	}
	v, _ := ctx.Value(attributionKey{}).(Attribution)
	return v
}

func pickNonEmpty(preferred, fallback string) string {
	if preferred != "" {
		return preferred
	}
	return fallback
}
