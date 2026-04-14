package spectracost

import "testing"

func TestDetectProvider_ExplicitWins(t *testing.T) {
	got := detectProvider("https://api.groq.com/openai/v1", "custom", "openai")
	if got != "custom" {
		t.Fatalf("detectProvider() = %q, want %q", got, "custom")
	}
}

func TestDetectProvider_Host(t *testing.T) {
	cases := map[string]string{
		"https://api.openai.com/v1":              "openai",
		"https://api.anthropic.com":              "anthropic",
		"https://api.deepseek.com/v1":            "deepseek",
		"https://api.groq.com/openai/v1":         "groq",
		"https://api.together.xyz/v1":            "together",
		"https://api.mistral.ai/v1":              "mistral",
		"https://api.x.ai/v1":                    "xai",
		"https://openrouter.ai/api/v1":           "openrouter",
		"https://api.fireworks.ai/inference/v1":  "fireworks",
		"https://generativelanguage.googleapis.com": "google",
		"https://api.cohere.com":                 "cohere",
	}
	for url, want := range cases {
		if got := detectProvider(url, "", "openai"); got != want {
			t.Errorf("detectProvider(%q) = %q, want %q", url, got, want)
		}
	}
}

func TestDetectProvider_SpectracostProxyPath(t *testing.T) {
	got := detectProvider("https://spectracost.com/proxy/v1/deepseek/v1", "", "openai")
	if got != "deepseek" {
		t.Fatalf("detectProvider() = %q, want %q", got, "deepseek")
	}
}

func TestDetectProvider_SpectracostProxyPath_SkipsSprcSegment(t *testing.T) {
	// sprc_-prefixed segments are path-embedded API keys, not providers.
	// The fallback should reject them and fall through to host matching.
	got := detectProvider(
		"https://spectracost.com/proxy/v1/together/sprc_abc123/v1",
		"",
		"openai",
	)
	if got != "together" {
		t.Fatalf("detectProvider() = %q, want %q", got, "together")
	}
}

func TestDetectProvider_FallsBackToClassHint(t *testing.T) {
	if got := detectProvider("", "", "anthropic"); got != "anthropic" {
		t.Fatalf("detectProvider() = %q, want %q", got, "anthropic")
	}
	if got := detectProvider("", "", "openai"); got != "openai" {
		t.Fatalf("detectProvider() = %q, want %q", got, "openai")
	}
}
