SHELL := bash

# ---------------------------------------------------------------------------
# Go backend (Fiber + WebSocket + esbuild bundling)
# ---------------------------------------------------------------------------

.PHONY: backend-run
backend-run:
	go run ./backend

.PHONY: backend-build
backend-build:
	go build -o bin/vocalis-backend ./backend

# ---------------------------------------------------------------------------
# Llama servers (Windows-only, use the .bat launchers)
# ---------------------------------------------------------------------------

.PHONY: start-orpheus-llama
start-orpheus-llama:
	cmd.exe /C start_orpheus_llama-server_1235.bat

.PHONY: start-lfm2-llama
start-lfm2-llama:
	cmd.exe /C start_lfm2_llama-server_1236.bat

.PHONY: start-llama-all
start-llama-all:
	cmd.exe /C start_orpheus_llama-server_1235.bat
	cmd.exe /C start_lfm2_llama-server_1236.bat


frontend-commit-step1:
	git add frontend/src/services/audio.ts frontend/src/components/ChatInterface.tsx backend/routes/websocket.py backend/config.py
	git commit -m "feat(frontend): continuous capture, queuing, LLM text, and skip silent follow-ups"

frontend-commit-step2:
	git add frontend/src/components/PreferencesModal.tsx
	git commit -m "feat(frontend): add WebGPU-TTS preference and hide Vision setting"
