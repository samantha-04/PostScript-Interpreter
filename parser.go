// Package main - parser.go
// Implements the parsing phase of the PostScript interpreter.
// Converts string tokens into typed PSObject instances.
package main

import (
	"strconv"
	"strings"
)

// ParseToken converts a string token into a PSObject.
// Recognizes numbers, booleans, name literals, code blocks, and name references.
//
// Examples:
//
//	"42"      -> Number{IsInt: true, IntVal: 42}
//	"3.14"    -> Number{IsInt: false, FloatVal: 3.14}
//	"true"    -> Boolean{Value: true}
//	"/x"      -> Name{Value: "x", IsLiteral: true}
//	"add"     -> Name{Value: "add", IsLiteral: false}
//	"{ 1 2 }" -> CodeBlock{Tokens: ["1", "2"]}
func ParseToken(token string) PSObject {
	// Check for boolean
	if token == "true" {
		return Boolean{Value: true}
	}
	if token == "false" {
		return Boolean{Value: false}
	}

	// Check for name literal (starts with /)
	if strings.HasPrefix(token, "/") {
		return Name{Value: token[1:], IsLiteral: true} // Remove the leading /
	}

	// Check for string literal (starts with ( and ends with ))
	if strings.HasPrefix(token, "(") && strings.HasSuffix(token, ")") {
		content := token[1 : len(token)-1]
		return String{Value: content}
	}

	// Check for code block (starts with { and ends with })
	if strings.HasPrefix(token, "{") && strings.HasSuffix(token, "}") {
		// Extract content between { and }
		content := token[1 : len(token)-1]
		content = strings.TrimSpace(content)

		// Tokenize the content
		var blockTokens []string
		if content != "" {
			blockTokens = Tokenize(content)
		} else {
			blockTokens = []string{}
		}

		return CodeBlock{Tokens: blockTokens}
	}

	// Try to parse as number (int first, then float)
	if intVal, err := strconv.Atoi(token); err == nil {
		return Number{IsInt: true, IntVal: intVal}
	}
	if floatVal, err := strconv.ParseFloat(token, 64); err == nil {
		return Number{IsInt: false, FloatVal: floatVal}
	}

	// Default: treat as a name reference (operator or variable)
	return Name{Value: token, IsLiteral: false}
}
