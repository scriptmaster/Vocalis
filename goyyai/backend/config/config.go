package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

// AppConfig holds all runtime configuration for the Go YYAI backend.
// Values are populated from environment variables with sensible defaults
// so the binary can run with zero configuration in development.
type AppConfig struct {
	// HTTP server
	Addr               string
	ReadTimeout        time.Duration
	WriteTimeout       time.Duration
	IdleTimeout        time.Duration
	EnablePprof        bool
	StaticDir          string
	FrontendBundlePath string

	// TTS configuration
	TTSKokoroModel   string
	TTSKokoroVoices  string
	TTSKokoroTokens  string
	TTSKokoroLexicon string
	TTSDataDir       string
	TTSLang          string
	TTSVoiceID       int
	TTSLengthScale   float32
	TTSNumThreads    int
	TTSProvider      string
	TTSSpeed         float32
	TTSMaxSentences  int
	TTSSilenceScale  float32

	// ASR configuration
	ASREncoderPath    string
	ASRDecoderPath    string
	ASRJoinerPath     string
	ASRTokensPath     string
	ASRSampleRate     int
	ASRProvider       string
	ASRNumThreads     int
	ASRDecodingMethod string
	ASRMaxActivePaths int

	// LLM / llama-server configuration
	LLMServerURL    string
	LLMDefaultModel string

	// Models / assets
	ModelsDir           string
	EnableModelDownload bool
	KokoroHFRepo        string
	ASRHFRepo           string
}

// Load reads configuration from environment variables.
//
// This keeps configuration separate from code, and makes it easy to respect the
// Open-Closed principle: adding new config rarely requires touching callers.
func Load() AppConfig {
	return AppConfig{
		Addr:               getEnv("GOYYAI_ADDR", ":8080"),
		ReadTimeout:        getEnvDuration("GOYYAI_READ_TIMEOUT", 15*time.Second),
		WriteTimeout:       getEnvDuration("GOYYAI_WRITE_TIMEOUT", 15*time.Second),
		IdleTimeout:        getEnvDuration("GOYYAI_IDLE_TIMEOUT", 60*time.Second),
		EnablePprof:        getEnvBool("GOYYAI_ENABLE_PPROF", false),
		StaticDir:          getEnv("GOYYAI_STATIC_DIR", "goyyai/public"),
		FrontendBundlePath: getEnv("GOYYAI_FRONTEND_BUNDLE", "goyyai/public/bundle.min.js"),

		TTSKokoroModel:   getEnv("GOYYAI_TTS_KOKORO_MODEL", "models/kokoro/model.onnx"),
		TTSKokoroVoices:  getEnv("GOYYAI_TTS_KOKORO_VOICES", "models/kokoro/voices.bin"),
		TTSKokoroTokens:  getEnv("GOYYAI_TTS_KOKORO_TOKENS", "models/kokoro/tokens.txt"),
		TTSKokoroLexicon: getEnv("GOYYAI_TTS_KOKORO_LEXICON", "models/kokoro/lexicon.txt"),
		TTSDataDir:       getEnv("GOYYAI_TTS_DATA_DIR", "models/espeak-ng-data"),
		TTSLang:          getEnv("GOYYAI_TTS_LANG", "en"),
		TTSVoiceID:       getEnvInt("GOYYAI_TTS_VOICE_ID", 0),
		TTSLengthScale:   getEnvFloat32("GOYYAI_TTS_LENGTH_SCALE", 1.0),
		TTSNumThreads:    getEnvInt("GOYYAI_TTS_NUM_THREADS", 2),
		TTSProvider:      getEnv("GOYYAI_TTS_PROVIDER", "cpu"),
		TTSSpeed:         getEnvFloat32("GOYYAI_TTS_SPEED", 1.0),
		TTSMaxSentences:  getEnvInt("GOYYAI_TTS_MAX_SENTENCES", 1),
		TTSSilenceScale:  getEnvFloat32("GOYYAI_TTS_SILENCE_SCALE", 1.0),

		ASREncoderPath:    getEnv("GOYYAI_ASR_ENCODER", "models/asr/encoder.onnx"),
		ASRDecoderPath:    getEnv("GOYYAI_ASR_DECODER", "models/asr/decoder.onnx"),
		ASRJoinerPath:     getEnv("GOYYAI_ASR_JOINER", "models/asr/joiner.onnx"),
		ASRTokensPath:     getEnv("GOYYAI_ASR_TOKENS", "models/asr/tokens.txt"),
		ASRSampleRate:     getEnvInt("GOYYAI_ASR_SAMPLE_RATE", 16000),
		ASRProvider:       getEnv("GOYYAI_ASR_PROVIDER", "cpu"),
		ASRNumThreads:     getEnvInt("GOYYAI_ASR_NUM_THREADS", 2),
		ASRDecodingMethod: getEnv("GOYYAI_ASR_DECODING_METHOD", "greedy_search"),
		ASRMaxActivePaths: getEnvInt("GOYYAI_ASR_MAX_ACTIVE_PATHS", 4),

		LLMServerURL:    getEnv("GOYYAI_LLM_SERVER_URL", "http://localhost:1236"),
		LLMDefaultModel: getEnv("GOYYAI_LLM_DEFAULT_MODEL", "default"),

		ModelsDir:           getEnv("GOYYAI_MODELS_DIR", "models"),
		EnableModelDownload: getEnvBool("GOYYAI_MODEL_DOWNLOAD", true),
		KokoroHFRepo:        getEnv("GOYYAI_KOKORO_HF_REPO", ""),
		ASRHFRepo:           getEnv("GOYYAI_ASR_HF_REPO", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		parsed, err := strconv.ParseBool(v)
		if err != nil {
			log.Printf("invalid boolean value for %s=%q, using default %v", key, v, fallback)
			return fallback
		}
		return parsed
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			log.Printf("invalid duration value for %s=%q, using default %s", key, v, fallback)
			return fallback
		}
		return d
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		parsed, err := strconv.Atoi(v)
		if err != nil {
			log.Printf("invalid integer value for %s=%q, using default %d", key, v, fallback)
			return fallback
		}
		return parsed
	}
	return fallback
}

func getEnvFloat32(key string, fallback float32) float32 {
	if v := os.Getenv(key); v != "" {
		parsed, err := strconv.ParseFloat(v, 32)
		if err != nil {
			log.Printf("invalid float value for %s=%q, using default %f", key, v, fallback)
			return fallback
		}
		return float32(parsed)
	}
	return fallback
}
