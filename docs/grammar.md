# Grammar

# Turingo Grammar

This document defines the formal syntax of the Turingo programming language.

The grammar uses an extended Backus–Naur Form (EBNF)-style notation.

## 1. Grammar notation

| Notation | Meaning |
|---|---|
| `"text"` | A literal piece of syntax |
| `name` | A reference to another grammar rule |
| `[ item ]` | Optional item |
| `{ item }` | Zero or more repetitions |
| `( ... ) ` | Grouping |
| `,` | Concatenation |
| ` a \| b ` | One of the alternatives |
| `;` | Ends a grammar rule |

For example:

```ebnf
parameter-list = [ parameter, { ",", parameter } ] ;
```

This means that a parameter list may be empty, or contain one or more comma-separated parameters.

## 2. Source files

A Turingo source file consists of zero or more declarations followed by the end of the file.

```ebnf
source-file = { declaration } ;
```

A declaration may be a Turing state transition, tape, macro, import, or comment declaration.

```ebnf
declaration =
      transition-declaration
    | tape-declaration
    | macro-declaration
    | include-declaration
    | comment-declaration
    ;
```

## 3. Lexical structure

### 3.1 Identifiers

Identifiers name Turing states, tapes, cell values, macros, and other program elements.

```ebnf
letter = "A" | "B" | "C" | "D" | "E" | "F" | "G"
       | "H" | "I" | "J" | "K" | "L" | "M" | "N"
       | "O" | "P" | "Q" | "R" | "S" | "T" | "U"
       | "V" | "W" | "X" | "Y" | "Z" | "a" | "b"
       | "c" | "d" | "e" | "f" | "g" | "h" | "i"
       | "j" | "k" | "l" | "m" | "n" | "o" | "p"
       | "q" | "r" | "s" | "t" | "u" | "v" | "w"
       | "x" | "y" | "z" ;
digit = "0" | "1" | "2" | "3" | "4" | "5" | "6" | "7" | "8" | "9" ;
symbol = "[" | "]" | "{" | "}" | "(" | ")" | "<" | "_"
       | "'" | '"' | "=" | "|" | "." | "," | ";" | "-"
       | "+" | "*" | "?" ;

whitespace = " " | "\t" , { " " | "\t"}
character = letter | digit | symbol ;
identifier = { character } ;
```

Examples:

```turingo
name
user_id
calculate2
```


### 3.2 Keywords

The following identifiers are reserved by Turingo:

```text
in
out
main
->
:
```

Reserved keywords cannot be used as identifiers.

### 3.3 Tape Directions

Turing state transitions may define the direction in that a tape head is moved.
These directions include left (L), none (N), and right (N):

```ebnf
tape-direction = ( "L" | "N" | "R" ) ;
```

### 3.4 Comments

Single-line comments begin with `#` and continue to the end of the line.

```turingo
# This is a comment
```

Multiline comments are currently not supported

Comments are ignored by the parser.

## 5. Declarations

### 5.1 Transition declarations

Immutable variables use `let`.

```ebnf
transition-declaration =
    identifier , { whitespace , identifier ,  ":" , identifier } , whitespace ,"->" , whitespace , identifier , { whitespace , identifier , [ ":" , identifier ] , [ ":" , tape-direction ] } , "\n";
```

Examples:

```turingo
main -> main_2
main tape_a:0 -> main tape_a:1
main tape_a:1 tape_b:0 -> main tape_a::R tape_b:#:R
```

### 5.2 Tape declarations

```ebnf
function-declaration =
    "fn",
    identifier,
    "(",
    [ parameter-list ],
    ")",
    [ "->", type ],
    block
    ;
```

Parameters are declared as a name followed by a type.

```ebnf
parameter-list = parameter, { ",", parameter } ;
parameter      = identifier, ":", type ;
```

Example:

```turingo
fn add(a: Int, b: Int) -> Int {
    return a + b
}
```

A function without a return type returns `Unit`:

```turingo
fn log(message: String) {
    print(message)
}
```

### 5.3 Type declarations

```ebnf
type-declaration =
    "type",
    identifier,
    "=",
    type-body
    ;

type-body =
      struct-body
    | enum-body
    ;
```

A struct contains named fields:

```ebnf
struct-body =
    "{",
    { field-declaration },
    "}"
    ;

field-declaration =
    identifier,
    ":",
    type
    ;
```

Example:

```turingo
type User = {
    name: String
    age: Int
}
```

An enum contains one or more variants:

```ebnf
enum-body =
    "|",
    enum-variant,
    { "|", enum-variant }
    ;

enum-variant =
    identifier,
    [ "(", [ type-list ], ")" ]
    ;

type-list = type, { ",", type } ;
```

Example:

```turingo
type Result =
    | Success(Int)
    | Failure(String)
```

### 5.4 Import declarations

```ebnf
import-declaration =
    "import",
    module-path,
    [ "as", identifier ]
    ;

module-path =
    identifier,
    { ".", identifier }
    ;
```

