package main

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/websocket/v2"
)

// Server holds global services and configuration.
type Server struct {
	Config      *Config
	Transcriber Transcriber
	TTS         *TTSClient
	Storage     *ConversationStorage
}

// NewServer constructs the Server with all services.
func NewServer() *Server {
	cfg := LoadConfig()
	s := &Server{
		Config:      cfg,
		Transcriber: NewHTTPTranscriber(cfg),
		TTS:         NewTTSClient(cfg),
		Storage:     NewConversationStorage(),
	}
	return s
}

// buildFrontend bundles the React frontend using esbuild into frontend/dist/bundle.js
// and creates a simple index.html that points at it.
func (s *Server) buildFrontend() error {
	log.Println("Building frontend with esbuild...")

	result := api.Build(api.BuildOptions{
		EntryPoints: []string{"frontend/src/main.tsx"},
		Bundle:      true,
		MinifySyntax: true,
		Sourcemap:   api.SourceMapNone,
		Outfile:     "frontend/dist/bundle.js",
		Platform:    api.PlatformBrowser,
		Format:      api.FormatESModule,
		LogLevel:    api.LogLevelInfo,
		Loader: map[string]api.Loader{
			".ts":   api.LoaderTS,
			".tsx":  api.LoaderTSX,
			".js":   api.LoaderJS,
			".jsx":  api.LoaderJSX,
			".css":  api.LoaderCSS,
			".png":  api.LoaderFile,
			".jpg":  api.LoaderFile,
			".jpeg": api.LoaderFile,
			".gif":  api.LoaderFile,
			".svg":  api.LoaderFile,
		},
	})

	if len(result.Errors) > 0 {
		for _, e := range result.Errors {
			log.Println("esbuild error:", e.Text)
		}
		return fiber.ErrInternalServerError
	}

	// Generate a minimal index.html that loads the bundle.
	indexHTML := `<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <link rel="icon" type="image/svg+xml" href="/favicon.ico" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Vocalis</title>
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/bundle.js"></script>
  </body>
</html>`

	if err := writeFileIfChanged("frontend/dist/index.html", []byte(indexHTML)); err != nil {
		return err
	}

	log.Println("Frontend build complete")
	return nil
}

// healthResponse mirrors the FastAPI /health payload.
type healthResponse struct {
	Status   string                 `json:"status"`
	Services map[string]bool        `json:"services"`
	Config   map[string]interface{} `json:"config"`
}

// Start launches the Fiber HTTP/WebSocket server.
func (s *Server) Start() error {
	// Build frontend once at startup.
	if err := s.buildFrontend(); err != nil {
		log.Printf("Failed to build frontend: %v", err)
	}

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
	}))

	// Health / root endpoints.
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Backend is running",
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		resp := healthResponse{
			Status: "ok",
			Services: map[string]bool{
				"transcription": true,
				"llm":           true,
				"tts":           true,
				"vision":        true,
			},
			Config: map[string]interface{}{
				"whisper_model": s.Config.WhisperModel,
				"tts_voice":     s.Config.TTSVoice,
				"websocket_port": s.Config.WebSocketPort,
			},
		}
		return c.JSON(resp)
	})

	app.Get("/config", func(c *fiber.Ctx) error {
		// Minimal config; extend as needed.
		return c.JSON(fiber.Map{
			"transcription": fiber.Map{
				"model_size": s.Config.WhisperModel,
			},
			"llm": fiber.Map{
				"api_endpoint": s.Config.LLMEndpoint,
			},
			"tts": fiber.Map{
				"api_endpoint": s.Config.TTSEndpoint,
				"voice":        s.Config.TTSVoice,
				"format":       s.Config.TTSFormat,
			},
			"system": s.Config,
		})
	})

	// Static files: serve frontend/dist.
	app.Static("/", "./frontend/dist")

	// WebSocket route: per-connection manager.
	app.Get("/ws", websocket.New(func(conn *websocket.Conn) {
		defer func() {
			_ = conn.Close()
		}()

		manager := NewWebSocketManager(s, conn)
		if err := manager.Run(); err != nil {
			log.Printf("websocket manager error: %v", err)
		}
	}))

	addr := s.Config.WebSocketHost + ":" + strconv.Itoa(s.Config.WebSocketPort)
	log.Printf("Starting Fiber server on %s ...", addr)
	return app.Listen(addr)
}

// writeFileIfChanged writes data to path only if content differs or file does not exist.
func writeFileIfChanged(path string, data []byte) error {
	existing, err := os.ReadFile(path)
	if err == nil {
		if bytes.Equal(existing, data) {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// For convenience when running `go run ./backend`
func main() {
	srv := NewServer()
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}


