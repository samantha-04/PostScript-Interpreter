// Package main - types.go
// Defines the core data types for the PostScript interpreter.
// This includes PostScript objects (numbers, booleans, names, code blocks),
// dictionaries with scoping support, and stack data structures.
package main

import "fmt"

// PSObject is the interface that all PostScript objects implement.
// All PostScript values (numbers, booleans, names, code blocks, etc.)
// are represented as PSObjects.
type PSObject interface{}

// Number represents a PostScript number, which can be either an integer or float.
// Example: 42 (integer), 3.14 (float)
type Number struct {
	IsInt    bool    // true if this is an integer, false for float
	IntVal   int     // integer value (only valid if IsInt is true)
	FloatVal float64 // float value (only valid if IsInt is false)
}

// Boolean represents a PostScript boolean value.
// Example: true, false
type Boolean struct {
	Value bool
}

// Name represents a PostScript name (identifier).
// A name can be a literal (/x) which pushes the name itself,
// or a reference (x) which looks up and executes the value.
// Example: /x (literal), x (reference)
type Name struct {
	Value     string // the name string without the leading /
	IsLiteral bool   // true if this is a name literal (/name), false if it's a reference
}

// String represents a PostScript string.
// Example: (Hello World)
type String struct {
	Value string
}

// CodeBlock represents a PostScript code block (executable array).
// Code blocks are delimited by curly braces and contain executable code.
// Example: { 1 2 add }
type CodeBlock struct {
	Tokens []string // tokens inside the code block
}

// PSDict represents a PostScript dictionary with support for static scoping.
// Dictionaries store key-value pairs and can have a parent dictionary
// for lexical scoping.
type PSDict struct {
	Dict   map[string]PSObject // key-value storage
	Parent *PSDict             // parent dictionary for static scoping (nil for dynamic scoping)
}

// NewPSDict creates a new PostScript dictionary with the given parent.
// The parent is used for static (lexical) scoping; pass nil for dynamic scoping.
//
// Example:
//   globalDict := NewPSDict(nil)
//   localDict := NewPSDict(globalDict)
func NewPSDict(parent *PSDict) *PSDict {
	return &PSDict{
		Dict:   make(map[string]PSObject),
		Parent: parent,
	}
}

// Lookup searches for a key in this dictionary and follows parent pointers.
// This implements static (lexical) scoping.
//
// Returns the value and true if found, nil and false otherwise.
func (d *PSDict) Lookup(key string) (PSObject, bool) {
	if val, ok := d.Dict[key]; ok {
		return val, true
	}
	if d.Parent != nil {
		return d.Parent.Lookup(key)
	}
	return nil, false
}

// Define adds or updates a key-value pair in this dictionary.
// This does not search parent dictionaries; it always defines in the current dict.
//
// Example: dict.Define("x", Number{IsInt: true, IntVal: 42})
func (d *PSDict) Define(key string, value PSObject) {
	d.Dict[key] = value
}

// OperandStack represents the PostScript operand stack.
// This is the main stack where values and intermediate results are stored.
type OperandStack struct {
	items []PSObject
}

// NewOperandStack creates a new empty operand stack.
func NewOperandStack() *OperandStack {
	return &OperandStack{
		items: make([]PSObject, 0),
	}
}

// Push adds an item to the top of the stack.
// Example: stack.Push(Number{IsInt: true, IntVal: 42})
func (s *OperandStack) Push(item PSObject) {
	s.items = append(s.items, item)
}

// Pop removes and returns the top item from the stack.
// Returns an error if the stack is empty (stack underflow).
func (s *OperandStack) Pop() (PSObject, error) {
	if len(s.items) == 0 {
		return nil, fmt.Errorf("stack underflow")
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, nil
}

// Peek returns the top item without removing it from the stack.
// Returns an error if the stack is empty.
func (s *OperandStack) Peek() (PSObject, error) {
	if len(s.items) == 0 {
		return nil, fmt.Errorf("stack is empty")
	}
	return s.items[len(s.items)-1], nil
}

// Size returns the number of items currently on the stack.
func (s *OperandStack) Size() int {
	return len(s.items)
}

// DictStack represents the dictionary stack.
// This stack holds the currently active dictionaries for name lookup.
type DictStack struct {
	items []*PSDict
}

// NewDictStack creates a new dictionary stack
func NewDictStack() *DictStack {
	return &DictStack{
		items: make([]*PSDict, 0),
	}
}

// Push adds a dictionary to the stack
func (s *DictStack) Push(dict *PSDict) {
	s.items = append(s.items, dict)
}

// Pop removes and returns the top dictionary from the stack
func (s *DictStack) Pop() (*PSDict, error) {
	if len(s.items) == 0 {
		return nil, fmt.Errorf("dictionary stack underflow")
	}
	dict := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return dict, nil
}

// Peek returns the top dictionary without removing it
func (s *DictStack) Peek() (*PSDict, error) {
	if len(s.items) == 0 {
		return nil, fmt.Errorf("dictionary stack is empty")
	}
	return s.items[len(s.items)-1], nil
}

// Size returns the number of dictionaries on the stack
func (s *DictStack) Size() int {
	return len(s.items)
}
