package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// TranscriptionResult holds text and optional metadata from STT service.
type TranscriptionResult struct {
	Text     string                 `json:"text"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	Error    string                 `json:"error,omitempty"`
}

// Transcriber defines the interface used by the WebSocket manager.
type Transcriber interface {
	TranscribeWAV(audio []byte) (*TranscriptionResult, error)
}

// HTTPTranscriber sends audio to an external STT service.
//
// The expected API contract is:
//   POST STT_API_ENDPOINT
//   {
//     "audio_base64": "<base64 wav bytes>",
//     "format": "wav"
//   }
//   -> { "text": "...", "metadata": { ... } }
type HTTPTranscriber struct {
	Endpoint string
	Timeout  time.Duration
}

func NewHTTPTranscriber(cfg *Config) *HTTPTranscriber {
	return &HTTPTranscriber{
		Endpoint: cfg.STTEndpoint,
		Timeout:  60 * time.Second,
	}
}

type sttRequest struct {
	AudioBase64 string `json:"audio_base64"`
	Format      string `json:"format"`
}

func (t *HTTPTranscriber) TranscribeWAV(audio []byte) (*TranscriptionResult, error) {
	if t.Endpoint == "" {
		// If no STT endpoint configured, just return empty transcription.
		return &TranscriptionResult{
			Text: "",
			Metadata: map[string]interface{}{
				"note": "STT_API_ENDPOINT not configured; skipping transcription",
			},
		}, nil
	}

	encoded := base64.StdEncoding.EncodeToString(audio)
	reqBody := sttRequest{
		AudioBase64: encoded,
		Format:      "wav",
	}

	buf := &bytes.Buffer{}
	if err := json.NewEncoder(buf).Encode(reqBody); err != nil {
		return nil, fmt.Errorf("encode stt request: %w", err)
	}

	client := &http.Client{Timeout: t.Timeout}
	resp, err := client.Post(t.Endpoint, "application/json", buf)
	if err != nil {
		return nil, fmt.Errorf("stt request failed: %w", err)
	}
	defer resp.Body.Close()

	var result TranscriptionResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode stt response: %w", err)
	}

	return &result, nil
}


