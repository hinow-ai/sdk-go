<p align="center">
  <a href="https://hinow.ai">
    <img src="https://hinow.ai/logo.svg" alt="HINOW AI" width="200" />
  </a>
</p>

<h1 align="center">HINOW AI Go SDK</h1>

<p align="center">
  <strong>Official Go SDK for the HINOW AI Inference API</strong>
</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/hinow-ai/sdk-go"><img src="https://pkg.go.dev/badge/github.com/hinow-ai/sdk-go.svg" alt="Go Reference" /></a>
  <a href="https://github.com/hinow-ai/sdk-go/blob/main/LICENSE"><img src="https://img.shields.io/github/license/hinow-ai/sdk-go.svg" alt="license" /></a>
  <a href="https://goreportcard.com/report/github.com/hinow-ai/sdk-go"><img src="https://goreportcard.com/badge/github.com/hinow-ai/sdk-go" alt="Go Report Card" /></a>
</p>

<p align="center">
  <a href="https://hinow.ai">Website</a> •
  <a href="https://docs.hinow.ai">Documentation</a> •
  <a href="https://platform.hinow.ai">Get API Key</a>
</p>

---

Access **100+ AI models** through a single unified API. Generate text, images, audio, video, and embeddings with simple API calls.

## Installation

```bash
go get github.com/hinow-ai/sdk-go
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "github.com/hinow-ai/sdk-go/hinow_ai"
)

func main() {
    client := hinow_ai.NewClient("hi_xxx")

    response, err := client.Chat.Create(context.Background(), &hinow_ai.ChatCompletionRequest{
        Model: "deepseek-ai/deepseek-v3.2",
        Messages: []hinow.Message{
            {Role: "user", Content: "Hello!"},
        },
    })
    if err != nil {
        panic(err)
    }

    fmt.Println(response.Choices[0].Message.Content)
}
```

## Features

- **Chat Completions** - Text generation with LLMs
- **Function Calling** - Let AI call your functions
- **Vision** - Analyze images with AI
- **Image Generation** - Create images from text
- **Text-to-Speech** - Convert text to audio
- **Speech-to-Text** - Transcribe audio to text
- **Video Generation** - Create videos from text/images
- **Embeddings** - Generate text embeddings
- **Streaming** - Real-time response streaming

---

## Chat Completions

### Basic Chat

```go
temp := 0.7
maxTokens := 1024

response, err := client.Chat.Create(ctx, &hinow_ai.ChatCompletionRequest{
    Model: "deepseek-ai/deepseek-v3.2",
    Messages: []hinow.Message{
        {Role: "system", Content: "You are a helpful assistant."},
        {Role: "user", Content: "What is the capital of France?"},
    },
    Temperature: &temp,
    MaxTokens:   &maxTokens,
})

fmt.Println(response.Choices[0].Message.Content)
```

### Streaming

```go
chunks, errs := client.Chat.CreateStream(ctx, &hinow_ai.ChatCompletionRequest{
    Model: "deepseek-ai/deepseek-v3.2",
    Messages: []hinow.Message{
        {Role: "user", Content: "Tell me a story"},
    },
})

for chunk := range chunks {
    if len(chunk.Choices) > 0 {
        fmt.Print(chunk.Choices[0].Delta.Content)
    }
}

if err := <-errs; err != nil {
    panic(err)
}
```

### Vision (Image Analysis)

```go
response, err := client.Chat.Create(ctx, &hinow_ai.ChatCompletionRequest{
    Model: "google/gemma-3-27b-it",
    Messages: []hinow.Message{
        {
            Role: "user",
            Content: []hinow.ContentPart{
                {Type: "text", Text: "What's in this image?"},
                {Type: "image_url", ImageURL: &hinow_ai.ImageURL{URL: "https://example.com/image.jpg"}},
            },
        },
    },
})
```

---

## Function Calling

```go
// 1. Define your tools
tools := []hinow.Tool{
    {
        Type: "function",
        Function: hinow.ToolFunction{
            Name:        "get_weather",
            Description: "Get the current weather for a location",
            Parameters: map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "location": map[string]interface{}{
                        "type":        "string",
                        "description": "City name",
                    },
                },
                "required": []string{"location"},
            },
        },
    },
}

// 2. Send request with tools
response, err := client.Chat.Create(ctx, &hinow_ai.ChatCompletionRequest{
    Model: "deepseek-ai/deepseek-v3.2",
    Messages: []hinow.Message{
        {Role: "user", Content: "What is the weather in Paris?"},
    },
    Tools:      tools,
    ToolChoice: "auto",
})

// 3. Handle tool calls
if len(response.Choices[0].Message.ToolCalls) > 0 {
    for _, toolCall := range response.Choices[0].Message.ToolCalls {
        fmt.Printf("Function: %s\n", toolCall.Function.Name)
        fmt.Printf("Arguments: %s\n", toolCall.Function.Arguments)
    }
}
```

