package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// ConversationSession mirrors the Python JSON structure used for sessions.
type ConversationSession struct {
	ID        string                 `json:"id"`
	Title     string                 `json:"title"`
	CreatedAt string                 `json:"created_at"`
	UpdatedAt string                 `json:"updated_at"`
	Messages  []ChatMessage          `json:"messages"`
	Metadata  map[string]interface{} `json:"metadata"`
}

type ConversationSummary struct {
	ID        string                 `json:"id"`
	Title     string                 `json:"title"`
	CreatedAt string                 `json:"created_at"`
	UpdatedAt string                 `json:"updated_at"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// ConversationStorage stores sessions in JSON files under conversations/.
type ConversationStorage struct {
	Dir string
}

func NewConversationStorage() *ConversationStorage {
	dir := "conversations"
	_ = os.MkdirAll(dir, 0o755)
	return &ConversationStorage{Dir: dir}
}

func (s *ConversationStorage) sessionPath(id string) string {
	return filepath.Join(s.Dir, fmt.Sprintf("%s.json", id))
}

// SaveSession writes a session to disk.
func (s *ConversationStorage) SaveSession(session *ConversationSession) error {
	now := time.Now().Format(time.RFC3339)
	if session.CreatedAt == "" {
		session.CreatedAt = now
	}
	session.UpdatedAt = now

	path := s.sessionPath(session.ID)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(session)
}

// LoadSession loads a session by ID.
func (s *ConversationStorage) LoadSession(id string) (*ConversationSession, error) {
	path := s.sessionPath(id)
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var session ConversationSession
	if err := json.NewDecoder(f).Decode(&session); err != nil {
		return nil, err
	}
	return &session, nil
}

// ListSessions returns summaries for all sessions, sorted by updated_at desc.
func (s *ConversationStorage) ListSessions() ([]ConversationSummary, error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, err
	}

	var sessions []ConversationSummary
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if filepath.Ext(e.Name()) != ".json" {
			continue
		}
		path := filepath.Join(s.Dir, e.Name())
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		var sData ConversationSession
		if err := json.NewDecoder(f).Decode(&sData); err == nil {
			sessions = append(sessions, ConversationSummary{
				ID:        sData.ID,
				Title:     sData.Title,
				CreatedAt: sData.CreatedAt,
				UpdatedAt: sData.UpdatedAt,
				Metadata:  sData.Metadata,
			})
		}
		f.Close()
	}

	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].UpdatedAt > sessions[j].UpdatedAt
	})

	return sessions, nil
}

// DeleteSession removes a session file.
func (s *ConversationStorage) DeleteSession(id string) error {
	path := s.sessionPath(id)
	if _, err := os.Stat(path); err != nil {
		return err
	}
	return os.Remove(path)
}


