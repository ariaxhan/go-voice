#!/bin/bash
#
# Stop the Voice Hub system
#

echo "🛑 Stopping Voice Hub System..."

# Terminal names to kill
TERMINAL_NAMES=("Alpha" "Beta" "Gamma" "Delta" "Epsilon")

# Kill tmux sessions
for name in "${TERMINAL_NAMES[@]}"; do
    if tmux has-session -t "$name" 2>/dev/null; then
        echo "   Killing $name..."
        tmux kill-session -t "$name"
    fi
done

# Kill processes
echo "   Stopping TTS server..."
pkill -f tts_server.py 2>/dev/null || true

echo "   Stopping Voice Hub..."
pkill -f voicehub 2>/dev/null || true

echo "   Stopping STT listener..."
pkill -f stt_listener.py 2>/dev/null || true

echo ""
echo "✅ All stopped"
