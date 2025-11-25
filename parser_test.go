package main

import (
	"testing"
)

func TestParseInteger(t *testing.T) {
	result := ParseToken("42")
	num, ok := result.(Number)
	if !ok {
		t.Errorf("Expected Number, got %T", result)
	}
	if !num.IsInt || num.IntVal != 42 {
		t.Errorf("Expected int 42, got %v", num)
	}
}

func TestParseNegativeInteger(t *testing.T) {
	result := ParseToken("-42")
	num, ok := result.(Number)
	if !ok {
		t.Errorf("Expected Number, got %T", result)
	}
	if !num.IsInt || num.IntVal != -42 {
		t.Errorf("Expected int -42, got %v", num)
	}
}

func TestParseFloat(t *testing.T) {
	result := ParseToken("3.14")
	num, ok := result.(Number)
	if !ok {
		t.Errorf("Expected Number, got %T", result)
	}
	if num.IsInt || num.FloatVal != 3.14 {
		t.Errorf("Expected float 3.14, got %v", num)
	}
}

func TestParseBooleanTrue(t *testing.T) {
	result := ParseToken("true")
	b, ok := result.(Boolean)
	if !ok {
		t.Errorf("Expected Boolean, got %T", result)
	}
	if !b.Value {
		t.Errorf("Expected true, got false")
	}
}

func TestParseBooleanFalse(t *testing.T) {
	result := ParseToken("false")
	b, ok := result.(Boolean)
	if !ok {
		t.Errorf("Expected Boolean, got %T", result)
	}
	if b.Value {
		t.Errorf("Expected false, got true")
	}
}

func TestParseNameLiteral(t *testing.T) {
	result := ParseToken("/x")
	name, ok := result.(Name)
	if !ok {
		t.Errorf("Expected Name, got %T", result)
	}
	if name.Value != "x" {
		t.Errorf("Expected 'x', got '%s'", name.Value)
	}
}

func TestParseNameReference(t *testing.T) {
	result := ParseToken("add")
	name, ok := result.(Name)
	if !ok {
		t.Errorf("Expected Name, got %T", result)
	}
	if name.Value != "add" {
		t.Errorf("Expected 'add', got '%s'", name.Value)
	}
}

func TestParseCodeBlock(t *testing.T) {
	result := ParseToken("{ 1 2 add }")
	block, ok := result.(CodeBlock)
	if !ok {
		t.Errorf("Expected CodeBlock, got %T", result)
	}
	if len(block.Tokens) != 3 {
		t.Errorf("Expected 3 tokens, got %d", len(block.Tokens))
	}
	if block.Tokens[0] != "1" || block.Tokens[1] != "2" || block.Tokens[2] != "add" {
		t.Errorf("Expected ['1', '2', 'add'], got %v", block.Tokens)
	}
}

func TestParseEmptyCodeBlock(t *testing.T) {
	result := ParseToken("{}")
	block, ok := result.(CodeBlock)
	if !ok {
		t.Errorf("Expected CodeBlock, got %T", result)
	}
	if len(block.Tokens) != 0 {
		t.Errorf("Expected 0 tokens, got %d", len(block.Tokens))
	}
}

func TestParseCodeBlockWithNestedBlock(t *testing.T) {
	result := ParseToken("{ { 1 2 } dup }")
	block, ok := result.(CodeBlock)
	if !ok {
		t.Errorf("Expected CodeBlock, got %T", result)
	}
	if len(block.Tokens) != 2 {
		t.Errorf("Expected 2 tokens, got %d", len(block.Tokens))
	}
	if block.Tokens[0] != "{ 1 2 }" || block.Tokens[1] != "dup" {
		t.Errorf("Expected ['{ 1 2 }', 'dup'], got %v", block.Tokens)
	}
}
