In a new branch called frontend, we are going to improve the frontend with these following featuers:

1. The audio capture must be continous even if there was a pause. add a small meter and a silence slider that the user can adjust to ensure anything beyond that silent knob is considered as voice. The captured voice is not immediately sent to the server, if there is an ongoing process of stt -> llm -> stt, wait for it to be completed and send the next chunk, in fact, until then add the voices to the queue.

2. the llm response should also be shown to the user as a text below.

3. silent handling should not passed to the llm and tts, instead it will be skipped based on the setting SKIP_LLM_FOR_SILENCE= in the backend .env setting to totally skip it., we will figure out an improvement on this later. Make this flag the default one.

commit these features. then create another commit for the following:

4. frontend settings panel will get a new setting similar to Vision (hide that Vision setting for now), named: WebGPU-TTS with a toggle button Enabled/Disabled with a description: When enabled, we will use transformer.js and webgpu similar to this one https://huggingface.co/spaces/webml-community/kokoro-webgpu
