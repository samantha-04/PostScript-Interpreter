# PostScript Interpreter in Go

A PostScript interpreter implemented in Go with support for dynamic and static scoping.

## Features

All required PostScript commands are implemented:
- **Stack**: dup, exch, pop, copy, clear, count, stack
- **Arithmetic**: add, sub, mul, div, mod
- **Dictionary**: dict, begin, end, def, length
- **String**: length, get, getinterval, putinterval
- **Boolean**: eq, ne, gt, lt, and, or, not
- **Flow Control**: if, ifelse, for, repeat, quit
- **I/O**: print, =, ==

**Data Types**: Numbers (int/float), Booleans, Strings, Names, Code Blocks, Dictionaries

## Building and Running

### Prerequisites
Go 1.16 or later

### Build
```bash
go build
```

### Run Modes

**Interactive (REPL):**
```bash
go run .
```
Example session:
```
PS> 3 4 add =
7
PS> /x 10 def
PS> x 5 mul =
50
PS> quit
```

**File Execution:**
```bash
go run . filename.ps
```

Example `test.ps`:
```postscript
/factorial {
    /n exch def
    n 1 eq { 1 } { n n 1 sub factorial mul } ifelse
} def
5 factorial =
```

## Scoping

### Dynamic Scoping (Default)
The interpreter uses **dynamic scoping** by default. Name lookup searches the dictionary stack from top to bottom at execution time.

```postscript
/x 1 def
/f { x } def
5 dict begin
    /x 2 def
    f =       % Prints 2 (uses current scope's x)
end
```

### Switching to Static Scoping

1. Edit `runtime.go` and change:
   ```go
   var STATIC_SCOPING bool = true  // Change from false to true
   ```

2. Rebuild:
   ```bash
   go build
   ```

With static scoping, the same code prints `1` (uses definition scope's x).

**Test it:** Run `scoping_demo.ps` with both settings to see the difference.

## Testing

Run all automated tests:
```bash
go test -v
```

Tests cover: tokenizer, parser, operators, and scoping (46 tests total, all passing).

## Project Structure

```
psip/
├── main.go              # Entry point, REPL, file execution
├── types.go             # Data types (Number, String, Boolean, etc.)
├── tokenizer.go         # Lexical analysis
├── parser.go            # Token to PSObject conversion
├── runtime.go           # Interpreter execution engine
├── operators.go         # Built-in operator implementations
├── tokenizer_test.go    # Tokenizer tests
├── parser_test.go       # Parser tests
├── operators_test.go    # Operator tests
├── scoping_test.go      # Scoping tests
├── go.mod               # Go module definition
└── README.md            # This file
```

## Examples

**Arithmetic:**
```postscript
3 4 add 5 mul =     % Output: 35
```

**Functions:**
```postscript
/square { dup mul } def
5 square =          % Output: 25
```

**Conditionals:**
```postscript
/abs { dup 0 lt { -1 mul } { } ifelse } def
-5 abs =            % Output: 5
```

**Loops:**
```postscript
1 1 5 { dup mul = } for
% Outputs: 1, 4, 9, 16, 25
```

**Strings:**
```postscript
(PostScript) 0 4 getinterval =   % Output: Post
```

## Language: Go

**Why Go?**
- Clean, readable syntax
- Built-in testing framework
- Strong typing catches errors early
- Fast compilation and execution

**Pros:** Simple to test, good standard library, type safety  
**Cons:** Verbose error handling, requires type assertions for interfaces

## Notes

- PostScript comments: `% comment`
- String literals: `(Hello)`
- Name literals: `/x`
- Code blocks: `{ code }`
- Academic project for CptS 355, WSU
