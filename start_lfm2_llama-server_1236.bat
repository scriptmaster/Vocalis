@echo off

set MODEL_PATH="../models/LFM2-1.2B-Q8_0.gguf"

llama-server.exe -m "%MODEL_PATH%" --port 1236 --host 0.0.0.0

pause
