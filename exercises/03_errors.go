// EXERCISE 3: Error Handling
//
// Go doesn't have exceptions. Functions return errors explicitly.
// This is THE most important Go pattern. You'll write this 100x/day:
//
//     result, err := doSomething()
//     if err != nil {
//         // handle error
//     }
//
// TO RUN: go run exercises/03_errors.go
//
// ============================================================

package main

import (
	"errors"
	"fmt"
)

// This function might fail. It returns (result, error).
// If error is nil, the result is valid.
// If error is not nil, something went wrong.
func connectToTerminal(name string) (string, error) {
	// Simulate: only "Alpha" and "Beta" exist
	if name == "Alpha" || name == "Beta" {
		return "Connected to " + name, nil // nil = no error
	}
	return "", errors.New("terminal not found: " + name)
}

func main() {
	// PART A: Handling errors properly

	// Try connecting to Alpha (should succeed)
	result, err := connectToTerminal("Alpha")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Success:", result)
	}

	// Try connecting to Gamma (should fail)
	result, err = connectToTerminal("Gamma")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Success:", result)
	}

	// PART B: YOUR TURN
	// Write a function called `speakText` that:
	// - Takes a string `text`
	// - Returns (int, error)
	// - If text is empty, return (0, error) with message "cannot speak empty text"
	// - If text is not empty, return (len(text), nil)
	//
	// Then call it twice: once with "" and once with "Hello"

	// YOUR CODE HERE:
	// func speakText(text string) (int, error) {
	//     ???
	// }

	// Call your function:
	// length, err := speakText("")
	// if err != nil {
	//     fmt.Println("Speak error:", err)
	// } else {
	//     fmt.Println("Spoke", length, "characters")
	// }

	// length, err = speakText("Hello from Voice Hub!")
	// ...
}

// ============================================================
// THE PATTERN (memorize this):
//
// result, err := someFunction()
// if err != nil {
//     return err  // or handle it
// }
// // use result safely here
//
// WHY NO EXCEPTIONS?
// - Explicit error handling = no hidden control flow
// - You always know what can fail
// - Errors are values, not special syntax
// ============================================================
