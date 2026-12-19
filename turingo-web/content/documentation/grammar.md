---
layout: article
title: Grammar
type: TURINGO DOCUMENTATION
description: Grammar of the Turingo programming language.
---

Turingo describes a named, multi-tape Turing machine.
A program supplies tape initialization instructions and state transitions.
This reference describes the syntax accepted by the Turingo parser and the
behavior that gives each construct meaning.

Before diving into the technical specification below, have a look at the
following example code to get familiar with Turingo:
```turingo
/* Declare an unconditional transition from state main to state foo */
main -> foo

/* Transition to state bar, if tapeA has value "1" */
foo tapeA:1 -> bar
/* Transition back to foo, write "0" to tapeA and move the tape head to the right */
bar -> foo tapeA:0:R
```

## Notation

The grammar is defined using a compact EBNF-like notation:
quoted text is literal, `[ item ]` is optional, `{ item }` repeats zero or more
times, and `|` selects an alternative.

`token` can be any string that contains no whitespace or newlines and that does
not equal
directive labels, `#`, `_`, or `:`.
Tokens may be ordinary strings such as `0`, `hello`, `reg_a`, or `;`.

```ebnf
program           = { logical-line } ;
logical-line      = [ directive | tape-init | instruction ], newline ;
newline           = "\n" | "\r\n" ;
space             = " ", { " " } ;
instruction       = transition | terminating-state ;
state             = token ;
tape              = token ;
transition        = state, { space, read }, space, "->", space, state,
                    { space, action } ;
terminating-state = state ;
read              = tape, ":", cell-value ;
action            = tape, ":", [ cell-value ], [ ":", direction ] ;
tape-init         = tape, ":", cell-value, [ ":", direction ] ;
empty-cell        = "#" ;
wildcard          = "_" ;
cell-value        = token | wildcard | empty-cell ;
direction         = "L" | "R" | "N" | "l" | "r" | "n" ;

directive         = include | define | undef ;
include           = "include", space, token ;
define            = "define", space, token, [ "(", token, { ",", token }, ,")" ], space, program ;
undef             = "undef", space, token ;
```

## Logical Lines

