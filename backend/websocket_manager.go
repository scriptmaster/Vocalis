package main

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
)

// Message types (must match frontend/services/websocket.ts)
const (
	TypeAudio                = "audio"
	TypeTranscription        = "transcription"
	TypeLLMResponse          = "llm_response"
	TypeTTSChunk             = "tts_chunk"
	TypeTTSStart             = "tts_start"
	TypeTTSEnd               = "tts_end"
	TypeStatus               = "status"
	TypeError                = "error"
	TypeSystemPrompt         = "system_prompt"
	TypeSystemPromptUpdated  = "system_prompt_updated"
	TypeGreeting             = "greeting"
	TypeSilentFollowup       = "silent_followup"
	TypeUserProfile          = "user_profile"
	TypeUserProfileUpdated   = "user_profile_updated"
	TypeSaveSession          = "save_session"
	TypeSaveSessionResult    = "save_session_result"
	TypeLoadSession          = "load_session"
	TypeLoadSessionResult    = "load_session_result"
	TypeListSessions         = "list_sessions"
	TypeListSessionsResult   = "list_sessions_result"
	TypeDeleteSession        = "delete_session"
	TypeDeleteSessionResult  = "delete_session_result"
	TypeVisionSettings       = "vision_settings"
	TypeVisionSettingsUpdate = "vision_settings_updated"
	TypeVisionFileUpload     = "vision_file_upload"
	TypeVisionFileUploadRes  = "vision_file_upload_result"
	TypeVisionProcessing     = "vision_processing"
	TypeVisionReady          = "vision_ready"
)

// incomingMessage is a superset of fields from the frontend.
type incomingMessage struct {
	Type      string  `json:"type"`
	AudioData string  `json:"audio_data,omitempty"`
	ImageData string  `json:"image_data,omitempty"`
	Title     string  `json:"title,omitempty"`
	SessionID string  `json:"session_id,omitempty"`
	Name      string  `json:"name,omitempty"`
	Prompt    string  `json:"prompt,omitempty"`
	Tier      int     `json:"tier,omitempty"`
	Enabled   *bool   `json:"enabled,omitempty"`
	Timestamp string  `json:"timestamp,omitempty"`
}

// WebSocketManager handles a single WebSocket connection.
type WebSocketManager struct {
	server           *Server
	conn             *websocket.Conn
	llm              *LLMClient
	storage          *ConversationStorage
	systemPromptPath string
	userProfilePath  string
	visionSettingsPath string

	systemPrompt   string
	userProfile    map[string]interface{}
	visionSettings map[string]interface{}

	currentVisionContext string
	interruptPlayback    bool
}

func NewWebSocketManager(s *Server, conn *websocket.Conn) *WebSocketManager {
	m := &WebSocketManager{
		server:            s,
		conn:              conn,
		llm:               NewLLMClient(s.Config),
		storage:           s.Storage,
		systemPromptPath:  filepath.Join("prompts", "system_prompt.md"),
		userProfilePath:   filepath.Join("prompts", "user_profile.json"),
		visionSettingsPath: filepath.Join("prompts", "vision_settings.json"),
	}
	m.systemPrompt = m.loadSystemPrompt()
	m.userProfile = m.loadJSONFile(m.userProfilePath, map[string]interface{}{
		"name":        "",
		"preferences": map[string]interface{}{},
	})
	m.visionSettings = m.loadJSONFile(m.visionSettingsPath, map[string]interface{}{
		"enabled": false,
	})
	return m
}

func (m *WebSocketManager) Run() error {
	// Initial status message
	_ = m.sendStatus("connected", map[string]interface{}{
		"transcription_active": false,
		"llm_active":           false,
		"tts_active":           false,
	})

	for {
		var msg incomingMessage
		if err := m.conn.ReadJSON(&msg); err != nil {
			return err
		}
		if err := m.handleMessage(&msg); err != nil {
			log.Printf("websocket message error: %v", err)
		}
	}
}

