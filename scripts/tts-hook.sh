#!/bin/bash
#
# Claude Code Stop hook: Speak Claude's last response
#
# This reads the transcript, extracts the last assistant message,
# and sends it to voicepipe for TTS.
#
# Install:
#   1. Copy to project: cp scripts/tts-hook.sh .claude/hooks/
#   2. Make executable: chmod +x .claude/hooks/tts-hook.sh
#   3. Add to .claude/settings.json (see below)
#
# Settings.json:
# {
#   "hooks": {
#     "Stop": [{
#       "hooks": [{
#         "type": "command",
#         "command": ".claude/hooks/tts-hook.sh"
#       }]
#     }]
#   }
# }

set -e

# Read hook input from stdin
INPUT=$(cat)

# Extract transcript path from JSON input
TRANSCRIPT_PATH=$(echo "$INPUT" | jq -r '.transcript_path // empty')

if [ -z "$TRANSCRIPT_PATH" ] || [ ! -f "$TRANSCRIPT_PATH" ]; then
    exit 0
fi

# Find voicepipe (try common locations)
VOICEPIPE=""
for path in \
    "$HOME/Documents/Vaults/CollabVault/projects/go-voice/voicepipe" \
    "./voicepipe" \
    "../voicepipe" \
    "$(dirname "$0")/../../voicepipe"; do
    if [ -x "$path" ]; then
        VOICEPIPE="$path"
        break
    fi
done

if [ -z "$VOICEPIPE" ]; then
    exit 0  # Silently skip if voicepipe not found
fi

# Check if TTS server is running
if ! curl -s --connect-timeout 1 http://127.0.0.1:8877/health > /dev/null 2>&1; then
    exit 0  # Skip if TTS not running
fi

# Extract the last assistant message from transcript
# The transcript is JSONL (one JSON object per line)
LAST_RESPONSE=$(tac "$TRANSCRIPT_PATH" | while read -r line; do
    role=$(echo "$line" | jq -r '.type // .role // empty' 2>/dev/null)
    if [ "$role" = "assistant" ]; then
        # Extract text content
        content=$(echo "$line" | jq -r '
            if .message.content then
                .message.content | if type == "array" then
                    map(select(.type == "text") | .text) | join(" ")
                else
                    .
                end
            elif .content then
                .content | if type == "array" then
                    map(select(.type == "text") | .text) | join(" ")
                else
                    .
                end
            else
                empty
            end
        ' 2>/dev/null)
        if [ -n "$content" ] && [ "$content" != "null" ]; then
            echo "$content"
            break
        fi
    fi
done)

# Skip if no response found or too short
if [ -z "$LAST_RESPONSE" ] || [ ${#LAST_RESPONSE} -lt 5 ]; then
    exit 0
fi

# Truncate very long responses (first 1000 chars)
if [ ${#LAST_RESPONSE} -gt 1000 ]; then
    LAST_RESPONSE="${LAST_RESPONSE:0:1000}... Response truncated for speech."
fi

# Get terminal name from environment or default
TERMINAL_NAME="${VOICEHUB_TERMINAL:-Claude}"

# Send to voicepipe (async, don't block Claude)
echo "$LAST_RESPONSE" | "$VOICEPIPE" --name="$TERMINAL_NAME" &
