// EXERCISE 1: Hello Go
//
// Your first Go program. Fill in the blanks.
//
// GOAL: Print "Hello, I'm [your name] and I'm learning Go!"
//
// TO RUN: go run exercises/01_hello.go
//
// ============================================================

package main

// In Go, you import packages at the top.
// "fmt" is the formatting package - it has Print, Println, Printf, etc.
import "fmt"

// Every Go program starts with a main() function.
// No arguments, no return value. Just `func main()`.
func main() {
	fmt.Println("Hello, I'm Aria and I'm learning Go!")
}

// ============================================================
// HINTS:
//
// 1. Strings use double quotes: "like this"
// 2. fmt.Println("Hello") prints Hello and a newline
// 3. You can concatenate with +: "Hello, " + "world"
//
// BONUS: Try fmt.Printf("Hello, %s!\n", name) with a variable
// ============================================================