func (m *WebSocketManager) handleMessage(msg *incomingMessage) error {
	switch msg.Type {
	case TypeAudio:
		if msg.AudioData == "" {
			return nil
		}
		audioBytes, err := base64.StdEncoding.DecodeString(msg.AudioData)
		if err != nil {
			return m.sendError("invalid audio data", err.Error())
		}
		return m.handleAudio(audioBytes)

	case TypeGreeting:
		return m.handleGreeting()

	case TypeSilentFollowup:
		return m.handleSilentFollowup(msg.Tier)

	case "interrupt":
		m.interruptPlayback = true
		return m.sendStatus("interrupted", nil)

	case "clear_history":
		m.llm.ClearHistory(true)
		return m.sendStatus("history_cleared", nil)

	case "get_system_prompt":
		return m.sendSystemPrompt()

	case "update_system_prompt":
		return m.updateSystemPrompt(msg.Prompt)

	case "get_user_profile":
		return m.sendUserProfile()

	case "update_user_profile":
		return m.updateUserProfile(msg.Name)

	case "get_vision_settings":
		return m.sendVisionSettings()

	case "update_vision_settings":
		if msg.Enabled == nil {
			return nil
		}
		return m.updateVisionSettings(*msg.Enabled)

	case TypeSaveSession:
		return m.handleSaveSession(msg.Title, msg.SessionID)

	case TypeLoadSession:
		if msg.SessionID == "" {
			return m.sendError("Session ID is required", "")
		}
		return m.handleLoadSession(msg.SessionID)

	case TypeListSessions:
		return m.handleListSessions()

	case TypeDeleteSession:
		if msg.SessionID == "" {
			return m.sendError("Session ID is required", "")
		}
		return m.handleDeleteSession(msg.SessionID)

	case TypeVisionFileUpload:
		return m.handleVisionFileUpload(msg.ImageData)

	case "ping":
		// Optional: respond with pong
		return m.conn.WriteJSON(map[string]interface{}{
			"type":      "pong",
			"timestamp": time.Now().Format(time.RFC3339),
		})

	case "pong":
		// Ignore
		return nil

	default:
		return m.sendError("Unknown message type", msg.Type)
	}
}

func (m *WebSocketManager) sendJSON(payload map[string]interface{}) error {
	if _, ok := payload["timestamp"]; !ok {
		payload["timestamp"] = time.Now().Format(time.RFC3339)
	}
	return m.conn.WriteJSON(payload)
}

func (m *WebSocketManager) sendStatus(status string, data map[string]interface{}) error {
	if data == nil {
		data = map[string]interface{}{}
	}
	return m.sendJSON(map[string]interface{}{
		"type":   TypeStatus,
		"status": status,
		"data":   data,
	})
}

func (m *WebSocketManager) sendError(message string, details string) error {
	return m.sendJSON(map[string]interface{}{
		"type":    TypeError,
		"error":   message,
		"details": map[string]interface{}{"detail": details},
	})
}

// --- Audio / LLM / TTS pipeline ---

func (m *WebSocketManager) handleAudio(audioBytes []byte) error {
	// Reset interrupt flag for this segment.
	m.interruptPlayback = false

	_ = m.sendStatus("audio_processing", map[string]interface{}{})
	_ = m.sendStatus("transcribing", map[string]interface{}{})

	tr, err := m.server.Transcriber.TranscribeWAV(audioBytes)
	if err != nil {
		return m.sendError("Audio processing error", err.Error())
	}

	// Send transcription
	_ = m.sendJSON(map[string]interface{}{
		"type":     TypeTranscription,
		"text":     tr.Text,
		"metadata": tr.Metadata,
	})

	if tr.Text == "" {
		// Empty transcription, still signal TTS_END for UI reset
		return m.sendJSON(map[string]interface{}{
			"type": TypeTTSEnd,
		})
	}

	// LLM
	_ = m.sendStatus("processing_llm", map[string]interface{}{})

	result, err := m.llm.GetResponse(tr.Text, m.systemPrompt, true, nil)
	if err != nil {
		return m.sendError("LLM error", err.Error())
	}

	_ = m.sendJSON(map[string]interface{}{
		"type": TypeLLMResponse,
		"text": result.Text,
		"metadata": map[string]interface{}{
			"processing_time": result.ProcessingTime,
			"finish_reason":   result.FinishReason,
			"model":           result.Model,
		},
	})

	// TTS
	return m.sendTTSResponse(result.Text)
}

func (m *WebSocketManager) sendTTSResponse(text string) error {
	if text == "" {
		return nil
	}

	// Signal TTS start
	_ = m.sendJSON(map[string]interface{}{
		"type": TypeTTSStart,
	})

	_ = m.sendStatus("generating_speech", map[string]interface{}{})

	audio, err := m.server.TTS.TextToSpeech(text)
	if err != nil {
		return m.sendError("TTS error", err.Error())
	}

	// If interrupted while TTS was generating, skip sending audio.
	if m.interruptPlayback {
		log.Println("TTS generation interrupted before sending audio")
		return nil
	}

	encoded := base64.StdEncoding.EncodeToString(audio)
	_ = m.sendJSON(map[string]interface{}{
		"type":        TypeTTSChunk,
		"audio_chunk": encoded,
		"format":      m.server.Config.TTSFormat,
	})

	// TTS end
	return m.sendJSON(map[string]interface{}{
		"type": TypeTTSEnd,
	})
}

