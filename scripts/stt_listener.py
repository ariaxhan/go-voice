#!/usr/bin/env python3
"""
Always-on speech-to-text listener with command routing.

When running:
- Listens to your microphone continuously
- Detects when you start/stop speaking (voice activity detection)
- Transcribes speech to text using Whisper
- Routes commands to appropriate Claude terminals via tmux

Usage:
    python stt_listener.py              # Route commands to terminals
    python stt_listener.py --no-route   # Just print transcriptions

Command formats:
    "Alpha, run the tests"      → sends to Alpha terminal
    "switch to Beta"            → sets Beta as default
    "everyone, stop"            → broadcasts to all

Toggle: Run = listening. Ctrl+C = stop.
"""

import argparse
import collections
import sys
from pathlib import Path

import numpy as np
import sounddevice as sd
import webrtcvad
import whisper

# Import router (same directory)
sys.path.insert(0, str(Path(__file__).parent))
from voice_router import route_command

# Audio settings
SAMPLE_RATE = 16000  # Whisper expects 16kHz
FRAME_DURATION_MS = 30  # Frame size for VAD (10, 20, or 30ms)
FRAME_SIZE = int(SAMPLE_RATE * FRAME_DURATION_MS / 1000)
CHANNELS = 1

# VAD settings
VAD_MODE = 3  # Aggressiveness (0-3, 3 = most aggressive filtering)
SPEECH_PAD_MS = 300  # Padding around speech
MIN_SPEECH_MS = 500  # Minimum speech duration to transcribe
MAX_SPEECH_MS = 30000  # Maximum recording length

# Calculate frame counts
SPEECH_PAD_FRAMES = int(SPEECH_PAD_MS / FRAME_DURATION_MS)
MIN_SPEECH_FRAMES = int(MIN_SPEECH_MS / FRAME_DURATION_MS)
MAX_SPEECH_FRAMES = int(MAX_SPEECH_MS / FRAME_DURATION_MS)


class STTListener:
    def __init__(self, model_name: str = "tiny.en", route_commands: bool = True):
        """
        Initialize the listener.

        Args:
            model_name: Whisper model (tiny.en, base.en, small.en, etc.)
            route_commands: If True, route commands to terminals via tmux
        """
        self.route_commands = route_commands

        # Load Whisper model
        print(f"Loading Whisper model '{model_name}'...", file=sys.stderr)
        self.model = whisper.load_model(model_name)
        print("Model loaded!", file=sys.stderr)

        # Initialize VAD
        self.vad = webrtcvad.Vad(VAD_MODE)

        # State
        self.is_speaking = False
        self.audio_buffer = []
        self.ring_buffer = collections.deque(maxlen=SPEECH_PAD_FRAMES)

    def process_frame(self, frame: bytes) -> str | None:
        """
        Process a single audio frame. Returns transcription when speech ends.
        """
        # Check if frame contains speech
        is_speech = self.vad.is_speech(frame, SAMPLE_RATE)

        if not self.is_speaking:
            # Not currently recording
            self.ring_buffer.append((frame, is_speech))

            # Check if we should start recording
            num_voiced = sum(1 for _, speech in self.ring_buffer if speech)
            if num_voiced > 0.9 * self.ring_buffer.maxlen:
                # Start recording
                self.is_speaking = True
                self.audio_buffer = [f for f, _ in self.ring_buffer]
                self.ring_buffer.clear()
        else:
            # Currently recording
            self.audio_buffer.append(frame)
            self.ring_buffer.append((frame, is_speech))

            # Check if we should stop recording
            num_unvoiced = sum(1 for _, speech in self.ring_buffer if not speech)

            # Stop if: enough silence, or max length reached
            if (num_unvoiced > 0.9 * self.ring_buffer.maxlen or
                len(self.audio_buffer) > MAX_SPEECH_FRAMES):

                # Only transcribe if enough speech
                if len(self.audio_buffer) >= MIN_SPEECH_FRAMES:
                    transcription = self.transcribe()
                    self.reset()
                    return transcription
                else:
                    self.reset()

        return None

    def reset(self):
        """Reset state for next utterance."""
        self.is_speaking = False
        self.audio_buffer = []
        self.ring_buffer.clear()

    def transcribe(self) -> str:
        """Transcribe the buffered audio."""
        # Convert frames to numpy array
        audio_data = b''.join(self.audio_buffer)
        audio_np = np.frombuffer(audio_data, dtype=np.int16).astype(np.float32) / 32768.0

        # Transcribe with Whisper
        result = self.model.transcribe(
            audio_np,
            language="en",
            fp16=False,  # CPU doesn't support fp16
        )

        return result["text"].strip()

    def run(self):
        """Main listening loop."""
        mode = "routing to terminals" if self.route_commands else "print only"
        print(f"🎤 Listening ({mode})... Ctrl+C to stop", file=sys.stderr)

        def audio_callback(indata, frames, time, status):
            if status:
                print(f"Audio status: {status}", file=sys.stderr)

            # Convert to bytes for VAD
            audio_bytes = (indata[:, 0] * 32768).astype(np.int16).tobytes()

            # Process in frame-sized chunks
            for i in range(0, len(audio_bytes), FRAME_SIZE * 2):
                frame = audio_bytes[i:i + FRAME_SIZE * 2]
                if len(frame) < FRAME_SIZE * 2:
                    continue

                transcription = self.process_frame(frame)
                if transcription:
                    # Got a transcription!
                    print(f"📝 {transcription}")
                    sys.stdout.flush()

                    # Route to terminal if enabled
                    if self.route_commands:
                        route_command(transcription)

        # Start audio stream
        with sd.InputStream(
            samplerate=SAMPLE_RATE,
            channels=CHANNELS,
            dtype=np.float32,
            blocksize=FRAME_SIZE,
            callback=audio_callback
        ):
            print("🟢 Recording active", file=sys.stderr)
            try:
                while True:
                    sd.sleep(100)
            except KeyboardInterrupt:
                print("\n🔴 Stopped", file=sys.stderr)


def main():
    parser = argparse.ArgumentParser(description="Always-on speech-to-text listener with command routing")
    parser.add_argument("--model", default="tiny.en", help="Whisper model (tiny.en, base.en, small.en)")
    parser.add_argument("--no-route", action="store_true", help="Don't route commands, just print")
    args = parser.parse_args()

    listener = STTListener(model_name=args.model, route_commands=not args.no_route)
    listener.run()


if __name__ == "__main__":
    main()
