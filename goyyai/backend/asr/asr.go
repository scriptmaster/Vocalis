package asr

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	sherpa "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"
	"github.com/youpy/go-wav"

	"goyyai/backend/config"
)

// Recognizer describes a speech-to-text engine.
type Recognizer interface {
	Transcribe(ctx context.Context, wavPath string) (string, error)
	Name() string
}

// SherpaRecognizer runs all ASR inference in-process by embedding sherpa-onnx.
type SherpaRecognizer struct {
	recognizer *sherpa.OnlineRecognizer
	sampleRate int
	mu         sync.Mutex
}

// NewSherpaRecognizer sets up a streaming recognizer using the exact APIs from
// https://github.com/k2-fsa/sherpa-onnx/tree/master/go-api-examples/streaming-decode-files
func NewSherpaRecognizer(cfg config.AppConfig) (*SherpaRecognizer, error) {
	required := []struct {
		name string
		val  string
	}{
		{"GOYYAI_ASR_ENCODER", cfg.ASREncoderPath},
		{"GOYYAI_ASR_DECODER", cfg.ASRDecoderPath},
		{"GOYYAI_ASR_JOINER", cfg.ASRJoinerPath},
		{"GOYYAI_ASR_TOKENS", cfg.ASRTokensPath},
	}
	for _, item := range required {
		if strings.TrimSpace(item.val) == "" {
			return nil, fmt.Errorf("%s must be set", item.name)
		}
	}

	recCfg := sherpa.OnlineRecognizerConfig{
		FeatConfig: sherpa.FeatureConfig{
			SampleRate: float32(cfg.ASRSampleRate),
			FeatureDim: 80,
		},
		DecodingMethod: cfg.ASRDecodingMethod,
		MaxActivePaths: cfg.ASRMaxActivePaths,
	}
	recCfg.ModelConfig.Transducer = sherpa.OnlineTransducerModelConfig{
		Encoder: cfg.ASREncoderPath,
		Decoder: cfg.ASRDecoderPath,
		Joiner:  cfg.ASRJoinerPath,
	}
	recCfg.ModelConfig.Tokens = cfg.ASRTokensPath
	recCfg.ModelConfig.NumThreads = cfg.ASRNumThreads
	recCfg.ModelConfig.Provider = cfg.ASRProvider

	recognizer := sherpa.NewOnlineRecognizer(&recCfg)
	if recognizer == nil {
		return nil, fmt.Errorf("failed to initialize sherpa-onnx recognizer (check model files)")
	}

	return &SherpaRecognizer{
		recognizer: recognizer,
		sampleRate: cfg.ASRSampleRate,
	}, nil
}

func (r *SherpaRecognizer) Name() string {
	return "sherpa-onnx"
}

// Transcribe mirrors the streaming example: pad, accept waveform, decode until
// no work remains, then return the recognized text.
func (r *SherpaRecognizer) Transcribe(ctx context.Context, wavPath string) (string, error) {
	samples, sr, err := readWave(wavPath)
	if err != nil {
		return "", err
	}
	if sr != r.sampleRate {
		return "", fmt.Errorf("expected %d Hz audio, got %d Hz", r.sampleRate, sr)
	}

	stream := sherpa.NewOnlineStream(r.recognizer)
	if stream == nil {
		return "", fmt.Errorf("failed to allocate sherpa stream")
	}
	defer sherpa.DeleteOnlineStream(stream)

	leftPadding := make([]float32, int(float32(sr)*0.3))
	stream.AcceptWaveform(sr, leftPadding)
	stream.AcceptWaveform(sr, samples)
	tailPadding := make([]float32, int(float32(sr)*0.6))
	stream.AcceptWaveform(sr, tailPadding)

	r.mu.Lock()
	defer r.mu.Unlock()

	for r.recognizer.IsReady(stream) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}
		r.recognizer.Decode(stream)
	}

	result := r.recognizer.GetResult(stream)
	text := strings.TrimSpace(result.Text)
	if text == "" {
		return "", fmt.Errorf("no transcription produced")
	}
	return text, nil
}

func readWave(path string) ([]float32, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, fmt.Errorf("open wav: %w", err)
	}
	defer f.Close()

	reader := wav.NewReader(f)
	format, err := reader.Format()
	if err != nil {
		return nil, 0, fmt.Errorf("read wav format: %w", err)
	}
	if format.AudioFormat != 1 {
		return nil, 0, fmt.Errorf("wav must be PCM, got format %d", format.AudioFormat)
	}
	if format.NumChannels != 1 {
		return nil, 0, fmt.Errorf("wav must be mono, got %d channels", format.NumChannels)
	}
	if format.BitsPerSample != 16 {
		return nil, 0, fmt.Errorf("wav must be 16-bit, got %d", format.BitsPerSample)
	}

	reader.Duration()
	buf := make([]byte, reader.Size)
	n, err := reader.Read(buf)
	if err != nil && err != io.EOF {
		return nil, 0, fmt.Errorf("read wav samples: %w", err)
	}
	if n != int(reader.Size) {
		return nil, 0, fmt.Errorf("expected %d bytes, read %d", reader.Size, n)
	}

	return samplesInt16ToFloat(buf), int(format.SampleRate), nil
}

func samplesInt16ToFloat(raw []byte) []float32 {
	numSamples := len(raw) / 2
	out := make([]float32, numSamples)
	for i := 0; i < numSamples; i++ {
		start := i * 2
		chunk := raw[start : start+2]
		var sample int16
		_ = binary.Read(bytes.NewReader(chunk), binary.LittleEndian, &sample)
		out[i] = float32(sample) / 32768.0
	}
	return out
}
