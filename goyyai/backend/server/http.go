package server

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"goyyai/backend/asr"
	"goyyai/backend/config"
	"goyyai/backend/llm"
	"goyyai/backend/tts"
)

// Server aggregates all dependencies and exposes the HTTP handlers.
type Server struct {
	cfg        config.AppConfig
	tts        tts.Provider
	asr        asr.Recognizer
	llmClient  *llm.Client
	httpServer *http.Server
}

// loggingMiddleware wraps the HTTP handler to provide basic structured logging
// for all incoming requests.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		log.Printf("%s %s completed in %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func New(cfg config.AppConfig) (*Server, error) {
	llmClient, err := llm.NewClient(cfg.LLMServerURL, cfg.LLMDefaultModel)
	if err != nil {
		return nil, err
	}

	ttsProvider, err := tts.NewKokoroProvider(cfg)
	if err != nil {
		return nil, err
	}
	asrRecognizer, err := asr.NewSherpaRecognizer(cfg)
	if err != nil {
		return nil, err
	}

	s := &Server{
		cfg:       cfg,
		tts:       ttsProvider,
		asr:       asrRecognizer,
		llmClient: llmClient,
	}

	mux := http.NewServeMux()

	// Static assets (bundled frontend)
	fs := http.FileServer(http.Dir(cfg.StaticDir))
	mux.Handle("/public/", http.StripPrefix("/public/", fs))

	// Test endpoints
	mux.HandleFunc("/v1/test/tts", s.handleTestTTS)
	mux.HandleFunc("/v1/test/stt", s.handleTestSTT)
	mux.HandleFunc("/v1/test/record", s.handleTestRecord)
	mux.HandleFunc("/v1/test/llm", s.handleTestLLM)

	// Reserved production endpoints
	mux.HandleFunc("/v1/speech/tts", s.handleSpeechTTS)

	s.httpServer = &http.Server{
		Addr:         cfg.Addr,
		Handler:      loggingMiddleware(mux),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	return s, nil
}

// Start runs the HTTP server and blocks until it exits.
func (s *Server) Start() error {
	log.Printf("GoYYAI server listening on %s (TTS=%s, static=%s)", s.cfg.Addr, s.tts.Name(), s.cfg.StaticDir)
	return s.httpServer.ListenAndServe()
}

// Shutdown attempts a graceful shutdown with the configured timeouts.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// handleTestTTS implements /v1/test/tts?text=HiThere
// It generates a small WAV file that the browser can play directly.
func (s *Server) handleTestTTS(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	text := r.URL.Query().Get("text")
	if text == "" {
		text = "HiThere"
	}

	start := time.Now()
	audio, err := s.tts.Synthesize(ctx, text)
	elapsed := time.Since(start)
	if err != nil {
		http.Error(w, "failed to synthesize TTS: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "audio/wav")
	// Content-Disposition so browsers treat it as playable file.
	w.Header().Set("Content-Disposition", "inline; filename=\"test-tts.wav\"")
	w.Header().Set("X-Generation-Millis", strconv.FormatInt(elapsed.Milliseconds(), 10))

	_, _ = w.Write(audio)
}

// handleSpeechTTS implements the main /v1/speech/tts streaming endpoint.
// For now it behaves like /v1/test/tts but is separated so kokoro-backed
// streaming can be plugged in later without changing clients.
func (s *Server) handleSpeechTTS(w http.ResponseWriter, r *http.Request) {
	s.handleTestTTS(w, r)
}

// handleTestSTT implements /v1/test/stt?file=test.wav
// It expects the audio file to be present on disk (e.g. ./data/test.wav).
func (s *Server) handleTestSTT(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	filename := r.URL.Query().Get("file")
	if filename == "" {
		filename = "test.wav"
	}
	// By default look in ./data
	wavPath := filepath.Join("data", filepath.Clean(filename))

	start := time.Now()
	text, err := s.asr.Transcribe(ctx, wavPath)
	elapsed := time.Since(start)
	if err != nil {
		http.Error(w, "failed to transcribe audio: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := map[string]any{
		"text":       text,
		"file":       wavPath,
		"elapsed_ms": elapsed.Milliseconds(),
		"recognizer": s.asr.Name(),
	}
	writeJSON(w, resp)
}

// handleTestRecord serves an HTML page on GET that can record from the
// microphone and POST the result back to the same URL, and on POST it stores
// the received WAV bytes into ./<filename>.wav (default ./test.wav).
func (s *Server) handleTestRecord(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		recordPage := filepath.Join(s.cfg.StaticDir, "record.html")
		if _, err := os.Stat(recordPage); err != nil {
			http.Error(w, "record.html not found: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.ServeFile(w, r, recordPage)
	case http.MethodPost:
		filename := r.URL.Query().Get("filename")
		if filename == "" {
			filename = "test.wav"
		}
		// Basic sanitization to avoid directory traversal.
		filename = filepath.Base(filename)
		if filepath.Ext(filename) != ".wav" {
			filename += ".wav"
		}

		if err := r.ParseMultipartForm(32 << 20); err == nil && r.MultipartForm != nil {
			// Accept multipart/form-data with a "file" field.
			file, _, err := r.FormFile("file")
			if err != nil {
				http.Error(w, "failed to read uploaded file: "+err.Error(), http.StatusBadRequest)
				return
			}
			defer file.Close()

			if err := saveToDataDir(file, filename); err != nil {
				http.Error(w, "failed to save file: "+err.Error(), http.StatusInternalServerError)
				return
			}
		} else {
			// Fallback: treat body as raw WAV bytes.
			if err := saveToDataDir(r.Body, filename); err != nil {
				http.Error(w, "failed to save file: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}

		resp := map[string]any{
			"saved_as": filepath.Join("data", filename),
		}
		writeJSON(w, resp)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleTestLLM implements /v1/test/llm?text=Input&model=default
// It proxies the request to llama-server and reports timing information.
func (s *Server) handleTestLLM(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	text := r.URL.Query().Get("text")
	if text == "" {
		http.Error(w, "missing text query parameter", http.StatusBadRequest)
		return
	}
	model := r.URL.Query().Get("model")

	start := time.Now()
	resp, err := s.llmClient.Generate(ctx, text, model)
	elapsed := time.Since(start)
	if err != nil {
		http.Error(w, "failed to call LLM server: "+err.Error(), http.StatusBadGateway)
		return
	}

	out := map[string]any{
		"text":       resp.Text,
		"elapsed_ms": elapsed.Milliseconds(),
		"raw":        json.RawMessage(resp.Raw),
	}
	writeJSON(w, out)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		log.Printf("failed to write JSON response: %v", err)
	}
}

// saveToDataDir writes all bytes from r to ./data/<filename>, creating the
// directory if needed.
func saveToDataDir(r io.Reader, filename string) error {
	if err := os.MkdirAll("data", 0o755); err != nil {
		return err
	}
	dstPath := filepath.Join("data", filename)
	f, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, r)
	return err
}
