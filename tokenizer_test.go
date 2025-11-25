package main

import (
	"reflect"
	"testing"
)

func TestTokenizeSimple(t *testing.T) {
	input := "3 4 add"
	expected := []string{"3", "4", "add"}
	result := Tokenize(input)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}

func TestTokenizeCodeBlock(t *testing.T) {
	input := "{ 1 2 add }"
	expected := []string{"{ 1 2 add }"}
	result := Tokenize(input)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}

func TestTokenizeNestedCodeBlocks(t *testing.T) {
	input := "{ { 1 2 } { 3 4 } }"
	expected := []string{"{ { 1 2 } { 3 4 } }"}
	result := Tokenize(input)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}

func TestTokenizeMultipleCodeBlocks(t *testing.T) {
	input := "{ 1 add } { 2 mul }"
	expected := []string{"{ 1 add }", "{ 2 mul }"}
	result := Tokenize(input)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}

func TestTokenizeMixed(t *testing.T) {
	input := "3 4 { 5 6 add } def"
	expected := []string{"3", "4", "{ 5 6 add }", "def"}
	result := Tokenize(input)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}

func TestTokenizeWhitespace(t *testing.T) {
	input := "  3   4   add  "
	expected := []string{"3", "4", "add"}
	result := Tokenize(input)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}

func TestTokenizeEmpty(t *testing.T) {
	input := ""
	result := Tokenize(input)

	if len(result) != 0 {
		t.Errorf("Expected empty slice, got %v", result)
	}
}

func TestTokenizeEmptyCodeBlock(t *testing.T) {
	input := "{}"
	expected := []string{"{}"}
	result := Tokenize(input)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}
