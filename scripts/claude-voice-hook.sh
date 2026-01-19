#!/bin/bash
#
# Claude Code hook: Speak Claude's responses
#
# Install this as a Claude Code hook to have responses spoken aloud.
#
# Setup:
#   mkdir -p ~/.claude/hooks
#   cp scripts/claude-voice-hook.sh ~/.claude/hooks/post-response.sh
#   chmod +x ~/.claude/hooks/post-response.sh
#
# The hook receives the response text via stdin or $CLAUDE_RESPONSE env var.

PROJECT_DIR="${VOICEHUB_PROJECT:-$HOME/Documents/Vaults/CollabVault/projects/go-voice}"
TERMINAL_NAME="${VOICEHUB_TERMINAL:-Claude}"

# Check if voicepipe exists
if [ ! -f "$PROJECT_DIR/voicepipe" ]; then
    exit 0  # Silently skip if not set up
fi

# Check if hub is running
if ! curl -s http://127.0.0.1:8877/health > /dev/null 2>&1; then
    exit 0  # Skip if TTS server not running
fi

# Get response text
if [ -n "$CLAUDE_RESPONSE" ]; then
    RESPONSE="$CLAUDE_RESPONSE"
else
    # Read from stdin
    RESPONSE=$(cat)
fi

# Skip empty responses
if [ -z "$RESPONSE" ]; then
    exit 0
fi

# Truncate very long responses (speak first 500 chars)
if [ ${#RESPONSE} -gt 500 ]; then
    RESPONSE="${RESPONSE:0:500}... (truncated)"
fi

# Send to voicepipe
echo "$RESPONSE" | "$PROJECT_DIR/voicepipe" --name="$TERMINAL_NAME" 2>/dev/null
