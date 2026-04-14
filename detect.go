package spectracost

import (
	"net/url"
	"strings"
)

var providerByHost = map[string]string{
	"api.openai.com":                     "openai",
	"api.anthropic.com":                  "anthropic",
	"generativelanguage.googleapis.com":  "google",
	"api.cohere.com":                     "cohere",
	"api.deepseek.com":                   "deepseek",
	"api.groq.com":                       "groq",
	"api.together.xyz":                   "together",
	"api.mistral.ai":                     "mistral",
	"api.x.ai":                           "xai",
	"openrouter.ai":                      "openrouter",
	"api.fireworks.ai":                   "fireworks",
}

// detectProvider returns the canonical provider name for a client. See
// sdk/SPEC.md § "Provider auto-detection" for the resolution order.
func detectProvider(baseURL, explicit, classHint string) string {
	if explicit != "" {
		return explicit
	}
	if baseURL != "" {
		if p := providerFromSpectracostPath(baseURL); p != "" {
			return p
		}
		if p := providerFromHost(baseURL); p != "" {
			return p
		}
	}
	if classHint != "" {
		return classHint
	}
	return "openai"
}

func providerFromSpectracostPath(rawURL string) string {
	const marker = "/proxy/v1/"
	idx := strings.Index(rawURL, marker)
	if idx < 0 {
		return ""
	}
	tail := rawURL[idx+len(marker):]
	parts := strings.Split(tail, "/")
	for _, seg := range parts {
		if seg == "" {
			continue
		}
		if strings.HasPrefix(seg, "sprc_") {
			return ""
		}
		return seg
	}
	return ""
}

func providerFromHost(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return ""
	}
	for known, name := range providerByHost {
		if host == known || strings.HasSuffix(host, "."+known) {
			return name
		}
	}
	return ""
}
