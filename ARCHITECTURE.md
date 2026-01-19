# Voice Hub: Multi-Terminal Claude Orchestrator

**Goal:** Voice-control multiple Claude Code terminals. Hear them respond without chaos.

---

## The Vision

```
                         ┌──────────────────────────────────────┐
                         │            VOICE HUB (Go)            │
                         │                                      │
    ┌───────────┐        │  ┌─────────┐  ┌─────────┐  ┌──────┐ │        ┌───────────┐
    │    You    │──STT──▶│  │ Router  │  │  Queue  │  │ State│ │──TTS──▶│  Speaker  │
    │  (voice)  │        │  └────┬────┘  └────┬────┘  └──────┘ │        │  (you)    │
    └───────────┘        │       │            │                 │        └───────────┘
                         └───────┼────────────┼─────────────────┘
                                 │            │
              ┌──────────────────┼────────────┼──────────────────┐
              │                  │            │                  │
              ▼                  ▼            ▼                  ▼
        ┌──────────┐       ┌──────────┐ ┌──────────┐       ┌──────────┐
        │ Terminal │       │ Terminal │ │ Terminal │       │ Terminal │
        │  "Alpha" │       │  "Beta"  │ │ "Gamma"  │       │  "Delta" │
        │  Claude  │       │  Claude  │ │  Claude  │       │  Claude  │
        └──────────┘       └──────────┘ └──────────┘       └──────────┘
```

---

## Core Behaviors

