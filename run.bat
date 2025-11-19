@echo off
echo === Starting Vocalis ===

start cmd /k "call start_lfm2_llama-server_1236.bat"

:: Start backend in a new window
start cmd /k "call .\env\Scripts\activate && uv run python -m backend.main"

:: Wait a moment for backend to initialize
timeout /t 2 /nobreak > nul

:: Start frontend in a new window
start cmd /k "cd frontend && npm run dev"

echo === Vocalis servers started ===
echo Frontend: http://localhost:5173 (or your Vite port)
echo Backend: http://localhost:8000 (or your FastAPI port)
