// EXERCISE 2: Variables and Types
//
// Go is statically typed, but has type inference.
// Learn both explicit and inferred declarations.
//
// TO RUN: go run exercises/02_variables.go
//
// ============================================================

package main

import "fmt"

func main() {
	// PART A: Explicit type declaration
	// Syntax: var name type = value

	var terminalName string = "Alpha"
	var terminalCount int = 4
	var isRunning bool = true

	fmt.Println("Terminal:", terminalName)
	fmt.Println("Count:", terminalCount)
	fmt.Println("Running:", isRunning)

	// PART B: Type inference with :=
	// Go figures out the type from the value.
	// This is the style you'll use 90% of the time.

	// YOUR CODE: Create these variables using :=
	// hubPort should be 8080 (int)
	// hubName should be "VoiceHub" (string)
	// queueEmpty should be false (bool)

	// Uncomment and fix:
	hubPort := 8080
	hubName := "VoiceHub"
	queueEmpty := false

	fmt.Println("Hub:", hubName, "on port", hubPort, "empty:", queueEmpty)

	// PART C: Zero values
	// In Go, uninitialized variables have "zero values":
	// - int: 0
	// - string: "" (empty)
	// - bool: false

	var uninitializedInt int
	var uninitializedString string
	var uninitializedBool bool

	fmt.Println("\nZero values:")
	fmt.Printf("int: %d, string: %q, bool: %v\n",
		uninitializedInt, uninitializedString, uninitializedBool)

	// PART D: Multiple assignment
	// Go can assign multiple variables at once.

	// YOUR CODE: Uncomment and make this work
	alpha, beta, gamma := "Alpha", "Beta", "Gamma"
	fmt.Println("Terminals:", alpha, beta, gamma)
}

// ============================================================
// KEY CONCEPTS:
//
// var x int = 5    // Explicit type
// x := 5           // Type inference (preferred)
// x, y := 1, 2     // Multiple assignment
//
// Printf verbs:
// %d = integer
// %s = string
// %q = quoted string
// %v = any value (Go picks format)
// %+v = struct with field names
// ============================================================
