in this branch golang, cd into the goyyai dir where we will have an exact copy of the frontend files., but compile then into one public/bundle.min.js using esbuild bundler that includes even react and react-dom resolve it from https://esm.sh/<imported-name> using an esbuild plugin alright.

Then build the backend using pure golang onnx or ncnn. for ASR, use sherpa-ncnn and their golang ncnn lib.
for LLM use the llama-server inference server in the nearby docker compose service.

For TTS, use the option between kokoro onnx tts (using go onnx library from yalue: https://github.com/yalue/onnxruntime_go) or transformer.js based kokoro inside the browser, depending on the .env configuration or the endpoint being called. reserve an /v1/speech/tts endpoint for streaming the via http (not ws) for unity and other apps, even though the main one is /ws based. and even for a test: /v1/test/tts?text=HiThere will return an streaming audio file that the browser can directly play.

Same test endpoints for STT: /v1/test/stt?file=test.wav will check for the ./data/test.wav file and return the text from that audio file with the time taken as json keys.  /v1/test/record will open an html page that can record your voice from the browser microphone with an input box for the name of the file and store that into the ./filename.wav file. if no filename or invalid, default to test.wav

Same to test LLM: /v1/test/llm?text=Input&model=default which does an http api to llama-server with the given model or default (lfm) and returns the llm response with the time taken as json keys.

The docker compose will then build the linux x64 image for distroless: gcr.io/distroless/static-debian12
and these dockerfile s will work on any platform right, windows, linux, mac.

Models are also downloaded by checking the hf repo if not exists already during program startup in a new thread with console progress.
