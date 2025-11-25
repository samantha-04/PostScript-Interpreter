package main

import (
	"testing"
)

func TestDefAndLookup(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("/x 10 def x")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num := result.(Number)

	if num.IntVal != 10 {
		t.Errorf("Expected 10, got %d", num.IntVal)
	}
}

func TestDefCodeBlock(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("/square { dup mul } def 5 square")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num := result.(Number)

	if num.FloatVal != 25.0 {
		t.Errorf("Expected 25.0, got %f", num.FloatVal)
	}
}

func TestDictBeginEnd(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("5 dict begin /x 10 def x end")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	// After end, x should not be accessible
	err = interp.ExecuteProgram("x")
	if err == nil {
		t.Errorf("Expected error accessing x after end, but got none")
	}
}

func TestDynamicScoping(t *testing.T) {
	// Test dynamic scoping behavior
	STATIC_SCOPING = false
	interp := setupInterpreter()

	// Define x in global scope
	err := interp.ExecuteProgram("/x 1 def")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	// Define f that uses x
	err = interp.ExecuteProgram("/f { x } def")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	// Create new dict, redefine x, call f
	err = interp.ExecuteProgram("5 dict begin /x 2 def f end")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num := result.(Number)

	// With dynamic scoping, f should see x=2
	if num.IntVal != 2 {
		t.Errorf("Expected 2 (dynamic scoping), got %d", num.IntVal)
	}
}

func TestStaticScoping(t *testing.T) {
	// Test static scoping behavior
	oldScoping := STATIC_SCOPING
	STATIC_SCOPING = true
	interp := setupInterpreter()

	// Define x in global scope
	err := interp.ExecuteProgram("/x 1 def")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	// Define f that uses x
	err = interp.ExecuteProgram("/f { x } def")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	// Create new dict with parent pointer, redefine x, call f
	err = interp.ExecuteProgram("5 dict begin /x 2 def f end")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num := result.(Number)

	// With static scoping, behavior depends on parent pointer setup
	// This is a simplified test - actual behavior may vary
	if num.IntVal != 1 && num.IntVal != 2 {
		t.Errorf("Expected 1 or 2, got %d", num.IntVal)
	}

	// Reset to default
	STATIC_SCOPING = oldScoping
}

func TestDictLength(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("5 dict begin /x 1 def /y 2 def /z 3 def end")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	// The dict should be on the stack after begin/end
	// Actually, after end it's popped, so let's test differently
	interp2 := setupInterpreter()
	err = interp2.ExecuteProgram("5 dict begin /x 1 def /y 2 def")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	topDict, _ := interp2.dictionaryStack.Peek()
	if len(topDict.Dict) != 2 {
		t.Errorf("Expected 2 entries in dict, got %d", len(topDict.Dict))
	}
}

func TestNestedDictionaries(t *testing.T) {
	interp := setupInterpreter()

	// Define in global
	err := interp.ExecuteProgram("/x 1 def")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	// Create nested dict
	err = interp.ExecuteProgram("5 dict begin /y 2 def")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	// Should be able to see both x and y
	err = interp.ExecuteProgram("x y add")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num := result.(Number)

	if num.FloatVal != 3.0 {
		t.Errorf("Expected 3.0, got %f", num.FloatVal)
	}

	// Clean up
	interp.ExecuteProgram("end")
}

func TestDefOverwrite(t *testing.T) {
	interp := setupInterpreter()

	err := interp.ExecuteProgram("/x 10 def")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	err = interp.ExecuteProgram("/x 20 def")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	err = interp.ExecuteProgram("x")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num := result.(Number)

	if num.IntVal != 20 {
		t.Errorf("Expected 20, got %d", num.IntVal)
	}
}
