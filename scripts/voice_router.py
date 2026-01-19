#!/usr/bin/env python3
"""
Voice command router.

Parses voice commands and routes them to the appropriate terminal.
Uses tmux to send commands to Claude Code sessions.

Command formats:
    "Alpha, run the tests"           → sends "run the tests" to Alpha
    "Beta, what's the status"        → sends "what's the status" to Beta
    "everyone, stop"                 → broadcasts to all terminals
    "switch to Gamma"                → sets Gamma as default terminal
    "run the tests"                  → sends to default terminal

Setup:
    # Create tmux sessions for each terminal
    tmux new-session -d -s Alpha
    tmux new-session -d -s Beta

    # In each session, run Claude with voice output
    tmux send-keys -t Alpha 'claude | voicepipe --name="Alpha"' Enter
"""

import json
import os
import re
import subprocess
import sys
from pathlib import Path

# Known terminal names (can be extended)
TERMINAL_NAMES = ["alpha", "beta", "gamma", "delta", "epsilon"]

# State file for default terminal
STATE_FILE = Path.home() / ".voicehub" / "state.json"


def load_state() -> dict:
    """Load router state from file."""
    if STATE_FILE.exists():
        return json.loads(STATE_FILE.read_text())
    return {"default_terminal": "alpha"}


def save_state(state: dict):
    """Save router state to file."""
    STATE_FILE.parent.mkdir(parents=True, exist_ok=True)
    STATE_FILE.write_text(json.dumps(state, indent=2))


def parse_command(text: str) -> tuple[str | None, str]:
    """
    Parse a voice command to extract terminal name and command.

    Returns: (terminal_name, command)
    If no terminal specified, returns (None, command)
    """
    text = text.strip()
    text_lower = text.lower()

    # Clean up punctuation at end
    text_clean = re.sub(r'[.!?]+$', '', text_lower).strip()

    # Check for broadcast
    if text_clean.startswith("everyone") or text_clean.startswith("all terminals"):
        command = re.sub(r'^(everyone|all terminals),?\s*', '', text_clean)
        if command:
            return ("__broadcast__", command)

    # Check for "switch to X" or just terminal name alone
    switch_match = re.match(r'switch to (\w+)', text_clean)
    if switch_match:
        terminal = switch_match.group(1).lower()
        if terminal in TERMINAL_NAMES:
            return ("__switch__", terminal)

    # Check if they just said a terminal name (e.g., "beta", "alpha")
    if text_clean in TERMINAL_NAMES:
        return ("__switch__", text_clean)

    # Check for "X, command" or "X command" format
    for name in TERMINAL_NAMES:
        patterns = [
            rf'^{name}[,:]?\s+(.+)$',   # "alpha, do something" or "alpha do something"
            rf'^hey {name}[,:]?\s+(.+)$',  # "hey alpha, do something"
        ]
        for pattern in patterns:
            match = re.match(pattern, text_clean, re.IGNORECASE)
            if match:
                return (name, match.group(1))

    # No terminal specified, use default
    return (None, text_clean)


def list_tmux_sessions() -> list[str]:
    """Get list of running tmux sessions (preserves original case)."""
    try:
        result = subprocess.run(
            ["tmux", "list-sessions", "-F", "#{session_name}"],
            capture_output=True, text=True
        )
        if result.returncode == 0:
            return [s.strip() for s in result.stdout.strip().split('\n') if s.strip()]
    except FileNotFoundError:
        pass
    return []


def send_to_terminal(terminal: str, command: str) -> bool:
    """Send a command to a tmux session."""
    sessions = list_tmux_sessions()

    # Find matching session (case-insensitive match, use original case)
    target = None
    for session in sessions:
        if session.lower() == terminal.lower():
            target = session  # Use the actual session name with original case
            break

    if not target:
        print(f"❌ Terminal '{terminal}' not found. Running: {sessions}", file=sys.stderr)
        return False

    # Send keys to tmux session
    try:
        subprocess.run(
            ["tmux", "send-keys", "-t", target, command, "Enter"],
            check=True
        )
        print(f"✅ Sent to {terminal}: {command}", file=sys.stderr)
        return True
    except subprocess.CalledProcessError as e:
        print(f"❌ Failed to send to {terminal}: {e}", file=sys.stderr)
        return False


def broadcast(command: str) -> int:
    """Send command to all terminals. Returns count of successful sends."""
    sessions = list_tmux_sessions()
    count = 0
    for session in sessions:
        if session.lower() in TERMINAL_NAMES:
            if send_to_terminal(session, command):
                count += 1
    return count


def route_command(text: str) -> bool:
    """
    Route a voice command to the appropriate terminal.
    Returns True if command was routed successfully.
    """
    state = load_state()
    terminal, command = parse_command(text)

    # Handle special commands
    if terminal == "__switch__":
        state["default_terminal"] = command
        save_state(state)
        print(f"🔄 Switched default terminal to: {command}", file=sys.stderr)
        return True

    if terminal == "__broadcast__":
        count = broadcast(command)
        print(f"📢 Broadcast to {count} terminals: {command}", file=sys.stderr)
        return count > 0

    # Use default terminal if none specified
    if terminal is None:
        terminal = state.get("default_terminal", "alpha")

    return send_to_terminal(terminal, command)


def main():
    """CLI interface for testing."""
    if len(sys.argv) > 1:
        text = " ".join(sys.argv[1:])
    else:
        text = input("Enter command: ")

    route_command(text)


if __name__ == "__main__":
    main()
