package main

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config mirrors the Python backend/config.py values and adds a few Go-specific ones.
type Config struct {
	LLMEndpoint     string
	TTSEndpoint     string
	WhisperModel    string
	TTSModel        string
	TTSVoice        string
	TTSFormat       string
	WebSocketHost   string
	WebSocketPort   int
	AudioSampleRate int

	// Optional external services (for Go implementation)
	STTEndpoint    string
	VisionEndpoint string
}

// LoadConfig loads configuration from backend/.env (if present) and environment variables.
func LoadConfig() *Config {
	// Attempt to load .env from backend directory; ignore errors if not present.
	_ = godotenv.Load("backend/.env")

	cfg := &Config{
		LLMEndpoint:     getEnv("LLM_API_ENDPOINT", "http://127.0.0.1:1234/v1/chat/completions"),
		TTSEndpoint:     getEnv("TTS_API_ENDPOINT", "http://localhost:5005/v1/audio/speech"),
		WhisperModel:    getEnv("WHISPER_MODEL", "tiny.en"),
		TTSModel:        getEnv("TTS_MODEL", "tts-1"),
		TTSVoice:        getEnv("TTS_VOICE", "tara"),
		TTSFormat:       getEnv("TTS_FORMAT", "wav"),
		WebSocketHost:   getEnv("WEBSOCKET_HOST", "0.0.0.0"),
		// Default to 1233 for the Go Fiber backend WebSocket/API port.
		WebSocketPort:   getEnvInt("WEBSOCKET_PORT", 1233),
		AudioSampleRate: getEnvInt("AUDIO_SAMPLE_RATE", 44100),
		STTEndpoint:     os.Getenv("STT_API_ENDPOINT"),
		VisionEndpoint:  os.Getenv("VISION_API_ENDPOINT"),
	}

	log.Printf("Config loaded: websocket %s:%d, llm=%s, tts=%s",
		cfg.WebSocketHost, cfg.WebSocketPort, cfg.LLMEndpoint, cfg.TTSEndpoint)

	return cfg
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}


