// Package main implements a PostScript interpreter in Go.
// This interpreter supports basic PostScript operations including arithmetic,
// stack manipulation, dictionary operations, boolean logic, and flow control.
//
// Usage:
//
//	Interactive mode (REPL): go run .
//	File execution mode:    go run . filename.ps
//
// Example PostScript program:
//
//	/x 10 def
//	/y 20 def
//	x y add  % Result: 30
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Create interpreter and register operators
	interp := NewInterpreter()
	RegisterOperators(interp)

	// Check for command line arguments
	if len(os.Args) > 1 {
		// File mode: execute PostScript file
		filename := os.Args[1]
		content, err := os.ReadFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
			os.Exit(1)
		}

		err = interp.ExecuteProgram(string(content))
		if err != nil {
			if err.Error() == "QUIT" {
				return // Normal quit
			}
			fmt.Fprintf(os.Stderr, "Execution error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// REPL mode
	fmt.Println("PostScript Interpreter")
	fmt.Println("======================")
	fmt.Println("Type 'quit' to exit")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("PS> ")

		// Read input
		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())

		// Check for quit command
		if line == "quit" || line == "exit" {
			fmt.Println("Goodbye!")
			break
		}

		// Skip empty lines
		if line == "" {
			continue
		}

		// Execute the line
		err := interp.ExecuteProgram(line)
		if err != nil {
			if err.Error() == "QUIT" {
				fmt.Println("Goodbye!")
				break
			}
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
	}
}
