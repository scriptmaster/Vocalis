"""
Kokoro Text-to-Speech Service

Provides a local TTS implementation using the Kokoro `KPipeline`, exposing a
simple interface for streaming WAV chunks, suitable for use with the existing
WebSocket `TTS_CHUNK` messages.
"""

from typing import Generator, Dict, Any
import io
import logging
import time

import soundfile as sf
from kokoro import KPipeline

logger = logging.getLogger(__name__)


class KokoroTTSClient:
    """
    Local TTS client using Kokoro.

    This client mirrors the interface of `TTSClient` enough for the websocket
    layer to treat it as a drop-in replacement when the Kokoro backend is
    enabled via configuration.
    """

    def __init__(
        self,
        lang_code: str = "b",
        voice: str = "af_heart",
        sample_rate: int = 24000,
    ):
        """
        Initialize the Kokoro TTS client.

        Args:
            lang_code: Kokoro language code
            voice: Voice identifier to use
            sample_rate: Output audio sample rate (Hz)
        """
        self.lang_code = lang_code
        self.voice = voice
        self.sample_rate = sample_rate

        # Match `TTSClient` interface where relevant
        self.output_format = "wav"
        self.timeout = None  # Not used, but kept for compatibility
        self.chunk_size = None  # Not used, but kept for compatibility

        # State tracking
        self.is_processing: bool = False
        self.last_processing_time: float = 0.0

        # Initialize Kokoro pipeline once and reuse
        logger.info(
            "Initializing Kokoro KPipeline(lang_code=%s, voice=%s, sample_rate=%s)",
            lang_code,
            voice,
            sample_rate,
        )
        self._pipeline = KPipeline(lang_code=self.lang_code)

    def stream_text_to_speech(self, text: str) -> Generator[bytes, None, None]:
        """
        Synchronously generate a stream of WAV-encoded audio chunks for `text`.

        This method is designed to be called from a background thread and
        yields WAV bytes for each chunk produced by Kokoro.

        Args:
            text: Text to convert to speech

        Yields:
            Raw WAV bytes for each Kokoro audio chunk
        """
        if not text.strip():
            logger.info("KokoroTTSClient received empty text, skipping synthesis")
            return

        self.is_processing = True
        start_time = time.perf_counter()

        try:
            generator = self._pipeline(text, voice=self.voice)

            for i, (gs, ps, audio) in enumerate(generator):
                chunk_start = time.perf_counter()

                # Encode this chunk to an in-memory WAV buffer
                buffer = io.BytesIO()
                sf.write(buffer, audio, self.sample_rate, format="WAV")
                buffer.seek(0)
                wav_bytes = buffer.read()

                chunk_end = time.perf_counter()
                elapsed = chunk_end - chunk_start
                total_elapsed = chunk_end - start_time
                token_count = len(gs.split()) if gs else 0
                time_per_token = elapsed / token_count if token_count else float("inf")

                logger.info(
                    "Kokoro chunk=%s tokens=%s "
                    "chunk_time=%.3fs total_time=%.3fs time_per_token=%.6fs "
                    "bytes=%s",
                    i,
                    token_count,
                    elapsed,
                    total_elapsed,
                    time_per_token,
                    len(wav_bytes),
                )

                # Yield encoded WAV bytes for this chunk
                yield wav_bytes

            self.last_processing_time = time.perf_counter() - start_time
            logger.info(
                "Kokoro TTS completed in %.3fs", self.last_processing_time
            )

        except Exception as e:
            logger.error(f"Kokoro TTS error: {e}")
            raise
        finally:
            self.is_processing = False

    def get_config(self) -> Dict[str, Any]:
        """
        Get Kokoro TTS configuration in a format similar to `TTSClient`.

        Returns:
            Dict containing the current configuration
        """
        return {
            "backend": "kokoro",
            "lang_code": self.lang_code,
            "voice": self.voice,
            "output_format": self.output_format,
            "sample_rate": self.sample_rate,
            "is_processing": self.is_processing,
            "last_processing_time": self.last_processing_time,
        }
