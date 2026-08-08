package hinow_ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// BetaService runs agents on the server, namespaced to match the OpenAI SDK.
type BetaService struct {
	Assistants   *AssistantsService
	Threads      *ThreadsService
	VectorStores *VectorStoresService
}

func newBetaService(c *Client) *BetaService {
	return &BetaService{
		Assistants:   &AssistantsService{client: c},
		Threads:      newThreadsService(c),
		VectorStores: newVectorStoresService(c),
	}
}

// AssistantsService manages saved assistants.
type AssistantsService struct {
	client *Client
}

// AssistantRequest creates or changes an assistant.
type AssistantRequest struct {
	// Model carries a namespace: "hinow/himax", not "himax".
	Model       string `json:"model"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	// Instructions is what the assistant should do, in its own words.
	Instructions  string            `json:"instructions,omitempty"`
	Tools         []Tool            `json:"tools,omitempty"`
	ToolResources interface{}       `json:"tool_resources,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	Temperature   *float64          `json:"temperature,omitempty"`
	TopP          *float64          `json:"top_p,omitempty"`
}

// Assistant is a model plus instructions and tools, saved for reuse.
type Assistant struct {
	ID           string            `json:"id"`
	Object       string            `json:"object"`
	CreatedAt    int64             `json:"created_at"`
	Name         string            `json:"name,omitempty"`
	Description  string            `json:"description,omitempty"`
	Model        string            `json:"model"`
	Instructions string            `json:"instructions,omitempty"`
	Tools        []Tool            `json:"tools,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// AssistantList is a page of assistants.
type AssistantList struct {
	Object string      `json:"object"`
	Data   []Assistant `json:"data"`
}

// Create saves a new assistant.
func (s *AssistantsService) Create(ctx context.Context, req *AssistantRequest) (*Assistant, error) {
	if req == nil || req.Model == "" {
		return nil, fmt.Errorf("hinow: an assistant needs a Model, e.g. \"hinow/himax\"")
	}

	var result Assistant
	if err := s.client.request(ctx, http.MethodPost, "/v1/assistants", req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// List returns the saved assistants.
func (s *AssistantsService) List(ctx context.Context, limit int, order string) (*AssistantList, error) {
	values := map[string]string{"order": order}
	if limit > 0 {
		values["limit"] = strconv.Itoa(limit)
	}

	var result AssistantList
	if err := s.client.request(ctx, http.MethodGet, "/v1/assistants"+query(values), nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Retrieve reads one assistant.
func (s *AssistantsService) Retrieve(ctx context.Context, assistantID string) (*Assistant, error) {
	var result Assistant
	path := "/v1/assistants/" + encodePath(assistantID)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Update changes an assistant.
func (s *AssistantsService) Update(ctx context.Context, assistantID string, req *AssistantRequest) (*Assistant, error) {
	var result Assistant
	path := "/v1/assistants/" + encodePath(assistantID)
	if err := s.client.request(ctx, http.MethodPost, path, req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete removes an assistant.
func (s *AssistantsService) Delete(ctx context.Context, assistantID string) (*DeletionStatus, error) {
	var result DeletionStatus
	path := "/v1/assistants/" + encodePath(assistantID)
	if err := s.client.request(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ThreadsService manages conversations.
type ThreadsService struct {
	client *Client

	Messages *ThreadMessagesService
	Runs     *RunsService
}

func newThreadsService(c *Client) *ThreadsService {
	return &ThreadsService{
		client:   c,
		Messages: &ThreadMessagesService{client: c},
		Runs:     &RunsService{client: c, Steps: &RunStepsService{client: c}},
	}
}

// Thread is one conversation. Messages accumulate in it; runs act on it.
type Thread struct {
	ID        string            `json:"id"`
	Object    string            `json:"object"`
	CreatedAt int64             `json:"created_at"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// ThreadMessage is one message inside a thread.
type ThreadMessage struct {
	ID          string           `json:"id"`
	Object      string           `json:"object"`
	CreatedAt   int64            `json:"created_at"`
	ThreadID    string           `json:"thread_id"`
	Role        string           `json:"role"`
	Content     []MessageContent `json:"content"`
	AssistantID string           `json:"assistant_id,omitempty"`
	RunID       string           `json:"run_id,omitempty"`
}

// Text returns the message as plain text — the first text part, which is what
// a normal answer carries.
func (m ThreadMessage) Text() string {
	for _, part := range m.Content {
		if part.Text != nil {
			return part.Text.Value
		}
	}
	return ""
}

// MessageContent is one part of a thread message.
type MessageContent struct {
	Type     string          `json:"type"`
	Text     *TextContent    `json:"text,omitempty"`
	ImageURL json.RawMessage `json:"image_url,omitempty"`
}

// TextContent is the text of a message part.
type TextContent struct {
	Value       string          `json:"value"`
	Annotations json.RawMessage `json:"annotations,omitempty"`
}

// ThreadMessageList is a page of messages.
type ThreadMessageList struct {
	Object string          `json:"object"`
	Data   []ThreadMessage `json:"data"`
}

// Create opens a thread.
func (s *ThreadsService) Create(ctx context.Context) (*Thread, error) {
	var result Thread
	if err := s.client.request(ctx, http.MethodPost, "/v1/threads", map[string]interface{}{}, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Retrieve reads a thread.
func (s *ThreadsService) Retrieve(ctx context.Context, threadID string) (*Thread, error) {
	var result Thread
	path := "/v1/threads/" + encodePath(threadID)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete removes a thread.
func (s *ThreadsService) Delete(ctx context.Context, threadID string) (*DeletionStatus, error) {
	var result DeletionStatus
	path := "/v1/threads/" + encodePath(threadID)
	if err := s.client.request(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateAndRun opens a thread and starts a run on it in a single call.
func (s *ThreadsService) CreateAndRun(ctx context.Context, assistantID string) (*Run, error) {
	body := map[string]string{"assistant_id": assistantID}

	var result Run
	if err := s.client.request(ctx, http.MethodPost, "/v1/threads/runs", body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ThreadMessagesService manages the messages in a thread.
type ThreadMessagesService struct {
	client *Client
}

// Create adds a message to a thread. Role is usually "user".
func (s *ThreadMessagesService) Create(ctx context.Context, threadID, content, role string) (*ThreadMessage, error) {
	if role == "" {
		role = "user"
	}

	body := map[string]string{"role": role, "content": content}

	var result ThreadMessage
	path := "/v1/threads/" + encodePath(threadID) + "/messages"
	if err := s.client.request(ctx, http.MethodPost, path, body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// List returns the messages in a thread. Order is "asc" or "desc".
func (s *ThreadMessagesService) List(ctx context.Context, threadID string, limit int, order string) (*ThreadMessageList, error) {
	values := map[string]string{"order": order}
	if limit > 0 {
		values["limit"] = strconv.Itoa(limit)
	}

	var result ThreadMessageList
	path := "/v1/threads/" + encodePath(threadID) + "/messages" + query(values)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Retrieve reads one message.
func (s *ThreadMessagesService) Retrieve(ctx context.Context, threadID, messageID string) (*ThreadMessage, error) {
	var result ThreadMessage
	path := "/v1/threads/" + encodePath(threadID) + "/messages/" + encodePath(messageID)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// RunsService executes assistants over threads.
type RunsService struct {
	client *Client

	Steps *RunStepsService
}

// Run is one execution of an assistant over a thread.
type Run struct {
	ID          string `json:"id"`
	Object      string `json:"object"`
	CreatedAt   int64  `json:"created_at"`
	ThreadID    string `json:"thread_id"`
	AssistantID string `json:"assistant_id"`
	// Status is queued, in_progress, requires_action, completed, failed,
	// cancelled, expired or incomplete.
	Status string `json:"status"`
	// RequiredAction is filled when Status is "requires_action".
	RequiredAction *RequiredAction      `json:"required_action,omitempty"`
	LastError      json.RawMessage      `json:"last_error,omitempty"`
	Model          string               `json:"model"`
	Instructions   string               `json:"instructions,omitempty"`
	Tools          []Tool               `json:"tools,omitempty"`
	Usage          *ChatCompletionUsage `json:"usage,omitempty"`
}

// RequiredAction is the run asking you to run functions.
type RequiredAction struct {
	Type              string             `json:"type"`
	SubmitToolOutputs *SubmitToolOutputs `json:"submit_tool_outputs,omitempty"`
}

// SubmitToolOutputs lists the functions the model wants you to run.
type SubmitToolOutputs struct {
	ToolCalls []ToolCall `json:"tool_calls"`
}

// ToolOutput is the result of one function the run asked for.
type ToolOutput struct {
	ToolCallID string `json:"tool_call_id"`
	// Output is whatever your function returned, as a string.
	Output string `json:"output"`
}

// RunList is a page of runs.
type RunList struct {
	Object string `json:"object"`
	Data   []Run  `json:"data"`
}

// RunStep is one thing a run did.
type RunStep struct {
	ID        string `json:"id"`
	Object    string `json:"object"`
	CreatedAt int64  `json:"created_at"`
	RunID     string `json:"run_id"`
	ThreadID  string `json:"thread_id"`
	// Type is message_creation or tool_calls.
	Type        string          `json:"type"`
	Status      string          `json:"status"`
	StepDetails json.RawMessage `json:"step_details,omitempty"`
}

// RunStepList is a page of steps.
type RunStepList struct {
	Object string    `json:"object"`
	Data   []RunStep `json:"data"`
}

var settledStates = map[string]bool{
	"completed": true, "failed": true, "cancelled": true,
	"expired": true, "incomplete": true,
}

// Create starts a run.
func (s *RunsService) Create(ctx context.Context, threadID, assistantID string) (*Run, error) {
	body := map[string]string{"assistant_id": assistantID}

	var result Run
	path := "/v1/threads/" + encodePath(threadID) + "/runs"
	if err := s.client.request(ctx, http.MethodPost, path, body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// List returns the runs on a thread.
func (s *RunsService) List(ctx context.Context, threadID string, limit int) (*RunList, error) {
	values := map[string]string{}
	if limit > 0 {
		values["limit"] = strconv.Itoa(limit)
	}

	var result RunList
	path := "/v1/threads/" + encodePath(threadID) + "/runs" + query(values)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Retrieve reads a run.
func (s *RunsService) Retrieve(ctx context.Context, threadID, runID string) (*Run, error) {
	var result Run
	path := "/v1/threads/" + encodePath(threadID) + "/runs/" + encodePath(runID)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Cancel stops a run.
func (s *RunsService) Cancel(ctx context.Context, threadID, runID string) (*Run, error) {
	var result Run
	path := "/v1/threads/" + encodePath(threadID) + "/runs/" + encodePath(runID) + "/cancel"
	if err := s.client.request(ctx, http.MethodPost, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// SubmitToolOutputs hands back the results of the functions the run asked for.
func (s *RunsService) SubmitToolOutputs(ctx context.Context, threadID, runID string, outputs []ToolOutput) (*Run, error) {
	body := map[string][]ToolOutput{"tool_outputs": outputs}

	var result Run
	path := "/v1/threads/" + encodePath(threadID) + "/runs/" + encodePath(runID) + "/submit_tool_outputs"
	if err := s.client.request(ctx, http.MethodPost, path, body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Poll waits until the run finishes, or until it stops to ask for tool
// outputs.
//
// Returning on "requires_action" is deliberate: that is not a failure, it is
// the run handing control back to you. Read RequiredAction, call
// SubmitToolOutputs and poll again.
func (s *RunsService) Poll(ctx context.Context, threadID, runID string) (*Run, error) {
	deadline := time.Now().Add(5 * time.Minute)

	for time.Now().Before(deadline) {
		run, err := s.Retrieve(ctx, threadID, runID)
		if err != nil {
			return nil, err
		}
		if isDone(run) {
			return run, nil
		}

		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	return nil, fmt.Errorf("hinow: run %s did not settle within 5m", runID)
}

// CreateAndPoll starts a run and waits for it.
func (s *RunsService) CreateAndPoll(ctx context.Context, threadID, assistantID string) (*Run, error) {
	run, err := s.Create(ctx, threadID, assistantID)
	if err != nil {
		return nil, err
	}
	if isDone(run) {
		return run, nil
	}

	return s.Poll(ctx, threadID, run.ID)
}

func isDone(run *Run) bool {
	return run.Status == "requires_action" || settledStates[run.Status]
}

// RunStepsService reads what a run actually did — useful when debugging.
type RunStepsService struct {
	client *Client
}

// List returns the steps of a run.
func (s *RunStepsService) List(ctx context.Context, threadID, runID string, limit int) (*RunStepList, error) {
	values := map[string]string{}
	if limit > 0 {
		values["limit"] = strconv.Itoa(limit)
	}

	var result RunStepList
	path := "/v1/threads/" + encodePath(threadID) + "/runs/" + encodePath(runID) + "/steps" + query(values)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Retrieve reads one step.
func (s *RunStepsService) Retrieve(ctx context.Context, threadID, runID, stepID string) (*RunStep, error) {
	var result RunStep
	path := "/v1/threads/" + encodePath(threadID) + "/runs/" + encodePath(runID) + "/steps/" + encodePath(stepID)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
