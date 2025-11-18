# Backend Codebase Flow Explanation

## Overview

Vocalis backend orchestrates three main services to provide speech-to-speech AI assistant capabilities:

1. **Transcription Service** (Whisper) - Converts speech to text
2. **LLM Service** - Generates intelligent responses
3. **TTS Service** - Converts text back to speech

## Architecture Flow

```
Frontend (Audio) 
    ↓
WebSocket Connection (/ws)
    ↓
Audio Processing
    ↓
┌─────────────────────────────────────┐
│  Transcription Service (Whisper)   │ ← Runs locally (already working ✓)
│  - Faster Whisper model            │
│  - CUDA/CPU support                │
└─────────────────────────────────────┘
    ↓ (transcribed text)
┌─────────────────────────────────────┐
│  LLM Service                       │ ← Requires external API server
│  - OpenAI-compatible endpoint      │
│  - Default: http://127.0.0.1:1234  │
│  - Manages conversation history     │
└─────────────────────────────────────┘
    ↓ (LLM response text)
┌─────────────────────────────────────┐
│  TTS Service                       │ ← Requires external API server
│  - OpenAI-compatible endpoint       │
│  - Default: http://localhost:5005  │
│  - Generates audio from text        │
└─────────────────────────────────────┘
    ↓ (audio data)
WebSocket Response
    ↓
Frontend (Audio Playback)
```

## Service Details

### 1. Transcription Service (`backend/services/transcription.py`)

**Status**: ✅ Working (based on your logs)

- **Technology**: Faster Whisper
- **Model**: `base` (configurable via `WHISPER_MODEL` env var)
- **Device**: Auto-detects CUDA if available, falls back to CPU
- **Compute Type**: `float16` for CUDA, `int8` for CPU
- **No External Dependencies**: Runs entirely locally

**Initialization**:
```python
transcription_service = WhisperTranscriber(
    model_size=cfg["whisper_model"],  # "base"
    sample_rate=cfg["audio_sample_rate"]  # 44100
)
```

### 2. LLM Service (`backend/services/llm.py`)

**Status**: ⚠️ Requires External Service

- **Endpoint**: `http://127.0.0.1:1234/v1/chat/completions` (default)
- **API Format**: OpenAI-compatible
- **Features**:
  - Conversation history management
  - System prompt support
  - Temperature control
  - Error handling with history recovery

**Configuration** (in `backend/config.py`):
```python
LLM_API_ENDPOINT = os.getenv("LLM_API_ENDPOINT", "http://127.0.0.1:1234/v1/chat/completions")
```

**How it works**:
1. Receives transcribed text from Whisper
2. Adds to conversation history
3. Sends POST request to LLM API with:
   - System prompt
   - Conversation history
   - User input
4. Receives response text
5. Adds response to conversation history

**Request Format**:
```json
{
  "model": "default",
  "messages": [
    {"role": "system", "content": "..."},
    {"role": "user", "content": "..."},
    {"role": "assistant", "content": "..."}
  ],
  "temperature": 0.7,
  "max_tokens": 2048
}
```

**Expected Response Format**:
```json
{
  "choices": [{
    "message": {
      "content": "Response text here"
    },
    "finish_reason": "stop"
  }],
  "model": "model-name"
}
```

### 3. TTS Service (`backend/services/tts.py`)

**Status**: ⚠️ Requires External Service

- **Endpoint**: `http://localhost:5005/v1/audio/speech` (default)
- **API Format**: OpenAI-compatible
- **Features**:
  - Synchronous and async audio generation
  - Streaming support
  - Multiple output formats (wav, mp3, opus, aac, flac)

**Configuration** (in `backend/config.py`):
```python
TTS_API_ENDPOINT = os.getenv("TTS_API_ENDPOINT", "http://localhost:5005/v1/audio/speech")
TTS_MODEL = os.getenv("TTS_MODEL", "tts-1")
TTS_VOICE = os.getenv("TTS_VOICE", "tara")
TTS_FORMAT = os.getenv("TTS_FORMAT", "wav")
```