Examples:

```turingo
import math
import standard.collections as collections
```

## 6. Statements

```ebnf
statement =
      variable-declaration
    | expression-statement
    | if-statement
    | while-statement
    | return-statement
    | block
    ;
```

### 6.1 Blocks

A block is a sequence of statements enclosed in braces.

```ebnf
block = "{", { statement }, "}" ;
```

Example:

```turingo
{
    let x = 10
    print(x)
}
```

### 6.2 Expression statements

```ebnf
expression-statement = expression ;
```

Example:

```turingo
print("Hello")
counter = counter + 1
```

### 6.3 Conditional statements

```ebnf
if-statement =
    "if",
    expression,
    block,
    [ "else", ( if-statement | block ) ]
    ;
```

Examples:

```turingo
if age >= 18 {
    print("Adult")
}
```

```turingo
if score >= 90 {
    print("A")
} else if score >= 80 {
    print("B")
} else {
    print("Other")
}
```

### 6.4 While loops

```ebnf
while-statement =
    "while",
    expression,
    block
    ;
```

Example:

```turingo
while count < 10 {
    count = count + 1
}
```

### 6.5 Return statements

```ebnf
return-statement =
    "return",
    [ expression ]
    ;
```

Examples:

```turingo
return
```

```turingo
return total
```

## 7. Expressions

```ebnf
expression =
      assignment-expression
    | logical-expression
    ;
```

### 7.1 Assignment

```ebnf
assignment-expression =
    identifier,
    assignment-operator,
    expression
    ;

assignment-operator =
      "="
    | "+="
    | "-="
    | "*="
    | "/="
    ;
```

Example:

```turingo
count = 1
count += 2
```

### 7.2 Binary expressions

```ebnf
logical-expression =
    comparison-expression,
    { logical-operator, comparison-expression }
    ;

comparison-expression =
    additive-expression,
    [ comparison-operator, additive-expression ]
    ;

additive-expression =
    multiplicative-expression,
    { additive-operator, multiplicative-expression }
    ;

multiplicative-expression =
    unary-expression,
    { multiplicative-operator, unary-expression }
    ;

unary-expression =
      [ unary-operator ], primary-expression
    ;

logical-operator =
      "&&"
    | "||"
    ;

comparison-operator =
      "=="
    | "!="
    | "<"
    | "<="
    | ">"
    | ">="
    ;

additive-operator =
      "+"
    | "-"
    ;

multiplicative-operator =
      "*"
    | "/"
    | "%"
    ;

unary-operator =
      "!"
    | "-"
    ;
```

### 7.3 Primary expressions

```ebnf
primary-expression =
      identifier
    | literal
    | function-call
    | array-literal
    | "(" , expression , ")"
    ;
```

### 7.4 Literals

```ebnf
literal =
      integer-literal
    | string-literal
    | "true"
    | "false"
    | "null"
    ;
```

### 7.5 Function calls

```ebnf
function-call =
    identifier,
    "(",
    [ argument-list ],
    ")"
    ;

argument-list =
    expression,
    { ",", expression }
    ;
```

Example:

```turingo
add(2, 3)
print("Hello")
```

### 7.6 Array literals

```ebnf
array-literal =
    "[",
    [ expression, { ",", expression } ],
    "]"
    ;
```

Examples:

```turingo
[]
[1, 2, 3]
["red", "green", "blue"]
```

## 8. Operator precedence

Operators with higher precedence are evaluated first.

| Precedence | Operators | Associativity |
|---:|---|---|
| 7 | Function calls, indexing, grouping | Left |
| 6 | `!`, unary `-` | Right |
| 5 | `*`, `/`, `%` | Left |
| 4 | `+`, `-` | Left |
| 3 | `<`, `<=`, `>`, `>=` | Left |
| 2 | `==`, `!=` | Left |
| 1 | `&&` | Left |
| 0 | `||` | Left |

For example:

```turingo
result = 2 + 3 * 4
```

is interpreted as:

```turingo
result = 2 + (3 * 4)
```

Parentheses can be used to override precedence:

```turingo
result = (2 + 3) * 4
```

## 9. Complete example

The following program conforms to the grammar defined above:

```turingo
import math

type User = {
    name: String
    age: Int
}

fn is-adult(user: User) -> Bool {
    return user.age >= 18
}

fn main() {
    let user = User {
        name: "Ada"
        age: 36
    }

    if is-adult(user) {
        print(user.name + " is an adult")
    } else {
        print(user.name + " is not an adult")
    }
}
```

## 10. Syntax versus semantics

This grammar defines the structure of valid Turingo programs. It does not define every rule governing program behavior.

For example, the grammar may allow this expression:

```turingo
let result = 10 / 0
```

Whether this produces a compile-time error, a runtime error, or a special value is defined by the semantic rules of the language, not by this grammar.

