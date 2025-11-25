// Package main - operators.go
// Implements all built-in PostScript operators.
// Includes arithmetic, stack manipulation, dictionary operations,
// boolean logic, and flow control.
package main

import "fmt"

// Operator represents a built-in PostScript operator.
// Each operator has a name and an execution function.
type Operator struct {
	Name    string                   // operator name (e.g., "add", "def")
	Execute func(*Interpreter) error // function that implements the operator
}

// RegisterOperators adds all built-in operators to the interpreter's global dictionary.
// This must be called after creating a new interpreter to make operators available.
//
// Operators include:
//   Arithmetic: add, sub, mul, div, mod
//   Stack: dup, exch, pop, copy, clear, count
//   Dictionary: dict, begin, end, def, length
//   Boolean: eq, ne, gt, lt, and, or, not
//   Flow control: if, ifelse, for, repeat
func RegisterOperators(interp *Interpreter) {
	globalDict, _ := interp.dictionaryStack.Peek()

	// Arithmetic operators
	globalDict.Define("add", Operator{Name: "add", Execute: opAdd})
	globalDict.Define("sub", Operator{Name: "sub", Execute: opSub})
	globalDict.Define("mul", Operator{Name: "mul", Execute: opMul})
	globalDict.Define("div", Operator{Name: "div", Execute: opDiv})
	globalDict.Define("mod", Operator{Name: "mod", Execute: opMod})

	// Stack operators
	globalDict.Define("dup", Operator{Name: "dup", Execute: opDup})
	globalDict.Define("exch", Operator{Name: "exch", Execute: opExch})
	globalDict.Define("pop", Operator{Name: "pop", Execute: opPop})
	globalDict.Define("copy", Operator{Name: "copy", Execute: opCopy})
	globalDict.Define("clear", Operator{Name: "clear", Execute: opClear})
	globalDict.Define("count", Operator{Name: "count", Execute: opCount})

	// Dictionary operators
	globalDict.Define("dict", Operator{Name: "dict", Execute: opDict})
	globalDict.Define("begin", Operator{Name: "begin", Execute: opBegin})
	globalDict.Define("end", Operator{Name: "end", Execute: opEnd})
	globalDict.Define("def", Operator{Name: "def", Execute: opDef})
	globalDict.Define("length", Operator{Name: "length", Execute: opLength})

	// Boolean/comparison operators
	globalDict.Define("eq", Operator{Name: "eq", Execute: opEq})
	globalDict.Define("ne", Operator{Name: "ne", Execute: opNe})
	globalDict.Define("gt", Operator{Name: "gt", Execute: opGt})
	globalDict.Define("lt", Operator{Name: "lt", Execute: opLt})
	globalDict.Define("and", Operator{Name: "and", Execute: opAnd})
	globalDict.Define("or", Operator{Name: "or", Execute: opOr})
	globalDict.Define("not", Operator{Name: "not", Execute: opNot})

	// String operators (placeholders)
	globalDict.Define("get", Operator{Name: "get", Execute: opGet})
	globalDict.Define("getinterval", Operator{Name: "getinterval", Execute: opGetInterval})
	globalDict.Define("putinterval", Operator{Name: "putinterval", Execute: opPutInterval})

	// Flow control operators
	globalDict.Define("if", Operator{Name: "if", Execute: opIf})
	globalDict.Define("ifelse", Operator{Name: "ifelse", Execute: opIfElse})
	globalDict.Define("for", Operator{Name: "for", Execute: opFor})
	globalDict.Define("repeat", Operator{Name: "repeat", Execute: opRepeat})
	globalDict.Define("quit", Operator{Name: "quit", Execute: opQuit})

	// I/O operators
	globalDict.Define("print", Operator{Name: "print", Execute: opPrint})
	globalDict.Define("=", Operator{Name: "=", Execute: opEqualsPrint})
	globalDict.Define("==", Operator{Name: "==", Execute: opEqualsEqualsPrint})
	globalDict.Define("stack", Operator{Name: "stack", Execute: opStack})
}