**How it works**:
1. Receives LLM response text
2. Sends POST request to TTS API
3. Receives audio data (binary)
4. Encodes to base64
5. Sends to frontend via WebSocket

**Request Format**:
```json
{
  "model": "tts-1",
  "input": "Text to convert to speech",
  "voice": "tara",
  "response_format": "wav",
  "speed": 1.0
}
```

**Expected Response**: Binary audio data (WAV format by default)

## WebSocket Flow (`backend/routes/websocket.py`)

The WebSocket handler orchestrates the entire pipeline:

1. **Connection**: Client connects to `/ws` endpoint
2. **Audio Reception**: Receives base64-encoded audio chunks
3. **Processing Pipeline**:
   ```
   Audio → Transcription → LLM → TTS → Audio Response
   ```
4. **Status Updates**: Sends status messages throughout the process
5. **Error Handling**: Catches and reports errors at each stage

**Key Message Types**:
- `audio`: Incoming audio data
- `transcription`: Transcribed text
- `llm_response`: LLM-generated text
- `tts_chunk`: Audio chunks for playback
- `tts_start`/`tts_end`: TTS playback markers
- `status`: Processing status updates
- `error`: Error messages

## Prerequisites & Setup

### ✅ Already Working
- **Whisper Transcription**: Running locally with CUDA support

### ⚠️ Missing Prerequisites

#### 1. LLM API Server (Required)

You need to run a local LLM API server that implements OpenAI's chat completions endpoint.

**Recommended Options**:

**Option A: LM Studio** (Easiest)

**Step-by-Step Instructions (generalised):**

1. **Install or Open LM Studio**
   - Download from: https://lmstudio.ai/
   - Install and start LM Studio

2. **Load a Model**:
   - Click on the "Search" or "Browse" tab in the left sidebar
   - Search for a model (for example: `Vocalis-Q4_K_M` or `llama-3-8b-instruct`)
   - Click "Download" on your chosen model
   - Wait for the download to complete
   - Once downloaded, click "Load" to load the model into memory

3. **Start the Local Server**:
   - Click on the **Developer** tab (console icon) in the left sidebar (this is the server area below "Chat")
   - At the top you will see a **Status** indicator (e.g. `Stopped` / `Running`) with a toggle
   - Click the **Server Settings** button to open server options
   - In **Server Settings**, configure:
     - **Port**: Set to `1234` (or another port if needed)
     - **Server Type / API Mode**: Choose the OpenAI-compatible option (this is crucial)
     - Leave other options at defaults unless you know you need to change them
   - Close the settings panel
   - Use the **Status** toggle to switch the server from `Stopped` to `Running`

4. **Verify Server is Running**:
   - The Status should now show `Running`
   - You should see logs or status messages indicating the server started
   - Keep LM Studio open while using Vocalis (the server stops if you close LM Studio)

**Quick Visual Guide:**
```
LM Studio Interface:
├── Left Sidebar
│   ├── Search / Browse (to find and download models)
│   ├── Chat (for testing models)
│   └── Developer (console icon) ← click this
│       ├── Status: Stopped / Running  ← use this toggle
│       └── [Server Settings] button   ← opens port, server type, etc.
```

**Troubleshooting:**
- If port 1234 is already in use, change it in **Server Settings** and update your `.env` file accordingly
- Make sure the OpenAI-compatible server mode is selected (not e.g. a pure llama.cpp server mode)
- Ensure a model is loaded before starting the server

**Option B: Ollama**
- Install Ollama: https://ollama.ai/
- Run: `ollama serve`
- Configure endpoint in `.env`: `LLM_API_ENDPOINT=http://localhost:11434/v1/chat/completions`