---

## Image Generation

### Text to Image

```go
response, err := client.Images.Generate(ctx, &hinow_ai.ImageRequest{
    Model:       "black-forest-labs/flux-1-schnell",
    Prompt:      "A beautiful sunset over mountains",
    AspectRatio: "16:9",
    OutputFormat: "jpeg",
})

fmt.Println(response.Data[0].URL)
```

### Image to Image

```go
response, err := client.Images.Edit(ctx, &hinow_ai.ImageEditRequest{
    Model:       "stability-ai/sd3-turbo",
    Prompt:      "Transform into cyberpunk style",
    Images:      []string{"https://example.com/photo.jpg"},
    AspectRatio: "1:1",
})

fmt.Println(response.Data[0].URL)
```

---

## Audio

### Text-to-Speech

```go
response, err := client.Audio.CreateSpeech(ctx, &hinow_ai.SpeechRequest{
    Model:       "inworld/tts-1.5-max",
    Input:       "Hello, welcome to HINOW AI!",
    VoiceID:     "Ashley",
    VoiceGender: "female",
    Language:    "English",
    OutputFormat: "mp3",
})

fmt.Println(response.AudioURL)
```

### Speech-to-Text

```go
response, err := client.Audio.CreateTranscription(ctx, &hinow_ai.TranscriptionRequest{
    Model:    "openai/whisper-large-v3",
    AudioURL: "https://example.com/audio.mp3",
    Language: "en",
})

fmt.Println(response.Text)
```

---

## Video Generation

```go
response, err := client.Video.Generate(ctx, &hinow_ai.VideoRequest{
    Model:       "runway/gen-3-alpha",
    Prompt:      "A rocket launching into space",
    AspectRatio: "16:9",
})

fmt.Println(response.Data[0].URL)
```

---

## Embeddings

```go
response, err := client.Embeddings.Create(ctx, &hinow_ai.EmbeddingsRequest{
    Model: "BAAI/bge-base-en-v1.5",
    Input: []string{"Hello world", "Goodbye world"},
})

fmt.Println(len(response.Data[0].Embedding)) // Vector dimensions
```

---

## Models

### List All Models

```go
models, err := client.Models.List(ctx, nil)

for _, model := range models.Data {
    fmt.Printf("%s: %s\n", model.ID, model.Name)
}
```

### Filter by Category

```go
imageModels, err := client.Models.List(ctx, &hinow_ai.ListOptions{
    Category: "text_to_image",
})
```

---

## Account

### Check Balance

```go
balance, err := client.GetBalance(ctx)
fmt.Printf("Balance: $%.2f\n", balance.Balance)
```

---

## Configuration

```go
client := hinow_ai.NewClient("hi_xxx",
    hinow.WithBaseURL("https://api.hinow.ai"),
    hinow.WithTimeout(120 * time.Second),
    hinow.WithHTTPClient(&http.Client{
        Transport: &http.Transport{
            MaxIdleConns: 10,
        },
    }),
)
```

### Environment Variables

```bash
export HINOW_API_KEY=hi_xxx
```

```go
// API key will be read from environment
client := hinow_ai.NewClient("")
```

---

## Error Handling

```go
response, err := client.Chat.Create(ctx, req)
if err != nil {
    if hinow.IsAuthenticationError(err) {
        fmt.Println("Invalid API key")
    } else if hinow.IsInsufficientBalanceError(err) {
        fmt.Println("Not enough credits")
    } else if hinow.IsRateLimitError(err) {
        fmt.Println("Rate limit exceeded, please retry")
    } else if hinow.IsInvalidRequestError(err) {
        fmt.Printf("Bad request: %v\n", err)
    } else if apiErr, ok := err.(*hinow.APIError); ok {
        fmt.Printf("API error [%d]: %s\n", apiErr.StatusCode, apiErr.Message)
    } else {
        fmt.Printf("Error: %v\n", err)
    }
    return
}
```

---

## Supported Models

HINOW provides access to 100+ models across multiple providers:

| Category | Example Models |
|----------|---------------|
| **Chat/LLM** | DeepSeek V3, Gemma 3, Llama 3.3, Qwen 2.5 |
| **Image Generation** | FLUX, Stable Diffusion 3, DALL-E 3 |
| **Text-to-Speech** | ElevenLabs, OpenAI TTS, Inworld |
| **Speech-to-Text** | Whisper Large V3 |
| **Video** | Runway Gen-3, Kling, Minimax |
| **Embeddings** | BGE, E5, OpenAI Embeddings |

[View all models →](https://hinow.ai/models)

---

## Links

- [Website](https://hinow.ai)
- [Documentation](https://docs.hinow.ai)
- [API Reference](https://docs.hinow.ai/api)
- [Get API Key](https://platform.hinow.ai)
- [GitHub](https://github.com/hinow-ai/sdk-go)

---

## License

MIT © [HINOW AI](https://hinow.ai)
