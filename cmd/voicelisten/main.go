// voicelisten: Toggle for always-on STT
//
// Usage:
//   voicelisten on           # Start listening (background)
//   voicelisten off          # Stop listening
//   voicelisten status       # Check if listening
//   voicelisten              # Toggle
//
// When listening, transcriptions print to stdout and optionally send to hub.

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func main() {
	// Determine action
	action := "toggle"
	if len(os.Args) > 1 {
		action = os.Args[1]
	}

	pidFile := getPidFile()

	switch action {
	case "on", "start":
		startListener(pidFile)
	case "off", "stop":
		stopListener(pidFile)
	case "status":
		showStatus(pidFile)
	case "toggle":
		if isRunning(pidFile) {
			stopListener(pidFile)
		} else {
			startListener(pidFile)
		}
	default:
		fmt.Fprintf(os.Stderr, "Usage: voicelisten [on|off|status|toggle]\n")
		os.Exit(1)
	}
}

func getPidFile() string {
	// Store PID in ~/.voicehub/listener.pid
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".voicehub")
	os.MkdirAll(dir, 0755)
	return filepath.Join(dir, "listener.pid")
}

func getProjectRoot() string {
	// Walk up to find go.mod
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func startListener(pidFile string) {
	if isRunning(pidFile) {
		fmt.Println("🎤 Already listening")
		return
	}

	projectRoot := getProjectRoot()
	if projectRoot == "" {
		fmt.Fprintln(os.Stderr, "Error: cannot find project root")
		os.Exit(1)
	}

	// Start the Python listener in background
	pythonPath := filepath.Join(projectRoot, ".venv", "bin", "python")
	scriptPath := filepath.Join(projectRoot, "scripts", "stt_listener.py")

	// Check if files exist
	if _, err := os.Stat(pythonPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error: venv not found at %s\n", pythonPath)
		fmt.Fprintln(os.Stderr, "Run: python3.11 -m venv .venv && source .venv/bin/activate && pip install sounddevice webrtcvad openai-whisper")
		os.Exit(1)
	}

	// Build command with hub option
	args := []string{scriptPath, "--hub", "127.0.0.1:8878"}

	cmd := exec.Command(pythonPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Start in background
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting listener: %v\n", err)
		os.Exit(1)
	}

	// Save PID
	os.WriteFile(pidFile, []byte(strconv.Itoa(cmd.Process.Pid)), 0644)

	fmt.Printf("🎤 Listening started (PID %d)\n", cmd.Process.Pid)
	fmt.Println("   Speak and your words will be transcribed")
	fmt.Println("   Run 'voicelisten off' to stop")
}

func stopListener(pidFile string) {
	pid := readPid(pidFile)
	if pid == 0 {
		fmt.Println("🔇 Not listening")
		return
	}

	// Try to kill the process
	process, err := os.FindProcess(pid)
	if err != nil {
		os.Remove(pidFile)
		fmt.Println("🔇 Not listening")
		return
	}

	// Send SIGTERM
	err = process.Signal(syscall.SIGTERM)
	if err != nil {
		os.Remove(pidFile)
		fmt.Println("🔇 Stopped (process already gone)")
		return
	}

	os.Remove(pidFile)
	fmt.Println("🔇 Stopped listening")
}

func showStatus(pidFile string) {
	if isRunning(pidFile) {
		pid := readPid(pidFile)
		fmt.Printf("🎤 Listening (PID %d)\n", pid)
	} else {
		fmt.Println("🔇 Not listening")
	}
}

func isRunning(pidFile string) bool {
	pid := readPid(pidFile)
	if pid == 0 {
		return false
	}

	// Check if process exists
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	// On Unix, FindProcess always succeeds. Check with Signal(0).
	err = process.Signal(syscall.Signal(0))
	return err == nil
}

func readPid(pidFile string) int {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return 0
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0
	}

	return pid
}
