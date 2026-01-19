// voicehub: Central daemon that orchestrates multiple Claude terminals
//
// - Accepts connections from voicepipe clients
// - Queues messages so voices don't overlap
// - Plays them one at a time through TTS
//
// Usage: ./voicehub
//
// This teaches: TCP servers, goroutines, channels, JSON, concurrency

package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// Message represents a TTS request from a terminal
type Message struct {
	Terminal string `json:"terminal"` // Which terminal sent this
	Text     string `json:"text"`     // What to speak
	Priority int    `json:"priority"` // 1=interrupt, 2=response, 3=status, 4=ambient
}

// Hub is the central coordinator
type Hub struct {
	// Queue of messages to speak (channel = Go's concurrent queue)
	queue chan Message

	// Track connected terminals
	terminals map[string]net.Conn
	termMu    sync.RWMutex // Mutex protects the map from concurrent access

	// TTS server URL
	ttsURL string

	// HTTP client for TTS requests
	httpClient *http.Client
}

// NewHub creates a new hub instance
func NewHub(ttsURL string) *Hub {
	return &Hub{
		// Buffered channel: can hold 100 messages before blocking
		queue:     make(chan Message, 100),
		terminals: make(map[string]net.Conn),
		ttsURL:    ttsURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

// Run starts the hub's main loops
func (h *Hub) Run(addr string) error {
	// Start the speaker goroutine (processes queue)
	go h.speaker()

	// Start TCP server
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}
	defer listener.Close()

	log.Printf("VoiceHub listening on %s", addr)

	// Handle graceful shutdown
	go h.handleShutdown(listener)

	// Accept connections forever
	for {
		conn, err := listener.Accept()
		if err != nil {
			// Check if we're shutting down
			select {
			case <-h.queue:
				return nil // Shutting down
			default:
				log.Printf("Accept error: %v", err)
				continue
			}
		}

		// Handle each connection in its own goroutine
		go h.handleConnection(conn)
	}
}

// handleConnection processes messages from a single terminal
func (h *Hub) handleConnection(conn net.Conn) {
	defer conn.Close()

	// Read terminal name from first line
	reader := bufio.NewReader(conn)
	nameLine, err := reader.ReadString('\n')
	if err != nil {
		log.Printf("Failed to read terminal name: %v", err)
		return
	}

	// Parse the registration message
	var reg struct {
		Terminal string `json:"terminal"`
	}
	if err := json.Unmarshal([]byte(nameLine), &reg); err != nil {
		log.Printf("Invalid registration: %v", err)
		return
	}

	terminalName := reg.Terminal
	if terminalName == "" {
		terminalName = conn.RemoteAddr().String()
	}

	// Register terminal
	h.termMu.Lock()
	h.terminals[terminalName] = conn
	h.termMu.Unlock()

	log.Printf("Terminal connected: %s", terminalName)

	// Cleanup on disconnect
	defer func() {
		h.termMu.Lock()
		delete(h.terminals, terminalName)
		h.termMu.Unlock()
		log.Printf("Terminal disconnected: %s", terminalName)
	}()

	// Read messages until connection closes
	decoder := json.NewDecoder(reader)
	for {
		var msg Message
		if err := decoder.Decode(&msg); err != nil {
			if err != io.EOF {
				log.Printf("Read error from %s: %v", terminalName, err)
			}
			return
		}

		// Fill in terminal name if not set
		if msg.Terminal == "" {
			msg.Terminal = terminalName
		}

		// Default priority
		if msg.Priority == 0 {
			msg.Priority = 3 // STATUS
		}

		log.Printf("Received from %s: %q (priority %d)", msg.Terminal, truncate(msg.Text, 50), msg.Priority)

		// Send to queue (non-blocking if queue full, drop message)
		select {
		case h.queue <- msg:
			// Queued successfully
		default:
			log.Printf("Queue full, dropping message from %s", msg.Terminal)
		}
	}
}

// speaker is the goroutine that processes the queue and calls TTS
func (h *Hub) speaker() {
	log.Println("Speaker started")

	// Range over channel: blocks until message available, exits when channel closed
	for msg := range h.queue {
		log.Printf("Speaking for %s: %q", msg.Terminal, truncate(msg.Text, 50))

		// Call TTS server
		err := h.speak(msg.Text)
		if err != nil {
			log.Printf("TTS error: %v", err)
		}
	}

	log.Println("Speaker stopped")
}

// speak sends text to the TTS server
func (h *Hub) speak(text string) error {
	req, err := http.NewRequest("POST", h.ttsURL, bytes.NewBufferString(text))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "text/plain")

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("TTS request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("TTS returned %d: %s", resp.StatusCode, body)
	}

	return nil
}

// handleShutdown gracefully stops the hub on SIGINT/SIGTERM
func (h *Hub) handleShutdown(listener net.Listener) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan // Block until signal received
	log.Println("Shutting down...")

	// Close listener to stop accepting new connections
	listener.Close()

	// Close queue to stop speaker
	close(h.queue)
}

// truncate shortens a string for logging
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func main() {
	// Configuration
	hubAddr := ":8878"                                   // Hub listens here
	ttsURL := "http://127.0.0.1:8877/speak-and-play"    // TTS server

	// Allow override via environment
	if addr := os.Getenv("HUB_ADDR"); addr != "" {
		hubAddr = addr
	}
	if url := os.Getenv("TTS_URL"); url != "" {
		ttsURL = url
	}

	// Create and run hub
	hub := NewHub(ttsURL)

	log.Printf("Starting VoiceHub...")
	if err := hub.Run(hubAddr); err != nil {
		log.Fatalf("Hub error: %v", err)
	}
}
