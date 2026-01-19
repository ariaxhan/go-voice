#!/usr/bin/env python3
"""
Persistent TTS server using Chatterbox.
Loads model once, serves requests via HTTP.

Usage:
    python tts_server.py              # Start server on port 8877
    curl -X POST http://localhost:8877/speak -d "Hello world"
"""

import io
import os
import sys
import tempfile
import subprocess
from pathlib import Path

# FastAPI for the HTTP server
from fastapi import FastAPI, Request, HTTPException
from fastapi.responses import Response
import uvicorn

# TTS
from chatterbox.tts import ChatterboxTTS
import torchaudio

app = FastAPI()

# Global model - loaded once at startup
model = None

@app.on_event("startup")
async def load_model():
    """Load TTS model once when server starts."""
    global model
    print("Loading Chatterbox model...", file=sys.stderr)
    model = ChatterboxTTS.from_pretrained(device="cpu")
    print("Model loaded!", file=sys.stderr)

@app.post("/speak")
async def speak(request: Request):
    """
    Synthesize speech from text.

    Body: plain text to speak
    Returns: WAV audio
    """
    text = (await request.body()).decode("utf-8").strip()

    if not text:
        raise HTTPException(status_code=400, detail="No text provided")

    # Generate audio
    wav = model.generate(text)

    # Save to buffer
    buffer = io.BytesIO()
    torchaudio.save(buffer, wav, model.sr, format="wav")
    buffer.seek(0)

    return Response(
        content=buffer.read(),
        media_type="audio/wav"
    )

@app.post("/speak-and-play")
async def speak_and_play(request: Request):
    """
    Synthesize speech and play it locally.

    Body: plain text to speak
    Returns: "ok" after audio finishes playing
    """
    text = (await request.body()).decode("utf-8").strip()

    if not text:
        raise HTTPException(status_code=400, detail="No text provided")

    # Generate audio
    wav = model.generate(text)

    # Save to temp file
    with tempfile.NamedTemporaryFile(suffix=".wav", delete=False) as f:
        torchaudio.save(f.name, wav, model.sr)
        temp_path = f.name

    # Play audio (macOS)
    try:
        subprocess.run(["afplay", temp_path], check=True)
    finally:
        os.unlink(temp_path)

    return {"status": "ok", "text": text}

@app.get("/health")
async def health():
    """Health check endpoint."""
    return {"status": "ready", "model_loaded": model is not None}

if __name__ == "__main__":
    port = int(os.environ.get("TTS_PORT", 8877))
    print(f"Starting TTS server on port {port}...", file=sys.stderr)
    uvicorn.run(app, host="127.0.0.1", port=port, log_level="warning")
