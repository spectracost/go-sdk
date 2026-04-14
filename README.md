# spectracost-go

Go SDK for [Spectracost](https://spectracost.com) AI cost observability.
Wraps an OpenAI or Anthropic client once and every call is tracked
automatically.

```bash
go get github.com/spectracost/go-sdk
```

## OpenAI

```go
package main

import (
    "context"

    openai "github.com/sashabaranov/go-openai"
    spc "github.com/spectracost/go-sdk"
)

func main() {
    client := spc.InstrumentOpenAI(
        openai.NewClient("sk-..."),
        spc.Options{
            APIKey:  "sprc_...",
            Team:    "search",
            Service: "query-rewriter",
        },
    )

    resp, err := client.CreateChatCompletion(context.Background(), openai.ChatCompletionRequest{
        Model:    openai.GPT4oMini,
        Messages: []openai.ChatCompletionMessage{{Role: "user", Content: "Hello!"}},
    })
    _, _ = resp, err
}
```

## Per-call attribution

```go
ctx = spc.WithAttribution(ctx, spc.Attribution{
    Feature:    "semantic-search",
    CustomerID: "cust_abc",
})
resp, err := client.CreateChatCompletion(ctx, req)
```

## Any OpenAI-compatible provider

Point the client at Groq, DeepSeek, Together, Mistral, xAI, OpenRouter,
Fireworks, or the Spectracost proxy; the SDK auto-detects the provider
from the client's base URL.

```go
config := openai.DefaultConfig("gsk_...")
config.BaseURL = "https://api.groq.com/openai/v1"
base := openai.NewClientWithConfig(config)

client := spc.InstrumentOpenAI(base, spc.Options{APIKey: "sprc_..."})
// Events attributed as provider="groq".
```

## License

MIT
