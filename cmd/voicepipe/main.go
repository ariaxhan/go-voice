// voicepipe: Pipes text to VoiceHub for TTS
//
// Usage:
//   echo "Hello" | voicepipe                    # Uses hub (default)
//   echo "Hello" | voicepipe --direct           # Bypass hub, direct to TTS
//   echo "Hello" | voicepipe --name="Alpha"     # Set terminal name
//
// Requires: voicehub running (or --direct mode with TTS server)

package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// Message matches the hub's expected format
type Message struct {
	Terminal string `json:"terminal"`
	Text     string `json:"text"`
	Priority int    `json:"priority"`
}

func main() {
	// Parse flags
	name := flag.String("name", "", "Terminal name (default: auto-generated)")
	direct := flag.Bool("direct", false, "Bypass hub, send directly to TTS server")
	hubAddr := flag.String("hub", "127.0.0.1:8878", "Hub address")
	ttsURL := flag.String("tts", "http://127.0.0.1:8877/speak-and-play", "TTS server URL (for --direct mode)")
	priority := flag.Int("priority", 3, "Message priority (1=interrupt, 2=response, 3=status, 4=ambient)")
	flag.Parse()

	// Generate terminal name if not provided
	terminalName := *name
	if terminalName == "" {
		terminalName = fmt.Sprintf("term-%d", os.Getpid())
	}

	// Read text from stdin
	text := readStdin()
	if text == "" {
		fmt.Fprintln(os.Stderr, "No text provided")
		os.Exit(1)
	}

	var err error
	if *direct {
		// Direct mode: bypass hub
		err = speakDirect(*ttsURL, text)
	} else {
		// Hub mode: send to voicehub
		err = sendToHub(*hubAddr, terminalName, text, *priority)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// readStdin reads all text from stdin
func readStdin() string {
	var lines []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// sendToHub connects to voicehub and sends a message
func sendToHub(addr, terminal, text string, priority int) error {
	// Connect to hub
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("connecting to hub at %s: %w (is voicehub running?)", addr, err)
	}
	defer conn.Close()

	// Send registration (terminal name)
	reg := struct {
		Terminal string `json:"terminal"`
	}{Terminal: terminal}

	regBytes, _ := json.Marshal(reg)
	_, err = conn.Write(append(regBytes, '\n'))
	if err != nil {
		return fmt.Errorf("sending registration: %w", err)
	}

	// Send message
	msg := Message{
		Terminal: terminal,
		Text:     text,
		Priority: priority,
	}

	msgBytes, _ := json.Marshal(msg)
	_, err = conn.Write(append(msgBytes, '\n'))
	if err != nil {
		return fmt.Errorf("sending message: %w", err)
	}

	// Small delay to ensure message is sent before closing
	time.Sleep(100 * time.Millisecond)

	return nil
}

// speakDirect sends text directly to TTS server (bypasses hub)
func speakDirect(ttsURL, text string) error {
	client := &http.Client{
		Timeout: 5 * time.Minute,
	}

	req, err := http.NewRequest("POST", ttsURL, bytes.NewBufferString(text))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "text/plain")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("TTS request failed (is TTS server running?): %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("TTS returned %d: %s", resp.StatusCode, body)
	}

	return nil
}