// --- System prompt & user profile ---

func (m *WebSocketManager) loadSystemPrompt() string {
	defaultPrompt := "You are a helpful, friendly, and concise voice assistant."

	if err := os.MkdirAll(filepath.Dir(m.systemPromptPath), 0o755); err != nil {
		return defaultPrompt
	}

	b, err := os.ReadFile(m.systemPromptPath)
	if err != nil || len(b) == 0 {
		_ = os.WriteFile(m.systemPromptPath, []byte(defaultPrompt), 0o644)
		return defaultPrompt
	}
	return string(b)
}

func (m *WebSocketManager) loadJSONFile(path string, def map[string]interface{}) map[string]interface{} {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return def
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		_ = m.saveJSONFile(path, def)
		return def
	}
	var out map[string]interface{}
	if err := json.Unmarshal(b, &out); err != nil {
		return def
	}
	return out
}

func (m *WebSocketManager) saveJSONFile(path string, data map[string]interface{}) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func (m *WebSocketManager) sendSystemPrompt() error {
	return m.sendJSON(map[string]interface{}{
		"type":   TypeSystemPrompt,
		"prompt": m.systemPrompt,
	})
}

func (m *WebSocketManager) updateSystemPrompt(prompt string) error {
	if prompt == "" {
		return m.sendError("System prompt cannot be empty", "")
	}
	m.systemPrompt = prompt
	if err := os.WriteFile(m.systemPromptPath, []byte(prompt), 0o644); err != nil {
		return err
	}
	return m.sendJSON(map[string]interface{}{
		"type":    TypeSystemPromptUpdated,
		"success": true,
	})
}

func (m *WebSocketManager) sendUserProfile() error {
	name, _ := m.userProfile["name"].(string)
	return m.sendJSON(map[string]interface{}{
		"type": TypeUserProfile,
		"name": name,
	})
}

func (m *WebSocketManager) updateUserProfile(name string) error {
	m.userProfile["name"] = name
	if err := m.saveJSONFile(m.userProfilePath, m.userProfile); err != nil {
		return m.sendJSON(map[string]interface{}{
			"type":    TypeUserProfileUpdated,
			"success": false,
		})
	}
	return m.sendJSON(map[string]interface{}{
		"type":    TypeUserProfileUpdated,
		"success": true,
	})
}

// --- Vision settings & file upload (simplified placeholder) ---

func (m *WebSocketManager) sendVisionSettings() error {
	return m.sendJSON(map[string]interface{}{
		"type":    TypeVisionSettings,
		"enabled": m.visionSettings["enabled"],
	})
}

func (m *WebSocketManager) updateVisionSettings(enabled bool) error {
	m.visionSettings["enabled"] = enabled
	if err := m.saveJSONFile(m.visionSettingsPath, m.visionSettings); err != nil {
		return m.sendJSON(map[string]interface{}{
			"type":    TypeVisionSettingsUpdate,
			"success": false,
		})
	}
	return m.sendJSON(map[string]interface{}{
		"type":    TypeVisionSettingsUpdate,
		"success": true,
	})
}

func (m *WebSocketManager) handleVisionFileUpload(imageBase64 string) error {
	enabled, _ := m.visionSettings["enabled"].(bool)
	if !enabled {
		return m.sendError("Vision feature is not enabled", "")
	}

	// Acknowledge upload
	_ = m.sendJSON(map[string]interface{}{
		"type":    TypeVisionFileUploadRes,
		"success": true,
	})

	// Send processing status
	_ = m.sendJSON(map[string]interface{}{
		"type":   TypeVisionProcessing,
		"status": "Analyzing image...",
	})

	// For now, we don't have a Go-native vision model; this can be wired to an
	// external VISION_API_ENDPOINT in the future. We simply store a placeholder.
	m.currentVisionContext = "Vision analysis is not implemented in the Go backend yet."

	return m.sendJSON(map[string]interface{}{
		"type":    TypeVisionReady,
		"context": m.currentVisionContext,
	})
}

// --- Sessions ---

