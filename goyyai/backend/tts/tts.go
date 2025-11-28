package tts

import (
	"context"
	"fmt"
	"strings"
	"sync"

	sherpa "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"

	"goyyai/backend/config"
)

// Provider defines the interface implemented by any TTS backend.
type Provider interface {
	Synthesize(ctx context.Context, text string) ([]byte, error)
	Name() string
}

// KokoroProvider embeds sherpa-onnx's OfflineTts (Kokoro backend).
type KokoroProvider struct {
	tts     *sherpa.OfflineTts
	voiceID int
	speed   float32
	name    string
	mu      sync.Mutex
}

// NewKokoroProvider boots a sherpa-onnx OfflineTts instance configured for
// Kokoro models.
func NewKokoroProvider(cfg config.AppConfig) (Provider, error) {
	required := []struct {
		name string
		val  string
	}{
		{"GOYYAI_TTS_KOKORO_MODEL", cfg.TTSKokoroModel},
		{"GOYYAI_TTS_KOKORO_VOICES", cfg.TTSKokoroVoices},
		{"GOYYAI_TTS_KOKORO_TOKENS", cfg.TTSKokoroTokens},
	}
	for _, item := range required {
		if strings.TrimSpace(item.val) == "" {
			return nil, fmt.Errorf("%s must be set", item.name)
		}
	}

	ttsCfg := &sherpa.OfflineTtsConfig{
		Model: sherpa.OfflineTtsModelConfig{
			Kokoro: sherpa.OfflineTtsKokoroModelConfig{
				Model:       cfg.TTSKokoroModel,
				Voices:      cfg.TTSKokoroVoices,
				Tokens:      cfg.TTSKokoroTokens,
				DataDir:     cfg.TTSDataDir,
				Lexicon:     cfg.TTSKokoroLexicon,
				Lang:        cfg.TTSLang,
				LengthScale: cfg.TTSLengthScale,
			},
			NumThreads: cfg.TTSNumThreads,
			Provider:   cfg.TTSProvider,
		},
		MaxNumSentences: cfg.TTSMaxSentences,
		SilenceScale:    cfg.TTSSilenceScale,
	}

	tts := sherpa.NewOfflineTts(ttsCfg)
	if tts == nil {
		return nil, fmt.Errorf("failed to initialize sherpa-onnx offline TTS (check Kokoro files)")
	}

	return &KokoroProvider{
		tts:     tts,
		voiceID: cfg.TTSVoiceID,
		speed:   cfg.TTSSpeed,
		name:    "kokoro-sherpa",
	}, nil
}

func (p *KokoroProvider) Name() string {
	return p.name
}

func (p *KokoroProvider) Synthesize(ctx context.Context, text string) ([]byte, error) {
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	p.mu.Lock()
	audio := p.tts.Generate(text, p.voiceID, p.speed)
	p.mu.Unlock()

	if audio == nil {
		return nil, fmt.Errorf("kokoro TTS returned no audio")
	}
	return encodeFloat32ToWAV(audio.Samples, audio.SampleRate), nil
}