// getNumberValue is a helper function to extract a numeric value from a PSObject.
// Converts both integers and floats to float64 for uniform arithmetic operations.
func getNumberValue(obj PSObject) (float64, error) {
	if num, ok := obj.(Number); ok {
		if num.IsInt {
			return float64(num.IntVal), nil
		}
		return num.FloatVal, nil
	}
	return 0, fmt.Errorf("not a number")
}

// Arithmetic operators

func opAdd(interp *Interpreter) error {
	op2, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	op1, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	val1, err := getNumberValue(op1)
	if err != nil {
		return err
	}
	val2, err := getNumberValue(op2)
	if err != nil {
		return err
	}

	result := val1 + val2
	interp.operandStack.Push(Number{IsInt: false, FloatVal: result})
	return nil
}

func opSub(interp *Interpreter) error {
	op2, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	op1, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	val1, err := getNumberValue(op1)
	if err != nil {
		return err
	}
	val2, err := getNumberValue(op2)
	if err != nil {
		return err
	}

	result := val1 - val2
	interp.operandStack.Push(Number{IsInt: false, FloatVal: result})
	return nil
}

func opMul(interp *Interpreter) error {
	op2, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	op1, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	val1, err := getNumberValue(op1)
	if err != nil {
		return err
	}
	val2, err := getNumberValue(op2)
	if err != nil {
		return err
	}

	result := val1 * val2
	interp.operandStack.Push(Number{IsInt: false, FloatVal: result})
	return nil
}

func opDiv(interp *Interpreter) error {
	op2, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	op1, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	val1, err := getNumberValue(op1)
	if err != nil {
		return err
	}
	val2, err := getNumberValue(op2)
	if err != nil {
		return err
	}

	if val2 == 0 {
		return fmt.Errorf("division by zero")
	}

	result := val1 / val2
	interp.operandStack.Push(Number{IsInt: false, FloatVal: result})
	return nil
}

func opMod(interp *Interpreter) error {
	op2, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	op1, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	num1, ok1 := op1.(Number)
	num2, ok2 := op2.(Number)
	if !ok1 || !ok2 || !num1.IsInt || !num2.IsInt {
		return fmt.Errorf("mod requires integer operands")
	}

	if num2.IntVal == 0 {
		return fmt.Errorf("modulo by zero")
	}

	result := num1.IntVal % num2.IntVal
	interp.operandStack.Push(Number{IsInt: true, IntVal: result})
	return nil
}

// Stack operators

func opDup(interp *Interpreter) error {
	obj, err := interp.operandStack.Peek()
	if err != nil {
		return err
	}
	interp.operandStack.Push(obj)
	return nil
}

func opExch(interp *Interpreter) error {
	top, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	second, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	interp.operandStack.Push(top)
	interp.operandStack.Push(second)
	return nil
}

func opPop(interp *Interpreter) error {
	_, err := interp.operandStack.Pop()
	return err
}

func opCopy(interp *Interpreter) error {
	nObj, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	num, ok := nObj.(Number)
	if !ok || !num.IsInt {
		return fmt.Errorf("copy requires an integer argument")
	}

	n := num.IntVal
	if n < 0 {
		return fmt.Errorf("copy requires non-negative integer")
	}

	if interp.operandStack.Size() < n {
		return fmt.Errorf("stack underflow")
	}

	// Get the top n items
	items := make([]PSObject, n)
	for i := n - 1; i >= 0; i-- {
		items[i], _ = interp.operandStack.Pop()
	}

	// Push them back twice
	for i := 0; i < n; i++ {
		interp.operandStack.Push(items[i])
	}
	for i := 0; i < n; i++ {
		interp.operandStack.Push(items[i])
	}

	return nil
}

func opClear(interp *Interpreter) error {
	interp.operandStack = NewOperandStack()
	return nil
}

func opCount(interp *Interpreter) error {
	count := interp.operandStack.Size()
	interp.operandStack.Push(Number{IsInt: true, IntVal: count})
	return nil
}

// Dictionary operators

