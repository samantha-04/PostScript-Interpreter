// Package main - tokenizer.go
// Implements the tokenization phase of the PostScript interpreter.
// Breaks input text into tokens while preserving code blocks and handling comments.
package main

import (
	"strings"
	"unicode"
)

// Tokenize takes a PostScript program string and returns a slice of tokens.
// Tokens are separated by whitespace, except inside code blocks {}.
// Comments starting with % are ignored until end of line.
//
// Example:
//
//	Input:  "3 4 add { 5 6 } % comment"
//	Output: ["3", "4", "add", "{ 5 6 }"]
func Tokenize(input string) []string {
	var tokens []string
	var current strings.Builder
	inBlock := false
	blockDepth := 0
	inString := false
	inComment := false

	for i, ch := range input {
		// Handle comments (% to end of line)
		if ch == '%' && !inBlock {
			// Save current token if any
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
			inComment = true
			continue
		}

		if inComment {
			if ch == '\n' || ch == '\r' {
				inComment = false
			}
			continue
		}

		if ch == '(' && !inBlock && !inString {
			// Start of string
			inString = true
			current.WriteRune(ch)
		} else if ch == ')' && inString {
			// End of string
			current.WriteRune(ch)
			inString = false
			tokens = append(tokens, current.String())
			current.Reset()
		} else if inString {
			// Inside string, keep everything
			current.WriteRune(ch)
		} else if ch == '{' {
			if inBlock {
				current.WriteRune(ch)
				blockDepth++
			} else {
				// Start of a code block
				inBlock = true
				blockDepth = 1
				current.WriteRune(ch)
			}
		} else if ch == '}' {
			current.WriteRune(ch)
			blockDepth--
			if blockDepth == 0 {
				// End of code block
				inBlock = false
				tokens = append(tokens, current.String())
				current.Reset()
			}
		} else if inBlock {
			// Inside a code block, keep everything including whitespace
			current.WriteRune(ch)
		} else if unicode.IsSpace(ch) {
			// Outside code block, whitespace is a delimiter
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		} else {
			// Regular character outside code block
			current.WriteRune(ch)
		}

		// Suppress unused variable warning
		_ = i
	}

	// Add any remaining token
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}

	return tokens
}