The parser trims leading and trailing whitespace and ignores blank logical
lines. Put one instruction on each logical line.
A line that ends with a backslash (`\`) is joined to the following
line, forming a _logical line_.
This is useful for readable long transitions.

In the case of macros (`define`), using `\` allows macro bodies to define
multiple logical lines (see [Macros](#macros)).

## Comments

`//` starts a line comment; text after it is discarded. Block comments begin
with `/*` and end with `*/`; they may span lines but do not nest. Comments are
removed before processing is continued. `#` is **not** a comment marker: it is
the empty-cell value.

```turingo
// Move over every 1 bit.
scan tape:1 -> scan tape::R

/* This comment can
   span several physical lines. */
```

## States and Transitions

A transition begins with the current state, followed by zero or more read
conditions.

The text after `->` starts with the next state, followed by zero
or more write and movement actions.

```turingo
state_a foo:0 bar:x -> state_b foo:1:R bar:#
```

In this example, the transition applies only when the head of tape `foo` reads
`0` and tape `bar` reads `x`.
It writes `1` to tape `foo`, moves that head right, sets the current cell of
`bar` empty and enters state `state_b`.

`#` matches or writes an empty cell. `_` is a wildcard/no-op: in a read it does
not constrain that tape; in an action it leaves the current cell unchanged.
An omitted value in an action, as in `work::R`, also leaves the cell unchanged
but moves its head. Omitting an action altogether leaves that tape untouched.

```turingo
copy foo:_ bar:# -> copy foo:_:R
// Can also be summarized as:
copy bar:# -> copy foo::R
```

Repeating a tape within one side is legal syntax but later tokens replace
earlier ones, so avoid it.

Every target state must also appear as a source state or a terminating-state
line. `main` must be present; it is the initial state that the simulator enters.

### Transition Matching

In each clock cycle, the Turing machine simulator chooses a matching transition
based on the greatest number of non-wildcard read conditions.

If equally specific transitions match, source order determines the winner.

Consider the heads of tapes `foo` and `bar` both reading the value `1`.
Both of the following transitions match:
```turingo
main foo:1 bar:1 -> halt foo:# bar:# // Winner
main foo:1       -> halt foo:# // Loser
```

The simulator applies the first transition as it has the greatest number of
matching conditions.

### Terminating and Illegal States

A line containing only a state name declares a successful terminating
state:

```turingo
// State halt is terminating
main foo:# -> halt foo:1:R
halt
```

Upon reaching a terminating state, the Turing machine is considered to have finished successfully.
It is not possible to leave a terminating state, even if it defines
transitions.

Illegal states are non-terminating ones whose transitions each have at least one condition that cannot be met by the current tape values.

E.g., if the current value of tape `foo` is `2`, then state
`main` is considered illegal as no transition matches.
```turingo
main foo:1 -> halt
main foo:# -> halt
halt
```


## Built-in Tapes

All tape names are created on demand. Their name can be freely chosen with two
exceptions: the tapes `in` and `out` are reserved.

Input tape (`in`):
- Turing machines can not write to this tape.
- They can read and move the head.
- External systems can _append_ values to this tape.

Output tape (`out`):
- Turing machines can only write to this tape.
- They cannot read nor move the head.
- With each write, the head is automatically moved to the next cell on the right.
- External systems can only read from this tape and cannot move the head.

In a sense, `in` and `out` behave just like UNIX `STDIN` and `STDOUT`, allowing
Turingo programs to be used in corresponding pipes.

### Examples

To copy from input to output:
```turingo
main in:1 -> main in::R out:1
main in:0 -> main in::R out:0

main in:# -> halt // no further characters -> halt
halt
```
Note how the program does not explicitly move the head of out (which would
look like `out:1:R`) as this is done by the simulator.

The following operations are not allowed:
```turingo
main -> main in:0 // Cannot write to in!
main out:1 -> main in:0 // Cannot read from out!
main -> main out:0:R // Cannot explicitly move head of out!
```

## Tape Initialization

Tape initialization is run before program execution. Each line writes one cell at the
current head position; `:L`, `:R`, or `:N` then moves that tape's head. Multiple
lines for a tape are processed in source order.

```turingo
bits:1:L
bits:0:L
bits:1
```

This writes `1`, `0`, and `1` while moving left after the first two writes. The
head remains on the last written cell. Use `#` to explicitly initialize an
empty cell.

## Preprocessing

Preprocessing happens before a line is parsed as a transition or tape
initialization.

### Includes

An include line has exactly one whitespace-separated path:

```turingo
include library.tm
```

The parser searches the current directory and specified "include" paths.

After finding the included file, it is parsed on the spot before parsing of subsequent
lines continues.

Files that were included once are not included a second time. This allows
multiple files to include each other without preprocessor complaints.

With the capability to include code from other files, Turingo encourages modular code design.

### Macros

Macros are textual substitutions that are expanded during preprocessing.

A macro name and each parameter must start with a letter or `_`, followed only
by letters, digits, or `_`.
Macro bodies may contain continued lines and may expand to multiple logical
instructions.
Expansion repeats until stable and is limited to 100 passes to catch recursive
macros.

Using the `turingo` console program, preprocessed and macro-expanded code can
be inspected using the `--preprocess-only` flag:
```bash
turingo --preprocess-only --program example.tm
```

__Object-like Macros__

An object-like macro has no parameter list:

```turingo
// Define macro "one" that expands to "1"
define one 1

// This
foo bar:one -> foo bar:#
// expands to
foo bar:1 -> foo bar:#
```

__Function-like Macros__

A function-like macro requires a parenthesized invocation.
Parameter replacement occurs only at whole identifier boundaries.
Nested parentheses in an invocation are supported.

```turingo
define skip_tape(tape) \
  skip        -> skip_finished \
  skip tape:1 -> skip tape::R \
  skip tape:0 -> skip tape::R

// This
skip_tape(data)
// expands to
skip        -> skip_finished
skip data:1 -> skip data::R
skip data:0 -> skip data::R
```

__Undefine__

Macros can be undefined using the `undef` keyword.
Once undefined, macros are no longer expanded by the preprocessor
```turingo
undef one
// This no longer expands macro "one":
foo bar:one -> foo bar:#
```
