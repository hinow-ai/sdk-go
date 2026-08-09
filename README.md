# HINOW Go SDK

Official Go SDK for the [HINOW AI API](https://hinow.ai).

The API speaks the OpenAI protocol, so the shape of these calls is the one you
already know.

## Requirements

- Go 1.21 or newer

## Installation

```bash
go get github.com/hinow-ai/sdk-go/v2
```

The `/v2` is part of the module path, not a typo: Go requires it from major
version 2 onwards, and `go get` refuses the tag without it.

The import path carries the major version and the package name:

```go
import hinow "github.com/hinow-ai/sdk-go/v2/hinow_ai"
```

Keep the key in the environment and the client finds it on its own:

```bash
export HINOW_API_KEY="hi_your_key_here"
```

## First call

```go
package main

import (
	"context"
	"fmt"
	"log"

	hinow "github.com/hinow-ai/sdk-go/v2/hinow_ai"
)

func main() {
	ctx := context.Background()
	client := hinow.NewClient("") // empty reads HINOW_API_KEY

	answer, err := client.Chat.Completions().Create(ctx, &hinow.ChatCompletionRequest{
		Model:    "hinow/himax",
		Messages: []hinow.Message{{Role: "user", Content: "Explain what an API is in one paragraph."}},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(answer.Choices[0].Message.Text())
}
```

Read the answer through `Message.Text()`. `Content` is an `interface{}`, so a
type assertion to `string` works only when the answer is plain text.

The `hinow/` prefix is part of the model name. Sending `himax` instead of
`hinow/himax` answers `404 model_not_found`.

Optional fields are pointers, so "unset" and "zero" stay apart. `hinow.Int` and
`hinow.Float` are the shorthand:

```go
&hinow.ChatCompletionRequest{
	Model:       "hinow/himax",
	Messages:    messages,
	MaxTokens:   hinow.Int(500),
	Temperature: hinow.Float(0.2),
}
```

## Streaming

`CreateStream` returns a channel of chunks and a channel of errors. Each chunk
carries `Delta` — the new fragment — not the answer so far.

```go
chunks, errs := client.Chat.Completions().CreateStream(ctx, req)

for chunk := range chunks {
	if len(chunk.Choices) > 0 {
		fmt.Print(chunk.Choices[0].Delta.Content)
	}
}

if err := <-errs; err != nil {
	log.Fatal(err)
}
```

Always read `errs` after the loop: a failure mid-stream shows up there and
nowhere else.

## Web search

Answers on the spot, US$ 0.005 per call.

```go
search, err := client.Tools.Search(ctx, &hinow.SearchRequest{
	Query:   "best beaches in northeast Brazil",
	Type:    hinow.SearchTypeSearch,
	Country: "br",
	Lang:    "pt-br",
})

for _, hit := range search.Results {
	fmt.Printf("%d. %s\n   %s\n", hit.Position, hit.Title, hit.URL)
}
```

Nine types are available as constants. Which fields are filled depends on the
type:

| Type | Each result carries |
| --- | --- |
| `SearchTypeSearch`, `Scholar`, `Patents` | `Position`, `Title`, `URL`, `Snippet` |
| `SearchTypeNews` | the above plus `Source`, `Date`, `ImageURL` |
| `SearchTypeImages` | `Link`, `ImageURL`, `ThumbnailURL`, `Width`, `Height` |
| `SearchTypeVideos` | `Channel`, `Duration`, `Date`, `ThumbnailURL` |
| `SearchTypePlaces` | `Address`, `Category`, `Phone`, `Website`, `Rating` |
| `SearchTypeShopping` | `Price`, `Delivery`, `Rating`, `Source` |
| `SearchTypeAutocomplete` | `Suggestions`; `Results` stays empty |

## Website contacts

This one crawls, so it runs as a job.

```go
job, err := client.Tools.WebsiteContactsAndWait(ctx,
	&hinow.WebsiteContactsRequest{
		Websites:        []string{"https://example.com"},
		MaxDepth:        2,
		MaxLinksPerPage: 10,
	}, nil)

for _, contact := range job.Result.Items {
	fmt.Printf("%s: %s (%s)\n", contact.Type, contact.Value, contact.SourceURL)
}
```

To drive the loop yourself, use `WebsiteContacts` and follow it with
`Tools.Jobs.Retrieve(ctx, job.JobID)`. Mind the field name: it is `job_id`, not
`id`.

## Agents

Assistants, threads and runs, in the OpenAI shape. The model decides when to
call your functions; the run stops, you execute, you hand the result back.

```go
assistant, err := client.Beta.Assistants.Create(ctx, &hinow.AssistantRequest{
	Model:        "hinow/himax",
	Name:         "Support",
	Instructions: "Check the order before stating any status.",
	Tools: []hinow.Tool{
		hinow.NewTool("get_order", "Look up an order by code.", map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"code": map[string]interface{}{"type": "string"},
			},
			"required": []string{"code"},
		}),
	},
})

thread, _ := client.Beta.Threads.Create(ctx)
client.Beta.Threads.Messages.Create(ctx, thread.ID, "Has order A-1002 arrived?", "user")

run, err := client.Beta.Threads.Runs.CreateAndPoll(ctx, thread.ID, assistant.ID)

for run.Status == "requires_action" {
	var outputs []hinow.ToolOutput
	for _, call := range run.RequiredAction.SubmitToolOutputs.ToolCalls {
		result, _ := json.Marshal(getOrder(call.Function.Arguments))
		outputs = append(outputs, hinow.ToolOutput{ToolCallID: call.ID, Output: string(result)})
	}

	client.Beta.Threads.Runs.SubmitToolOutputs(ctx, thread.ID, run.ID, outputs)
	run, err = client.Beta.Threads.Runs.Poll(ctx, thread.ID, run.ID)
}

messages, _ := client.Beta.Threads.Messages.List(ctx, thread.ID, 1, "desc")
fmt.Println(messages.Data[0].Text())
```

`requires_action` is not an error — it is the run handing control back to you.
That is why `Poll` returns in that state instead of spinning.

## Documents and semantic search

```go
file, _ := client.Files.CreateFromPath(ctx, "returns-policy.txt", "assistants")
store, _ := client.VectorStores.Create(ctx, &hinow.VectorStoreRequest{Name: "Support base"})
client.VectorStores.Files.Create(ctx, store.ID, file.ID)

// Indexing is asynchronous. Searching too early returns nothing, with no error.
client.VectorStores.Files.Poll(ctx, store.ID, file.ID)

hits, _ := client.Rag.Search(ctx, &hinow.RagSearchRequest{
	Query: "how many days do I have to return an item?",
	RagID: store.ID,
	TopK:  3,
})

for _, hit := range hits.Results {
	fmt.Printf("%.2f  %s\n", hit.Score, hit.Source)
}
```

The filter is called `RagID`. The API ignores `vector_store_id` here, so the
search would quietly run across every document on the account instead of the
base you meant.

## Errors

Each failure has its own type, so you can branch by kind instead of matching on
message text.

```go
answer, err := client.Chat.Completions().Create(ctx, req)
switch {
case hinow.IsAuthenticationError(err):
	// 401 — check HINOW_API_KEY
case hinow.IsNotFoundError(err):
	// 404 — usually a model name missing its `hinow/` prefix
case hinow.IsRateLimitError(err):
	// 429 — already retried; back off further
case err != nil:
	var apiErr *hinow.APIError
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.StatusCode, apiErr.Message)
	}
}
```

`IsConnectionError` covers the case where the request never reached the API, so
nothing was charged.

## What the client exposes

| Field | For |
| --- | --- |
| `Chat.Completions()` | Conversation, streaming, function calling, JSON mode |
| `Embeddings` | Vectors for semantic search |
| `Images` · `Audio` · `Video` | Generation |
| `Models` | Catalogue, price and capabilities |
| `Tools` | Web search and website contacts |
| `Files` | Document upload |
| `VectorStores` | Searchable knowledge bases |
| `Rag` | Semantic search over your documents |
| `Beta.Assistants` · `Beta.Threads` | Server-side agents |
| `GetBalance` | Account credit |

## Configuration

```go
client := hinow.NewClient(os.Getenv("HINOW_API_KEY"),
	hinow.WithBaseURL("https://api.hinow.ai"),  // or HINOW_BASE_URL
	hinow.WithTimeout(120*time.Second),
	hinow.WithMaxRetries(2),                    // rate limits and 5xx
)
```

## Upgrading from 1.x

Three things behaved differently from what the code said:

- `Chat` packed `Temperature`, `MaxTokens` and `TopP` into a `parameters`
  object, with the numbers turned into strings. The API accepts that object and
  **ignores** it, so those settings never took effect — `MaxTokens: 10` still
  returned the whole answer. They now go at the root, where the API reads them.
- `GetBalance` decoded the response as a flat object, but the endpoint wraps it
  in `{"data": {...}}`. Every call returned a balance of zero.
- `Models.List` read fields named `inputName` and `categorys`, which the API
  does not send, so every model came back with an empty `ID`. `Models.Retrieve`
  escaped the whole id, turning `hinow/himax` into `hinow%2Fhimax` and a 404.

Also: `ResponseFormat` is now an object rather than a string — use
`&hinow.ResponseFormat{Type: "json_object"}` — and `BalanceResponse` is an
alias of `Balance`, so old code keeps compiling.

## License

MIT
