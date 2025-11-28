SHELL := bash

CGO_ENV := CGO_ENABLED=1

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

# ---------------------------------------------------------------------------
# GoYYAI branch (pure Go backend + esbuild/esm.sh bundle)
# ---------------------------------------------------------------------------

.PHONY: goyyai-sync-frontend
goyyai-sync-frontend:
	rm -rf goyyai/frontend
	cp -r frontend goyyai/frontend

.PHONY: goyyai-build-frontend
goyyai-build-frontend:
	node goyyai/esbuild.config.mjs

.PHONY: goyyai-build-backend
goyyai-build-backend:
	$(CGO_ENV) go -C goyyai build ./...

.PHONY: goyyai-run
goyyai-run:
	$(CGO_ENV) go -C goyyai run .

.PHONY: goyyai-get-sherpa
goyyai-get-sherpa:
	go -C goyyai get github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx@latest
	go -C goyyai get github.com/youpy/go-wav@latest

.PHONY: goyyai-mod-tidy
goyyai-mod-tidy:
	go -C goyyai mod tidy

.PHONY: goyyai-fmt
goyyai-fmt:
	go -C goyyai fmt ./...

GOYYAI_COMPOSE_FILE := docker-compose.goyyai.yml

.PHONY: goyyai-docker-build
goyyai-docker-build:
	docker compose -f $(GOYYAI_COMPOSE_FILE) build

.PHONY: goyyai-docker-up
goyyai-docker-up:
	docker compose -f $(GOYYAI_COMPOSE_FILE) up

.PHONY: goyyai-docker-down
goyyai-docker-down:
	docker compose -f $(GOYYAI_COMPOSE_FILE) down