func (m *WebSocketManager) handleSaveSession(title, sessionID string) error {
	if len(m.llm.ConversationHistory) == 0 {
		return m.sendJSON(map[string]interface{}{
			"type":    TypeSaveSessionResult,
			"success": false,
			"error":   "Cannot save empty conversation",
		})
	}

	if sessionID == "" {
		sessionID = uuid.New().String()
	}

	if title == "" {
		// Use first user message as title if available.
		for _, msg := range m.llm.ConversationHistory {
			if msg.Role == "user" && msg.Content != "" {
				if len(msg.Content) > 30 {
					title = msg.Content[:30] + "..."
				} else {
					title = msg.Content
				}
				break
			}
		}
	}
	if title == "" {
		title = "Conversation " + time.Now().Format("2006-01-02 15:04")
	}

	session := &ConversationSession{
		ID:       sessionID,
		Title:    title,
		Messages: m.llm.ConversationHistory,
		Metadata: map[string]interface{}{},
	}
	if err := m.storage.SaveSession(session); err != nil {
		return m.sendError("Failed to save conversation", err.Error())
	}

	return m.sendJSON(map[string]interface{}{
		"type":       TypeSaveSessionResult,
		"success":    true,
		"session_id": sessionID,
	})
}

func (m *WebSocketManager) handleLoadSession(sessionID string) error {
	session, err := m.storage.LoadSession(sessionID)
	if err != nil {
		return m.sendError("Session not found", err.Error())
	}

	m.llm.ConversationHistory = session.Messages

	return m.sendJSON(map[string]interface{}{
		"type":         TypeLoadSessionResult,
		"success":      true,
		"session_id":   sessionID,
		"title":        session.Title,
		"message_count": len(session.Messages),
	})
}

func (m *WebSocketManager) handleListSessions() error {
	summaries, err := m.storage.ListSessions()
	if err != nil {
		return m.sendError("Failed to list sessions", err.Error())
	}
	return m.sendJSON(map[string]interface{}{
		"type":     TypeListSessionsResult,
		"sessions": summaries,
	})
}

func (m *WebSocketManager) handleDeleteSession(sessionID string) error {
	if err := m.storage.DeleteSession(sessionID); err != nil {
		return m.sendJSON(map[string]interface{}{
			"type":       TypeDeleteSessionResult,
			"success":    false,
			"session_id": sessionID,
		})
	}
	return m.sendJSON(map[string]interface{}{
		"type":       TypeDeleteSessionResult,
		"success":    true,
		"session_id": sessionID,
	})
}

// --- Greeting & silent follow-up (simplified but similar behavior) ---

func (m *WebSocketManager) handleGreeting() error {
	name, _ := m.userProfile["name"].(string)
	isReturning := len(m.llm.ConversationHistory) > 0

	var instruction string
	if name != "" {
		if isReturning {
			instruction = "Create a friendly greeting for " + name + " who just activated their microphone. Be brief and conversational, but treat it like you've met them before. Do not do anything else."
		} else {
			instruction = "Create a friendly greeting for " + name + " who just activated their microphone. Be brief and conversational, but treat it like you're meeting them for the first time. Do not do anything else."
		}
	} else {
		if isReturning {
			instruction = "Create a friendly greeting for someone who just activated their microphone. Be brief and conversational, but treat it like you've met them before. Do not do anything else."
		} else {
			instruction = "Create a friendly greeting for someone who just activated their microphone. Be brief and conversational, but treat it like you're meeting them for the first time. Do not do anything else."
		}
	}

	// Run LLM without adding to history.
	result, err := m.llm.GetResponse(instruction, m.systemPrompt, false, floatPtr(0.7))
	if err != nil {
		return m.sendError("Greeting error", err.Error())
	}

	_ = m.sendJSON(map[string]interface{}{
		"type": TypeLLMResponse,
		"text": result.Text,
		"metadata": map[string]interface{}{
			"processing_time": result.ProcessingTime,
			"finish_reason":   result.FinishReason,
			"model":           result.Model,
		},
	})

	return m.sendTTSResponse(result.Text)
}

func (m *WebSocketManager) handleSilentFollowup(tier int) error {
	var userInput string
	switch tier {
	case 0:
		userInput = "[silent]"
	case 1:
		userInput = "[no response]"
	default:
		userInput = "[still waiting]"
	}

	result, err := m.llm.GetResponse(userInput, m.systemPrompt, false, floatPtr(0.7))
	if err != nil {
		return m.sendError("Follow-up error", err.Error())
	}

	_ = m.sendJSON(map[string]interface{}{
		"type": TypeLLMResponse,
		"text": result.Text,
		"metadata": map[string]interface{}{
			"processing_time": result.ProcessingTime,
			"finish_reason":   result.FinishReason,
			"model":           result.Model,
		},
	})

	return m.sendTTSResponse(result.Text)
}

func floatPtr(f float64) *float64 { return &f }