### Output (Claude → You)
- Each terminal pipes output to Voice Hub
- Hub queues messages (no overlapping voices)
- Priority system: urgent responses jump queue
- Optional: Different voice per terminal (identify who's speaking)

### Input (You → Claude)
- Wake word or push-to-talk activates mic
- Voice commands routed to specific terminal:
  - "Alpha, run the tests"
  - "Beta, what's the status?"
  - "Everyone, stop" (broadcast)
- Natural language parsing for terminal targeting

### State Management
- Track which terminal is "focused"
- Track what each terminal is doing
- Handle terminal lifecycle (spawn, kill, rename)

---

## Voice Commands (Examples)

```
"Hey Claude"                    → Wake, listen for command
"Alpha, build the project"      → Route to Alpha terminal
"What's Beta working on?"       → Query state, respond via TTS
"Switch to Gamma"               → Change focus
"Read that again"               → Replay last TTS from focused terminal
"Everyone pause"                → Broadcast interrupt
"Spawn a new terminal, call it Delta"  → Create new Claude Code instance
"Kill Beta"                     → Terminate terminal
```

---

## Architecture Components

### 1. Voice Hub Daemon (`voicehub`)
The central orchestrator. Runs as background process.

```
voicehub/
├── main.go              # Daemon entry point
├── internal/
│   ├── hub/
│   │   └── hub.go       # Central coordinator
│   ├── router/
│   │   └── router.go    # Command parsing & routing
│   ├── queue/
│   │   └── queue.go     # TTS output queue (priority)
│   ├── terminal/
│   │   └── terminal.go  # Terminal connection management
│   ├── stt/
│   │   └── stt.go       # Speech-to-text (Whisper)
│   ├── tts/
│   │   └── tts.go       # Text-to-speech (Chatterbox)
│   └── audio/
│       └── audio.go     # Mic input, speaker output
└── cmd/
    ├── voicehub/        # The daemon
    └── voicepipe/       # Pipe helper for terminals
```

### 2. Voice Pipe (`voicepipe`)
Thin client that each terminal runs. Pipes Claude output to hub.

```bash
# In each terminal, Claude Code runs like:
claude | voicepipe --name="Alpha"
```

Or via Claude Code hook:
```bash
# .claude/hooks/post-response.sh
echo "$RESPONSE" | voicepipe --name="$TERMINAL_NAME"
```

### 3. Communication Protocol
Hub ↔ Terminals communicate via:
- **Option A:** Unix domain sockets (fast, local)
- **Option B:** TCP localhost (simpler)
- **Option C:** Named pipes/FIFOs (simplest)

Message format (JSON):
```json
// Terminal → Hub (output to speak)
{
  "type": "speak",
  "terminal": "Alpha",
  "text": "I've finished running the tests. All 42 passed.",
  "priority": "normal"
}

// Hub → Terminal (command to execute)
{
  "type": "command",
  "terminal": "Alpha",
  "text": "run the tests"
}
```

---

## Learning Phases (Revised)

### Phase 1: Go Foundations
**Goal:** Comfortable with syntax before building
**Exercises:**
- Variables, functions, error handling
- Structs and methods
- Reading/writing files
- Basic CLI with flags

---

### Phase 2: Simple Pipe
**Goal:** `echo "hello" | voicepipe` → plays audio
**Learn:**
- `bufio.Scanner` for stdin
- `os/exec` for calling Chatterbox
- Temp files for audio
- Playing audio (`afplay` on macOS)

**Milestone:** Pipe any text, hear it spoken.

---

### Phase 3: Hub Daemon
**Goal:** Central process that accepts connections
**Learn:**
- `net` package (TCP or Unix sockets)
- Goroutines for concurrent connections
- `sync` package (mutexes, wait groups)
- Daemon patterns (background process)

**Milestone:** Hub runs, pipes connect to it.

---

### Phase 4: TTS Queue
**Goal:** Multiple terminals, one voice at a time
**Learn:**
- Channels as queues
- Priority queue implementation
- Select with multiple channels
- Buffered vs unbuffered channels

**Milestone:** Three terminals talking, no overlap.

---

### Phase 5: Voice Input (STT)
**Goal:** Speak commands instead of typing
**Learn:**
- Audio capture (portaudio or shelling to `sox`)
- Streaming to Whisper
- Wake word detection (or push-to-talk)
- Command parsing

**Milestone:** "Alpha, what time is it?" → routes correctly.

---

### Phase 6: Smart Routing
**Goal:** Natural language terminal targeting
**Learn:**
- Simple NLP (keyword matching first)
- State machine for conversation context
- Fuzzy matching terminal names
- Broadcast vs targeted commands

**Milestone:** Conversational control of multiple terminals.

---

### Phase 7: Dashboard
**Goal:** Centralized control center
**Learn:**
- Bubble Tea (terminal UI framework)
- Model-Update-View architecture
- Real-time state display
- Keyboard shortcuts

**Build:**
- Live view of all terminals (name, status, last message)
- Queue visualization (what's waiting to be spoken)
- Hotkey to switch focus
- Spawn/kill terminals from dashboard

---

### Phase 8: Polish
**Goal:** Actually pleasant to use
**Build:**
- Voice feedback ("Routing to Alpha...")
- Error recovery (terminal died, reconnect)
- Config file for voices, priorities, wake word
- Persistent terminal sessions across restarts

---

## Go Concepts You'll Master

| Concept | Where You'll Use It |
|---------|---------------------|
| Goroutines | Every connection, audio streams |
| Channels | Queue, routing, signals |
| Select | Multiplexing inputs |
| Mutexes | Shared state (terminal registry) |
| Interfaces | Abstract STT/TTS backends |
| Context | Cancellation, timeouts |
| net package | Socket programming |
| os/exec | Subprocess management |
| encoding/json | Wire protocol |
| flag/cobra | CLI arguments |

---

## Queue Priority System

```
Priority Levels:
1. INTERRUPT  - "Stop", "Cancel", errors
2. RESPONSE   - Direct answers to your questions
3. STATUS     - Progress updates, completions
4. AMBIENT    - Logs, verbose output (maybe skip TTS)

Queue Behavior:
- INTERRUPT: Cuts current audio, plays immediately
- RESPONSE: Front of queue
- STATUS: Back of queue
- AMBIENT: Only if queue empty, or skip entirely
```

---

## Terminal Identity

Each terminal has:
```go
type Terminal struct {
    Name     string    // "Alpha", "Beta", etc.
    Voice    string    // TTS voice/style (optional: different per terminal)
    Focused  bool      // Is this the "active" terminal?
    Status   string    // "idle", "working", "waiting"
    LastSeen time.Time // For health checks
}
```

Voice differentiation options:
- Different Chatterbox voices
- Prefix: "Alpha says: ..."
- Tone/speed variations

---

## MVP Checkpoint

**Minimum to feel the magic:**
1. Hub daemon running
2. Two terminals piping to it
3. Queue prevents overlap
4. You hear both, in order

**No voice input yet** — just `echo "test" | voicepipe --name=Alpha`

This alone teaches 70% of the Go concepts.

---

## Decisions Made

- [x] **Activation:** Both wake word AND hotkey (redundancy is good)
- [x] **Voices:** Different per terminal (know who's talking)
- [x] **Dashboard:** Yes — centralized management UI
- [ ] Ambient output: TBD (probably skip or summarize)
- [ ] Terminal naming: TBD

---

## Ready?

**Next:** Install Go, write Phase 1 exercises, get comfortable with syntax.

Then we build the simple pipe (Phase 2) — text in, voice out.
