package main

import (
	"testing"
)

func setupInterpreter() *Interpreter {
	interp := NewInterpreter()
	RegisterOperators(interp)
	return interp
}

func TestAdd(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("3 4 add")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num, ok := result.(Number)
	if !ok {
		t.Errorf("Expected Number, got %T", result)
	}

	if num.FloatVal != 7.0 {
		t.Errorf("Expected 7.0, got %f", num.FloatVal)
	}
}

func TestSub(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("10 3 sub")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num := result.(Number)

	if num.FloatVal != 7.0 {
		t.Errorf("Expected 7.0, got %f", num.FloatVal)
	}
}

func TestMul(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("3 4 mul")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num := result.(Number)

	if num.FloatVal != 12.0 {
		t.Errorf("Expected 12.0, got %f", num.FloatVal)
	}
}

func TestDiv(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("12 3 div")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num := result.(Number)

	if num.FloatVal != 4.0 {
		t.Errorf("Expected 4.0, got %f", num.FloatVal)
	}
}

func TestMod(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("10 3 mod")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num := result.(Number)

	if num.IntVal != 1 {
		t.Errorf("Expected 1, got %d", num.IntVal)
	}
}

func TestDup(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("5 dup")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	if interp.operandStack.Size() != 2 {
		t.Errorf("Expected stack size 2, got %d", interp.operandStack.Size())
	}

	top, _ := interp.operandStack.Pop()
	second, _ := interp.operandStack.Pop()

	num1 := top.(Number)
	num2 := second.(Number)

	if num1.IntVal != 5 || num2.IntVal != 5 {
		t.Errorf("Expected both to be 5")
	}
}

func TestExch(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("3 4 exch")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	top, _ := interp.operandStack.Pop()
	second, _ := interp.operandStack.Pop()

	num1 := top.(Number)
	num2 := second.(Number)

	if num1.IntVal != 3 || num2.IntVal != 4 {
		t.Errorf("Expected 3 on top and 4 below, got %d and %d", num1.IntVal, num2.IntVal)
	}
}

func TestPop(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("3 4 5 pop")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	if interp.operandStack.Size() != 2 {
		t.Errorf("Expected stack size 2, got %d", interp.operandStack.Size())
	}

	top, _ := interp.operandStack.Pop()
	num := top.(Number)

	if num.IntVal != 4 {
		t.Errorf("Expected 4, got %d", num.IntVal)
	}
}

func TestCount(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("1 2 3 count")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	top, _ := interp.operandStack.Pop()
	num := top.(Number)

	if num.IntVal != 3 {
		t.Errorf("Expected count 3, got %d", num.IntVal)
	}
}

func TestClear(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("1 2 3 4 5 clear")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	if interp.operandStack.Size() != 0 {
		t.Errorf("Expected empty stack, got size %d", interp.operandStack.Size())
	}
}

func TestEq(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("5 5 eq")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	b := result.(Boolean)

	if !b.Value {
		t.Errorf("Expected true, got false")
	}
}

func TestGt(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("10 5 gt")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	b := result.(Boolean)

	if !b.Value {
		t.Errorf("Expected true, got false")
	}
}

func TestLt(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("3 5 lt")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	b := result.(Boolean)

	if !b.Value {
		t.Errorf("Expected true, got false")
	}
}

func TestAnd(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("true false and")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	b := result.(Boolean)

	if b.Value {
		t.Errorf("Expected false, got true")
	}
}

func TestOr(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("true false or")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	b := result.(Boolean)

	if !b.Value {
		t.Errorf("Expected true, got false")
	}
}

func TestNot(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("true not")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	b := result.(Boolean)

	if b.Value {
		t.Errorf("Expected false, got true")
	}
}

func TestIf(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("true { 42 } if")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num := result.(Number)

	if num.IntVal != 42 {
		t.Errorf("Expected 42, got %d", num.IntVal)
	}
}

func TestIfFalse(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("false { 42 } if")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	if interp.operandStack.Size() != 0 {
		t.Errorf("Expected empty stack, got size %d", interp.operandStack.Size())
	}
}

func TestIfElse(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("true { 10 } { 20 } ifelse")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	result, _ := interp.operandStack.Pop()
	num := result.(Number)

	if num.IntVal != 10 {
		t.Errorf("Expected 10, got %d", num.IntVal)
	}
}

func TestRepeat(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("3 { 5 } repeat")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	if interp.operandStack.Size() != 3 {
		t.Errorf("Expected stack size 3, got %d", interp.operandStack.Size())
	}
}

func TestFor(t *testing.T) {
	interp := setupInterpreter()
	err := interp.ExecuteProgram("1 1 3 { } for")
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	// Should push 1, 2, 3 and execute empty block each time
	if interp.operandStack.Size() != 3 {
		t.Errorf("Expected stack size 3, got %d", interp.operandStack.Size())
	}
}
