package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// TTSClient mirrors the Python TTSClient but uses Go's net/http.
type TTSClient struct {
	Endpoint string
	Model    string
	Voice    string
	Format   string
	Speed    float64
	Timeout  time.Duration
}

func NewTTSClient(cfg *Config) *TTSClient {
	return &TTSClient{
		Endpoint: cfg.TTSEndpoint,
		Model:    cfg.TTSModel,
		Voice:    cfg.TTSVoice,
		Format:   cfg.TTSFormat,
		Speed:    1.0,
		Timeout:  60 * time.Second,
	}
}

type ttsRequest struct {
	Model          string  `json:"model"`
	Input          string  `json:"input"`
	Voice          string  `json:"voice"`
	ResponseFormat string  `json:"response_format"`
	Speed          float64 `json:"speed"`
}

// TextToSpeech sends text to the TTS API and returns the raw audio bytes.
func (c *TTSClient) TextToSpeech(text string) ([]byte, error) {
	payload := ttsRequest{
		Model:          c.Model,
		Input:          text,
		Voice:          c.Voice,
		ResponseFormat: c.Format,
		Speed:          c.Speed,
	}

	buf := &bytes.Buffer{}
	if err := json.NewEncoder(buf).Encode(payload); err != nil {
		return nil, fmt.Errorf("encode tts request: %w", err)
	}

	client := &http.Client{Timeout: c.Timeout}
	resp, err := client.Post(c.Endpoint, "application/json", buf)
	if err != nil {
		return nil, fmt.Errorf("tts request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("TTS API HTTP error: %s", resp.Status)
		return nil, fmt.Errorf("tts api error: %s", resp.Status)
	}

	audioData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read tts response: %w", err)
	}

	return audioData, nil
}


