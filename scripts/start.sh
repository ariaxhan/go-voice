#!/bin/bash
#
# Start the Voice Hub system
#
# This script sets up everything:
# 1. TTS server (Chatterbox)
# 2. Voice Hub (message queue)
# 3. Claude terminals in tmux (Alpha, Beta)
# 4. STT listener (always-on voice input)
#
# Usage: ./scripts/start.sh
#        ./scripts/start.sh --terminals 3  # Start 3 terminals
#        ./scripts/start.sh --no-stt       # Don't start STT

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$PROJECT_DIR"

# Default settings
NUM_TERMINALS=2
START_STT=true
TERMINAL_NAMES=("Alpha" "Beta" "Gamma" "Delta" "Epsilon")

# Parse args
while [[ $# -gt 0 ]]; do
    case $1 in
        --terminals)
            NUM_TERMINALS="$2"
            shift 2
            ;;
        --no-stt)
            START_STT=false
            shift
            ;;
        *)
            echo "Unknown option: $1"
            exit 1
            ;;
    esac
done

echo "🚀 Starting Voice Hub System"
echo "   Terminals: $NUM_TERMINALS"
echo "   STT: $START_STT"
echo ""

# Check dependencies
if ! command -v tmux &> /dev/null; then
    echo "❌ tmux not found. Install with: brew install tmux"
    exit 1
fi

# Activate venv
if [ -d ".venv" ]; then
    source .venv/bin/activate
else
    echo "❌ .venv not found. Run: python3.11 -m venv .venv && pip install chatterbox-tts sounddevice webrtcvad openai-whisper"
    exit 1
fi

# Build Go binaries if needed
if [ ! -f "voicehub" ] || [ ! -f "voicepipe" ]; then
    echo "📦 Building Go binaries..."
    go build -o voicepipe ./cmd/voicepipe/
    go build -o voicehub ./cmd/voicehub/
fi

# Kill any existing processes
echo "🧹 Cleaning up old processes..."
pkill -f tts_server.py 2>/dev/null || true
pkill -f voicehub 2>/dev/null || true
pkill -f stt_listener.py 2>/dev/null || true

# Kill existing tmux sessions
for name in "${TERMINAL_NAMES[@]}"; do
    tmux kill-session -t "$name" 2>/dev/null || true
done

sleep 1

# Start TTS server
echo "🔊 Starting TTS server..."
python scripts/tts_server.py &
TTS_PID=$!
echo "   PID: $TTS_PID"

# Wait for TTS to load
echo "   Waiting for model to load..."
sleep 30  # Chatterbox takes ~30s to load
until curl -s http://127.0.0.1:8877/health | grep -q "ready"; do
    sleep 2
done
echo "   ✅ TTS ready"

# Start Voice Hub
echo "📡 Starting Voice Hub..."
./voicehub &
HUB_PID=$!
echo "   PID: $HUB_PID"
sleep 1

# Create tmux sessions for terminals
echo "💻 Creating terminal sessions..."
for ((i=0; i<NUM_TERMINALS; i++)); do
    name="${TERMINAL_NAMES[$i]}"
    echo "   Creating $name..."

    # Create tmux session
    tmux new-session -d -s "$name"

    # Just cd to project dir - user starts claude manually
    # (Claude Code is interactive, can't be piped)
    tmux send-keys -t "$name" "cd $PROJECT_DIR" Enter
    tmux send-keys -t "$name" "# Run: claude" Enter
    tmux send-keys -t "$name" "# Voice commands will be typed here" Enter

    echo "   ✅ $name ready"
done

# Start STT listener
if [ "$START_STT" = true ]; then
    echo "🎤 Starting STT listener..."
    python scripts/stt_listener.py &
    STT_PID=$!
    echo "   PID: $STT_PID"
fi

echo ""
echo "✅ Voice Hub System Running!"
echo ""
echo "📋 Commands:"
echo "   • Say 'Alpha, <command>' to send to Alpha"
echo "   • Say 'Beta, <command>' to send to Beta"
echo "   • Say 'switch to Alpha' to set default terminal"
echo "   • Say 'everyone, stop' to broadcast"
echo ""
echo "🖥️  To attach to a terminal:"
echo "   tmux attach -t Alpha"
echo "   tmux attach -t Beta"
echo ""
echo "🛑 To stop everything:"
echo "   ./scripts/stop.sh"
echo ""
echo "Press Ctrl+C to stop (or run ./scripts/stop.sh)"

# Wait for interrupt
wait