**Option C: Text Generation WebUI**
- Install: https://github.com/oobabooga/text-generation-webui
- Enable OpenAI-compatible API
- Configure endpoint in `.env`

**Verification**:
```bash
curl http://127.0.0.1:1234/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "default",
    "messages": [{"role": "user", "content": "Hello"}]
  }'
```

#### 2. TTS API Server (Required)

You need to run a local TTS API server that implements OpenAI's audio/speech endpoint.

**Recommended Options**:

**Option A: Orpheus-FASTAPI** (High Quality)
- Repository: https://github.com/Lex-au/Orpheus-FastAPI
- Clone and follow setup instructions
- Start server on port 5005
- Provides rich, expressive voices

**Option B: Kokoro-FastAPI** (Fast)
- Repository: https://github.com/remsky/Kokoro-FastAPI
- Clone and follow setup instructions
- Start server on port 5005
- Optimized for low latency

**Verification**:
```bash
curl http://localhost:5005/v1/audio/speech \
  -H "Content-Type: application/json" \
  -d '{
    "model": "tts-1",
    "input": "Hello, this is a test",
    "voice": "tara"
  }' \
  --output test.wav
```

### Configuration

Create or edit `backend/.env` file:

```env
# LLM Configuration
LLM_API_ENDPOINT=http://127.0.0.1:1234/v1/chat/completions

# TTS Configuration
TTS_API_ENDPOINT=http://localhost:5005/v1/audio/speech
TTS_MODEL=tts-1
TTS_VOICE=tara
TTS_FORMAT=wav

# Whisper Configuration (already working)
WHISPER_MODEL=base
AUDIO_SAMPLE_RATE=44100
```

## Complete Request Flow Example

1. **User speaks**: "What's the weather like?"
2. **Frontend**: Captures audio, sends via WebSocket
3. **Backend receives**: Base64 audio data
4. **Whisper transcribes**: "What's the weather like?"
5. **Backend sends to LLM**:
   ```json
   POST http://127.0.0.1:1234/v1/chat/completions
   {
     "messages": [
       {"role": "system", "content": "You are a helpful assistant..."},
       {"role": "user", "content": "What's the weather like?"}
     ]
   }
   ```
6. **LLM responds**: "I don't have access to real-time weather data..."
7. **Backend sends to TTS**:
   ```json
   POST http://localhost:5005/v1/audio/speech
   {
     "input": "I don't have access to real-time weather data...",
     "voice": "tara"
   }
   ```
8. **TTS responds**: Binary WAV audio data
9. **Backend encodes**: Base64 audio
10. **Backend sends**: WebSocket message with audio chunk
11. **Frontend plays**: Audio response

## Troubleshooting

### LLM Service Issues

**Error**: `LLM API request error: Connection refused`
- **Solution**: Ensure LLM API server is running on port 1234
- Check: `curl http://127.0.0.1:1234/v1/models` (should list available models)

**Error**: `400 Bad Request`
- **Solution**: Check API endpoint format matches OpenAI spec
- Verify model name is correct

### TTS Service Issues

**Error**: `TTS API request error: Connection refused`
- **Solution**: Ensure TTS API server is running on port 5005
- Check: `curl http://localhost:5005/health` (if available)

**Error**: `Empty audio response`
- **Solution**: Verify TTS server is configured correctly
- Check voice name matches available voices

### General Issues

**Check service status**:
```bash
curl http://localhost:8000/health
```

This will show which services are initialized and ready.

## Summary

**Current Status**:
- ✅ Transcription (Whisper): Working
- ⚠️ LLM: Needs external API server on port 1234
- ⚠️ TTS: Needs external API server on port 5005

**Next Steps**:
1. Set up LLM API server (LM Studio recommended)
2. Set up TTS API server (Orpheus-FASTAPI or Kokoro-FastAPI)
3. Verify both services are accessible
4. Test the complete pipeline

The backend code is ready - it just needs the external LLM and TTS services to be running!