func opDict(interp *Interpreter) error {
	// Pop size (ignored in this simple implementation)
	_, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	// Create a new dictionary
	var newDict *PSDict
	if STATIC_SCOPING {
		// Set parent to current top dictionary for static scoping
		parent, _ := interp.dictionaryStack.Peek()
		newDict = NewPSDict(parent)
	} else {
		// No parent for dynamic scoping
		newDict = NewPSDict(nil)
	}

	interp.operandStack.Push(newDict)
	return nil
}

func opBegin(interp *Interpreter) error {
	obj, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	dict, ok := obj.(*PSDict)
	if !ok {
		return fmt.Errorf("begin requires a dictionary")
	}

	interp.dictionaryStack.Push(dict)
	return nil
}

func opEnd(interp *Interpreter) error {
	if interp.dictionaryStack.Size() <= 1 {
		return fmt.Errorf("cannot end global dictionary")
	}
	_, err := interp.dictionaryStack.Pop()
	return err
}

func opDef(interp *Interpreter) error {
	value, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	key, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	name, ok := key.(Name)
	if !ok {
		return fmt.Errorf("def requires a name as key")
	}

	// Define in the top dictionary
	topDict, err := interp.dictionaryStack.Peek()
	if err != nil {
		return err
	}

	topDict.Define(name.Value, value)
	return nil
}

func opLength(interp *Interpreter) error {
	obj, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	switch v := obj.(type) {
	case *PSDict:
		interp.operandStack.Push(Number{IsInt: true, IntVal: len(v.Dict)})
	case CodeBlock:
		interp.operandStack.Push(Number{IsInt: true, IntVal: len(v.Tokens)})
	case String:
		interp.operandStack.Push(Number{IsInt: true, IntVal: len(v.Value)})
	default:
		return fmt.Errorf("length not supported for this type")
	}

	return nil
}

// Boolean/comparison operators

func opEq(interp *Interpreter) error {
	op2, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	op1, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	// Simple equality check
	result := false
	if num1, ok1 := op1.(Number); ok1 {
		if num2, ok2 := op2.(Number); ok2 {
			val1, _ := getNumberValue(num1)
			val2, _ := getNumberValue(num2)
			result = val1 == val2
		}
	} else if bool1, ok1 := op1.(Boolean); ok1 {
		if bool2, ok2 := op2.(Boolean); ok2 {
			result = bool1.Value == bool2.Value
		}
	}

	interp.operandStack.Push(Boolean{Value: result})
	return nil
}

func opNe(interp *Interpreter) error {
	err := opEq(interp)
	if err != nil {
		return err
	}
	obj, _ := interp.operandStack.Pop()
	b := obj.(Boolean)
	interp.operandStack.Push(Boolean{Value: !b.Value})
	return nil
}

func opGt(interp *Interpreter) error {
	op2, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	op1, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	val1, err := getNumberValue(op1)
	if err != nil {
		return err
	}
	val2, err := getNumberValue(op2)
	if err != nil {
		return err
	}

	interp.operandStack.Push(Boolean{Value: val1 > val2})
	return nil
}

func opLt(interp *Interpreter) error {
	op2, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	op1, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	val1, err := getNumberValue(op1)
	if err != nil {
		return err
	}
	val2, err := getNumberValue(op2)
	if err != nil {
		return err
	}

	interp.operandStack.Push(Boolean{Value: val1 < val2})
	return nil
}

func opAnd(interp *Interpreter) error {
	op2, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	op1, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	bool1, ok1 := op1.(Boolean)
	bool2, ok2 := op2.(Boolean)
	if !ok1 || !ok2 {
		return fmt.Errorf("and requires boolean operands")
	}

	interp.operandStack.Push(Boolean{Value: bool1.Value && bool2.Value})
	return nil
}

func opOr(interp *Interpreter) error {
	op2, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	op1, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	bool1, ok1 := op1.(Boolean)
	bool2, ok2 := op2.(Boolean)
	if !ok1 || !ok2 {
		return fmt.Errorf("or requires boolean operands")
	}

	interp.operandStack.Push(Boolean{Value: bool1.Value || bool2.Value})
	return nil
}

