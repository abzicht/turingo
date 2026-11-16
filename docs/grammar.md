> This file was created by Codex (AI). It was assessed and improved by abzicht.

# Turingo Grammar

Turingo describes a named, multi-tape Turing machine. A program supplies tape
initialization instructions and state transitions; the state named `main` is
the required entry point. This reference describes the syntax accepted by the
current parser and the behavior that gives each construct meaning.

## Notation

The grammar uses a compact EBNF-like notation: quoted text is literal,
`[ item ]` is optional, `{ item }` repeats zero or more times, and `|` selects
an alternative. `space` means one or more spaces, tabs, or logical newlines.

```ebnf
program           = { logical-line } ;
logical-line      = [ directive | tape-init | instruction ] ;
directive         = include | define | undef ;
instruction       = transition | terminating-state ;
transition        = state, { space, read }, space, "->", space, state,
                    { space, action } ;
terminating-state = state ;
read              = tape, ":", cell-value ;
action            = tape, ":", [ cell-value ], [ ":", direction ] ;
tape-init         = tape, ":", cell-value, [ ":", init-direction ] ;
direction         = "L" | "R" | "N" | "l" | "r" | "n" | "0" ;
init-direction    = "L" | "R" | "N" ;
```

In transition lines, `state`, `tape`, and `cell-value` are whitespace-free
tokens. A tape token must not contain `:`. Values may be ordinary strings such
as `0`, `hello`, `reg_a`, or `;`; they cannot contain whitespace or `:`. Tape
initialization is more restrictive: its tape and value use word characters,
digits, `#`, and `;` only.

## Source Lines, Whitespace, and Comments

The parser trims leading and trailing whitespace and ignores blank logical
lines. Put one instruction on each logical line. A physical line ending in a
backslash (`\`) is joined to the following line, which is useful for readable
long transitions and macro bodies.

`//` starts a line comment; text after it is discarded. Block comments begin
with `/*` and end with `*/`; they may span lines but do not nest. Comments are
removed before continuation processing. `#` is **not** a comment marker: it is
the empty-cell value.

```turingo
// Move over every 1 bit.
scan tape:1 -> scan tape::R

/* This comment can
   span several physical lines. */
```

## States and Transitions

A transition begins with the current state, followed by zero or more read
conditions. The text after `->` starts with the next state, followed by zero
or more write and movement actions.

```turingo
state_a work:0 in:x -> state_b work:1:R out:done
```

In this example, the transition applies only when the head of `work` reads `0` and the input
tape (`in`) reads `x`. It writes `1` to tape `work`, moves that head right, appends
`done` to the output tape (`out`), and enters `state_b`.

`#` matches or writes an empty cell. `_` is a wildcard/no-op: in a read it does
not constrain that tape; in an action it leaves the current cell unchanged.
An omitted value in an action, as in `work::R`, also leaves the cell unchanged
but moves its head. Omitting an action altogether leaves that tape untouched.

```turingo
copy in:_ work:# -> copy work:_:R
```

Each action must be one `tape:value[:direction]` token; `:` cannot stand alone.
Repeating a tape within one side is legal syntax but later tokens replace
earlier ones, so avoid it.

The simulator chooses a matching transition with the greatest number of
non-wildcard read conditions. If equally specific transitions match, source
order determines the winner. A state with no matching transition is an illegal
halt. A line containing only a state name declares a successful terminating
state:

```turingo
main -> halt tape:1
halt
```

Every target state must also appear as a source state or a terminating-state
line. `main` must be present; it becomes the initial state.

## Built-in Tapes

All tape names are created on demand. The special `in` tape is normally filled
from the CLI `--input` option and may be read or moved __but not written__. The
special `out` tape may be written __but not moved__ explicitly. Each non-ignored
write to `out` automatically advances its head right, making it an append-only
output stream. Other names denote working tapes.

## Tape Initialization

Tape initialization runs before execution. Each line writes one cell at the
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

## Includes and Macros

Preprocessing happens before a line is parsed as a transition or tape
initialization. An include line has exactly one whitespace-separated path:

```turingo
include library.tm
```

The parser searches the current directory and paths passed with `-I`. A given
include path is processed at most once, preventing include loops.

Macros are textual substitutions. A macro name and each parameter must start
with a letter or `_`, followed only by letters, digits, or `_`.

```ebnf
define = "define", space, macro-name,
         [ "(", [ parameter, { ",", parameter } ], ")" ], space, body ;
undef  = "undef", space, macro-name ;
```

An object-like macro has no parameter list; a function-like macro requires a
parenthesized invocation. Parameter replacement occurs only at whole
identifier boundaries. Nested parentheses in an invocation are supported.
Expansion repeats until stable and is limited to 100 passes to catch recursive
macros.

```turingo
define move_right(state, tape) state -> state tape::R
move_right(scan, data)
undef move_right
```

Macro bodies may contain continued lines and may expand to multiple logical
instructions:
```turingo
define invert(tape) \
    foo tape:0 -> foo tape:1:R \
    foo tape:1 -> foo tape:0:R \
    foo tape:# -> bar tape::L

invert(data)
```

To inspect a preprocessed (i.e., macro expanded) program without running it, use the
flag `--preprocess-only`:

```bash
turingo --preprocess-only --program example.tm
```
