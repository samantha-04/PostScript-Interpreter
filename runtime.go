// Package main - runtime.go
// Implements the runtime execution engine for the PostScript interpreter.
// Manages the operand stack, dictionary stack, and execution logic.
package main

import "fmt"

// STATIC_SCOPING determines whether to use static (lexical) or dynamic scoping.
// false = dynamic scoping (search dictionary stack top to bottom)
// true  = static scoping (follow parent pointers in dictionaries)
var STATIC_SCOPING bool = false

// Interpreter represents the PostScript interpreter runtime.
// It maintains the operand stack for values and the dictionary stack for name bindings.
type Interpreter struct {
	operandStack    *OperandStack // stack for values and intermediate results
	dictionaryStack *DictStack    // stack of active dictionaries
}

// NewInterpreter creates a new interpreter instance with empty stacks
// and a global dictionary. Call RegisterOperators after creation to
// add built-in operators.
//
// Example:
//   interp := NewInterpreter()
//   RegisterOperators(interp)
func NewInterpreter() *Interpreter {
	interp := &Interpreter{
		operandStack:    NewOperandStack(),
		dictionaryStack: NewDictStack(),
	}

	// Initialize with a global dictionary
	globalDict := NewPSDict(nil)
	interp.dictionaryStack.Push(globalDict)

	return interp
}

// lookup searches for a name using dynamic scoping.
// Searches the dictionary stack from top to bottom.
// Returns the value and true if found, nil and false otherwise.
func (interp *Interpreter) lookup(name string) (PSObject, bool) {
	// Search from top to bottom of dictionary stack
	for i := interp.dictionaryStack.Size() - 1; i >= 0; i-- {
		dict := interp.dictionaryStack.items[i]
		if val, ok := dict.Dict[name]; ok {
			return val, true
		}
	}
	return nil, false
}

// lookupStatic searches for a name using static (lexical) scoping.
// Starts from the top dictionary and follows parent pointers.
// Returns the value and true if found, nil and false otherwise.
func (interp *Interpreter) lookupStatic(name string) (PSObject, bool) {
	// Start from the top dictionary and follow parent pointers
	if interp.dictionaryStack.Size() == 0 {
		return nil, false
	}

	topDict, _ := interp.dictionaryStack.Peek()
	return topDict.Lookup(name)
}

// Execute executes a single PSObject.
// - Literal names are pushed to the stack
// - Name references are looked up and executed
// - Operators are called
// - Code blocks stored in variables are executed
// - Other values are pushed to the stack
func (interp *Interpreter) Execute(obj PSObject) error {
	switch v := obj.(type) {
	case Name:
		// If it's a literal name (/name), just push it
		if v.IsLiteral {
			interp.operandStack.Push(v)
			return nil
		}

		// Look up the name in the dictionary
		var value PSObject
		var found bool

		if STATIC_SCOPING {
			value, found = interp.lookupStatic(v.Value)
		} else {
			value, found = interp.lookup(v.Value)
		}

		if !found {
			return fmt.Errorf("undefined name: %s", v.Value)
		}

		// Check what type of value it is
		switch val := value.(type) {
		case Operator:
			// It's an operator, call it
			return val.Execute(interp)
		case CodeBlock:
			// It's a code block, execute each token
			for _, token := range val.Tokens {
				parsedObj := ParseToken(token)
				if err := interp.Execute(parsedObj); err != nil {
					return err
				}
			}
			return nil
		default:
			// It's a value, push onto operand stack
			interp.operandStack.Push(value)
			return nil
		}

	default:
		// Not a Name, just push it onto the operand stack
		interp.operandStack.Push(obj)
		return nil
	}
}

// ExecuteProgram tokenizes and executes a PostScript program string.
// This is a convenience method that combines tokenization, parsing, and execution.
//
// Example:
//   err := interp.ExecuteProgram("3 4 add")
func (interp *Interpreter) ExecuteProgram(program string) error {
	tokens := Tokenize(program)
	for _, token := range tokens {
		obj := ParseToken(token)
		if err := interp.Execute(obj); err != nil {
			return err
		}
	}
	return nil
}