func opNot(interp *Interpreter) error {
	op, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	b, ok := op.(Boolean)
	if !ok {
		return fmt.Errorf("not requires a boolean operand")
	}

	interp.operandStack.Push(Boolean{Value: !b.Value})
	return nil
}

// String operators

func opGet(interp *Interpreter) error {
	index, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	obj, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	idxNum, ok := index.(Number)
	if !ok || !idxNum.IsInt {
		return fmt.Errorf("get requires integer index")
	}

	if str, ok := obj.(String); ok {
		if idxNum.IntVal < 0 || idxNum.IntVal >= len(str.Value) {
			return fmt.Errorf("index out of range")
		}
		// Return the character as a single-character string
		interp.operandStack.Push(String{Value: string(str.Value[idxNum.IntVal])})
		return nil
	}

	return fmt.Errorf("get requires string")
}

func opGetInterval(interp *Interpreter) error {
	count, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	index, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	obj, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	idxNum, ok1 := index.(Number)
	cntNum, ok2 := count.(Number)
	if !ok1 || !ok2 || !idxNum.IsInt || !cntNum.IsInt {
		return fmt.Errorf("getinterval requires integer arguments")
	}

	if str, ok := obj.(String); ok {
		start := idxNum.IntVal
		length := cntNum.IntVal
		if start < 0 || start+length > len(str.Value) {
			return fmt.Errorf("interval out of range")
		}
		interp.operandStack.Push(String{Value: str.Value[start : start+length]})
		return nil
	}

	return fmt.Errorf("getinterval requires string")
}

func opPutInterval(interp *Interpreter) error {
	substr, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	index, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	obj, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	idxNum, ok := index.(Number)
	if !ok || !idxNum.IsInt {
		return fmt.Errorf("putinterval requires integer index")
	}

	str, ok1 := obj.(String)
	sub, ok2 := substr.(String)
	if !ok1 || !ok2 {
		return fmt.Errorf("putinterval requires strings")
	}

	start := idxNum.IntVal
	if start < 0 || start+len(sub.Value) > len(str.Value) {
		return fmt.Errorf("interval out of range")
	}

	// Create new string with replacement
	runes := []rune(str.Value)
	subRunes := []rune(sub.Value)
	copy(runes[start:], subRunes)
	result := String{Value: string(runes)}
	interp.operandStack.Push(result)
	return nil
}

// Flow control operators

func opIf(interp *Interpreter) error {
	codeBlock, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	condition, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	b, ok := condition.(Boolean)
	if !ok {
		return fmt.Errorf("if requires a boolean condition")
	}

	block, ok := codeBlock.(CodeBlock)
	if !ok {
		return fmt.Errorf("if requires a code block")
	}

	if b.Value {
		for _, token := range block.Tokens {
			obj := ParseToken(token)
			if err := interp.Execute(obj); err != nil {
				return err
			}
		}
	}

	return nil
}

func opIfElse(interp *Interpreter) error {
	falseBlock, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	trueBlock, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	condition, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	b, ok := condition.(Boolean)
	if !ok {
		return fmt.Errorf("ifelse requires a boolean condition")
	}

	trueCode, ok1 := trueBlock.(CodeBlock)
	falseCode, ok2 := falseBlock.(CodeBlock)
	if !ok1 || !ok2 {
		return fmt.Errorf("ifelse requires code blocks")
	}

	var block CodeBlock
	if b.Value {
		block = trueCode
	} else {
		block = falseCode
	}

	for _, token := range block.Tokens {
		obj := ParseToken(token)
		if err := interp.Execute(obj); err != nil {
			return err
		}
	}

	return nil
}

