// EXERCISE 4: Structs and Methods
//
// Structs are Go's way of grouping related data.
// Methods are functions attached to a struct.
// This is how we'll model Terminal, Message, etc.
//
// TO RUN: go run exercises/04_structs.go
//
// ============================================================

package main

import "fmt"

// A struct definition. This is our Terminal model.
type Terminal struct {
	Name    string
	Voice   string
	Status  string
	Focused bool
}

// A method on Terminal. Note the (t Terminal) before the function name.
// This is called a "receiver". It's like `self` in Python or `this` in JS.
func (t Terminal) Describe() string {
	focusStr := ""
	if t.Focused {
		focusStr = " [FOCUSED]"
	}
	return fmt.Sprintf("%s (%s) - %s%s", t.Name, t.Voice, t.Status, focusStr)
}

// Methods can modify the struct, but you need a POINTER receiver.
// (t *Terminal) instead of (t Terminal)
func (t *Terminal) SetStatus(status string) {
	t.Status = status
}

func main() {
	// PART A: Creating structs

	// Method 1: Named fields (preferred - explicit)
	alpha := Terminal{
		Name:    "Alpha",
		Voice:   "alloy",
		Status:  "idle",
		Focused: true,
	}

	// Method 2: Positional (fragile - avoid)
	// beta := Terminal{"Beta", "echo", "working", false}

	fmt.Println(alpha.Describe())

	// PART B: Modifying with pointer methods
	alpha.SetStatus("processing")
	fmt.Println(alpha.Describe())

	// PART C: YOUR TURN
	// 1. Create a struct called `Message` with fields:
	//    - Terminal string (which terminal sent it)
	//    - Text     string (the message content)
	//    - Priority int    (1=interrupt, 2=response, 3=status, 4=ambient)
	//
	// 2. Add a method `IsUrgent()` that returns true if Priority <= 2
	//
	// 3. Create two messages and test IsUrgent()

	// YOUR CODE HERE:

	// type Message struct {
	//     ???
	// }

	// func (m Message) IsUrgent() bool {
	//     ???
	// }

	// msg1 := Message{Terminal: "Alpha", Text: "Tests passed!", Priority: 3}
	// msg2 := Message{Terminal: "Beta", Text: "Error!", Priority: 1}
	// fmt.Println(msg1.Text, "urgent?", msg1.IsUrgent())
	// fmt.Println(msg2.Text, "urgent?", msg2.IsUrgent())
}

// ============================================================
// KEY CONCEPTS:
//
// type Name struct { ... }     // Define a struct
// obj := Name{Field: value}    // Create instance
// obj.Field                    // Access field
//
// func (x Name) Method()       // Value receiver (read-only)
// func (x *Name) Method()      // Pointer receiver (can modify)
//
// When to use pointer receiver:
// - When the method modifies the struct
// - When the struct is large (avoid copying)
// ============================================================
