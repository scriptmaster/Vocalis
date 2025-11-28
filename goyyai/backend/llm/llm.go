package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Client is a thin wrapper around the llama-server HTTP API.
// The exact wire format can be customized via the RequestBuilder so that this
// package is not tightly coupled to a specific server implementation.
type Client struct {
	baseURL    *url.URL
	model      string
	httpClient *http.Client
}

// NewClient creates a new LLM client for the given server URL and default
// model name.
func NewClient(serverURL, defaultModel string) (*Client, error) {
	u, err := url.Parse(serverURL)
	if err != nil {
		return nil, err
	}
	if u.Scheme == "" {
		u.Scheme = "http"
	}
	return &Client{
		baseURL: u,
		model:   defaultModel,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}, nil
}

// CompletionRequest is a generic request payload for llama-server style APIs.
// It is intentionally simple and can be adapted to the exact API shape later.
type CompletionRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

// CompletionResponse is a minimal response type that extracts only the text
// we care about for the /v1/test/llm endpoint.
type CompletionResponse struct {
	Text string `json:"text"`
	// Raw holds the full JSON response for debugging or future use.
	Raw json.RawMessage `json:"-"`
}

// Generate sends a prompt to the configured llama-server and returns the text
// response, along with the raw JSON bytes in case callers want additional data.
func (c *Client) Generate(ctx context.Context, prompt, modelOverride string) (CompletionResponse, error) {
	model := c.model
	if modelOverride != "" {
		model = modelOverride
	}

	reqPayload := CompletionRequest{
		Model:  model,
		Prompt: prompt,
	}
	body, err := json.Marshal(reqPayload)
	if err != nil {
		return CompletionResponse{}, err
	}

	// Default path is /completion which is common for llama.cpp servers, but
	// callers can still point GOYYAI_LLM_SERVER_URL to a more specific path.
	u := *c.baseURL
	if u.Path == "" || u.Path == "/" {
		u.Path = "/completion"
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(body))
	if err != nil {
		return CompletionResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return CompletionResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return CompletionResponse{}, fmt.Errorf("llm server returned %s", resp.Status)
	}

	var raw json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return CompletionResponse{}, err
	}

	// Try to extract a "content" or "text" field, but keep the raw JSON so
	// callers can fall back to it.
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return CompletionResponse{Raw: raw}, nil
	}

	text := ""
	if v, ok := decoded["content"].(string); ok {
		text = v
	} else if v, ok := decoded["text"].(string); ok {
		text = v
	}

	return CompletionResponse{
		Text: text,
		Raw:  raw,
	}, nil
}