func opFor(interp *Interpreter) error {
	codeBlock, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	limit, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	increment, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	initial, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	block, ok := codeBlock.(CodeBlock)
	if !ok {
		return fmt.Errorf("for requires a code block")
	}

	initVal, err := getNumberValue(initial)
	if err != nil {
		return err
	}
	incVal, err := getNumberValue(increment)
	if err != nil {
		return err
	}
	limitVal, err := getNumberValue(limit)
	if err != nil {
		return err
	}

	// Execute loop
	if incVal > 0 {
		for i := initVal; i <= limitVal; i += incVal {
			interp.operandStack.Push(Number{IsInt: false, FloatVal: i})
			for _, token := range block.Tokens {
				obj := ParseToken(token)
				if err := interp.Execute(obj); err != nil {
					return err
				}
			}
		}
	} else if incVal < 0 {
		for i := initVal; i >= limitVal; i += incVal {
			interp.operandStack.Push(Number{IsInt: false, FloatVal: i})
			for _, token := range block.Tokens {
				obj := ParseToken(token)
				if err := interp.Execute(obj); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func opRepeat(interp *Interpreter) error {
	codeBlock, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}
	count, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	num, ok := count.(Number)
	if !ok || !num.IsInt {
		return fmt.Errorf("repeat requires an integer count")
	}

	block, ok := codeBlock.(CodeBlock)
	if !ok {
		return fmt.Errorf("repeat requires a code block")
	}

	for i := 0; i < num.IntVal; i++ {
		for _, token := range block.Tokens {
			obj := ParseToken(token)
			if err := interp.Execute(obj); err != nil {
				return err
			}
		}
	}

	return nil
}

// I/O operators

func opPrint(interp *Interpreter) error {
	obj, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	if str, ok := obj.(String); ok {
		fmt.Print(str.Value)
	} else {
		return fmt.Errorf("print requires a string")
	}
	return nil
}

func opEqualsPrint(interp *Interpreter) error {
	obj, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	// Simple format printing
	switch v := obj.(type) {
	case Number:
		if v.IsInt {
			fmt.Println(v.IntVal)
		} else {
			fmt.Println(v.FloatVal)
		}
	case Boolean:
		fmt.Println(v.Value)
	case String:
		fmt.Println(v.Value)
	case Name:
		if v.IsLiteral {
			fmt.Printf("/%s\n", v.Value)
		} else {
			fmt.Println(v.Value)
		}
	default:
		fmt.Printf("%v\n", obj)
	}
	return nil
}

func opEqualsEqualsPrint(interp *Interpreter) error {
	obj, err := interp.operandStack.Pop()
	if err != nil {
		return err
	}

	// Detailed format printing
	switch v := obj.(type) {
	case Number:
		if v.IsInt {
			fmt.Printf("Number(int): %d\n", v.IntVal)
		} else {
			fmt.Printf("Number(float): %f\n", v.FloatVal)
		}
	case Boolean:
		fmt.Printf("Boolean: %v\n", v.Value)
	case String:
		fmt.Printf("String: (%s)\n", v.Value)
	case Name:
		if v.IsLiteral {
			fmt.Printf("Name(literal): /%s\n", v.Value)
		} else {
			fmt.Printf("Name(reference): %s\n", v.Value)
		}
	case CodeBlock:
		fmt.Printf("CodeBlock: { %v }\n", v.Tokens)
	case *PSDict:
		fmt.Printf("Dict with %d entries\n", len(v.Dict))
	default:
		fmt.Printf("%T: %v\n", obj, obj)
	}
	return nil
}

func opStack(interp *Interpreter) error {
	// Print entire stack from bottom to top
	for i := 0; i < interp.operandStack.Size(); i++ {
		obj := interp.operandStack.items[i]
		switch v := obj.(type) {
		case Number:
			if v.IsInt {
				fmt.Println(v.IntVal)
			} else {
				fmt.Println(v.FloatVal)
			}
		case Boolean:
			fmt.Println(v.Value)
		case String:
			fmt.Printf("(%s)\n", v.Value)
		case Name:
			if v.IsLiteral {
				fmt.Printf("/%s\n", v.Value)
			} else {
				fmt.Println(v.Value)
			}
		default:
			fmt.Printf("%v\n", obj)
		}
	}
	return nil
}

func opQuit(interp *Interpreter) error {
	// Signal to quit - we'll handle this in main
	return fmt.Errorf("QUIT")
}
