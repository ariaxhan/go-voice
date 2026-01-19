#!/usr/bin/env python3
"""
Simple TTS script using Chatterbox.
Usage: echo "Hello" | python speak.py
   or: python speak.py "Hello world"
"""

import sys
import tempfile
import subprocess
from pathlib import Path

def speak(text: str, output_path: str | None = None):
    """Synthesize speech from text and play it."""
    from chatterbox.tts import ChatterboxTTS
    import torchaudio

    # Initialize model (downloads on first run)
    model = ChatterboxTTS.from_pretrained(device="cpu")

    # Generate audio
    wav = model.generate(text)

    # Save to file
    if output_path:
        out = Path(output_path)
    else:
        out = Path(tempfile.mktemp(suffix=".wav"))

    torchaudio.save(str(out), wav, model.sr)

    # Play audio (macOS)
    subprocess.run(["afplay", str(out)], check=True)

    # Cleanup if temp
    if not output_path:
        out.unlink()

if __name__ == "__main__":
    # Get text from args or stdin
    if len(sys.argv) > 1:
        text = " ".join(sys.argv[1:])
    else:
        text = sys.stdin.read().strip()

    if not text:
        print("Usage: echo 'text' | python speak.py", file=sys.stderr)
        sys.exit(1)

    speak(text)
