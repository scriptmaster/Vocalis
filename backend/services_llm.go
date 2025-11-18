package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// ChatMessage represents a single message in the conversation history.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// LLMClient is a Go equivalent of the Python LLMClient.
type LLMClient struct {
	Endpoint   string
	Model      string
	Temperature float64
	MaxTokens   int
	Timeout     time.Duration

	mu                 sync.Mutex
	ConversationHistory []ChatMessage
	IsProcessing        bool
}

func NewLLMClient(cfg *Config) *LLMClient {
	return &LLMClient{
		Endpoint:   cfg.LLMEndpoint,
		Model:      "default",
		Temperature: 0.7,
		MaxTokens:   2048,
		Timeout:     60 * time.Second,
	}
}

func (c *LLMClient) addToHistory(role, content string) {
	if content == "" {
		return
	}
	c.ConversationHistory = append(c.ConversationHistory, ChatMessage{
		Role:    role,
		Content: content,
	})
	if len(c.ConversationHistory) > 50 {
		// Keep last 50 messages; this roughly mirrors the Python behaviour.
		c.ConversationHistory = c.ConversationHistory[len(c.ConversationHistory)-50:]
	}
}

type llmRequest struct {
	Model       *string       `json:"model,omitempty"`
	Messages    []ChatMessage `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
}

type llmChoice struct {
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
	FinishReason string `json:"finish_reason"`
}

type llmResponse struct {
	Choices []llmChoice `json:"choices"`
	Model   string      `json:"model"`
}

// LLMResult is returned to the WebSocket layer.
type LLMResult struct {
	Text           string
	ProcessingTime float64
	FinishReason   string
	Model          string
	Error          string
}

// GetResponse sends the conversation + user input to the LLM API and returns the result.
func (c *LLMClient) GetResponse(userInput, systemPrompt string, addToHistory bool, temperature *float64) (*LLMResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.IsProcessing = true
	defer func() { c.IsProcessing = false }()

	start := time.Now()

	messages := make([]ChatMessage, 0, len(c.ConversationHistory)+2)
	if systemPrompt != "" {
		messages = append(messages, ChatMessage{
			Role:    "system",
			Content: systemPrompt,
		})
	}

	if addToHistory && userInput != "" {
		c.addToHistory("user", userInput)
	}

	messages = append(messages, c.ConversationHistory...)

	if !addToHistory && userInput != "" {
		messages = append(messages, ChatMessage{
			Role:    "user",
			Content: userInput,
		})
	}

	var modelName *string
	if c.Model != "" && c.Model != "default" {
		modelName = &c.Model
	}

	reqBody := llmRequest{
		Model:       modelName,
		Messages:    messages,
		Temperature: c.Temperature,
		MaxTokens:   c.MaxTokens,
	}
	if temperature != nil {
		reqBody.Temperature = *temperature
	}

	buf := &bytes.Buffer{}
	if err := json.NewEncoder(buf).Encode(reqBody); err != nil {
		return nil, fmt.Errorf("encode llm request: %w", err)
	}

	httpClient := &http.Client{Timeout: c.Timeout}
	resp, err := httpClient.Post(c.Endpoint, "application/json", buf)
	if err != nil {
		log.Printf("LLM API request error: %v", err)
		return &LLMResult{
			Text:  fmt.Sprintf("I'm sorry, I encountered a problem connecting to the model. %v", err),
			Error: err.Error(),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("LLM API HTTP error: %s", resp.Status)
		return &LLMResult{
			Text:  fmt.Sprintf("I'm sorry, the language model API returned an error: %s", resp.Status),
			Error: resp.Status,
		}, nil
	}

	var apiResp llmResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("decode llm response: %w", err)
	}

	var assistantMsg string
	var finishReason string
	if len(apiResp.Choices) > 0 {
		assistantMsg = apiResp.Choices[0].Message.Content
		finishReason = apiResp.Choices[0].FinishReason
	}

	if assistantMsg != "" && addToHistory {
		c.addToHistory("assistant", assistantMsg)
	}

	elapsed := time.Since(start).Seconds()

	return &LLMResult{
		Text:           assistantMsg,
		ProcessingTime: elapsed,
		FinishReason:   finishReason,
		Model:          apiResp.Model,
	}, nil
}

// ClearHistory clears conversation history, optionally keeping the first system prompt.
func (c *LLMClient) ClearHistory(keepSystemPrompt bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if keepSystemPrompt && len(c.ConversationHistory) > 0 && c.ConversationHistory[0].Role == "system" {
		first := c.ConversationHistory[0]
		c.ConversationHistory = []ChatMessage{first}
	} else {
		c.ConversationHistory = nil
	}
}


