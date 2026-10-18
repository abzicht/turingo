# Turingo

```text
# Hello, World!
main count:# -> main count:1 out:Hello
main count:1 -> main count:2 out:World
main count:2 -> term count:#
term
```

Turingo is
1. a Turing machine simulator,
2. a dedicated programming language for Turing machines, and
3. the basis for a Turing machine termed [Turing Computer](turing-computer) that runs assembler code.

Use Turingo to create your own Turing machine and watch it being simulated!

## Installation

Ensure that Go (version 1.26) is installed.

Either 
* install `turingo` via `make install`, or
* build it locally via `make` and run it from `./build/turingo`.

## Usage

To run `turingo`, specify a Turing program (identified by its file path).

```bash
turingo --program turing-programs/turingo/binarycount.tm
```


For more options, see `turingo --help`

### Turing Machine Viewer

The command listed above invokes a terminal screen that displays the current Turing state, all tapes, and much more.

Use the keyboard to control the simulation.

* Press `SPACE` to step through the Turing program.
* Press `A` for continuous simulation (pause with `SPACE`).
* Press `+` or `-` to increase or decrease simulation speed.
* Press `Q` to quit the screen.

![Video of the turingo program](turingo-viewer-30.avif)

## Background: What is a Turing Machine

A Turing machine consists of a __state machine__ and __tapes__.

Tapes hold (infinite) cells that can be written to and read from. The Turing
machine controls a __tape head__ that, at any time, has access to a single cell
that it can read and/or write.

By default, cells are considered __empty__. The values that cells can be filled
with must be chosen from a predefined __set of symbols__.

During each transition in the state machine, the Turing machine can move the
tape head to one of the current cell's two neighboring cells.

The state machine defines __states__ and __transitions__ (from one state to
another).

During every step of the Turing machine, a matching transition for the current
state is searched. If there is a matching one, then it is being applied. Else,
the machine halts.

Transitions define _preconditions_ that decide, if the transition is a match.
This includes

* the current Turing machine state and
* the cell values of selected tapes (optional).

In addition, Transitions define the following _postconditions_ that must be
met, if they are applied:

* The next state of the Turing machine,
* the symbols that are being written to selected tapes (optional), and
* the directions in that the head of selected tapes is moved (optional).

In order to be able to run a Turing machine, a given state must be chosen as __initial
state__. Optionally, tapes may be preinitialized with data.

## Turingo Language

The program files passed to `turingo` are written in the Turingo language.
The language can be used to define __states__, __transitions__ and to __preinitialize
tapes__ with desired symbols.

The language has support for __macros__ that are
evaluated by a preprocessor that is built into `turingo`.

The following is an example program that demonstrates some of the language's
features. For a complete documentation, see [the docs](docs/).

```text
# Comments start with "#"

# In Turingo, "main" is always defined as the initial state.
# The following defines a transition from state "main" to state "revert_tapeA".
main -> revert_tapeA

# Simple program that increments the binary value on tapeA.
# Note: this program never halts.
# {

# The following transition defines the precondition "tapeA:#". "#" is a special
# character that marks empty cells.
# I.e., the cell under tapeA's head must be empty.
# After the transition finishes, 
# - the machine is in state "propagate",
# - the current cell of tapeA was filled with symbol "1"
# - after writing to tapeA, its head was moved to the cell's left ("L") neighbor.
increment tapeA:# -> propagate tapeA:1:L

# Increment from 0 to 1 and set all previous bits to 0 via propagate
increment tapeA:0 -> propagate tapeA:1:L
# Skip over a bit with value 1
increment tapeA:1 -> increment tapeA::R

# Set all previous bits to 0
propagate tapeA:1 -> propagate tapeA:0:L

# Reached start of number. Switch back to incrementing
propagate tapeA:# -> increment tapeA::R
# }

# Tapes can be preinitialized before the Turing machine is started.
# The following initializes tape "tapeA" with (1, 1, (head)1).
tapeA:1:R
tapeA:1:R
tapeA:1

# Macros are a powerful tool. Turingo supports multiline macros.
# The following macro "revert" moves a given tape head to the left until it
# finds an empty cell.
# Upon the empty cell, it enters an exit state and moves the tape head to the
# last cell that was not yet empty.
define revert(state, tape, exit_state) \
    state        -> state tape::L \
    state tape:# -> exit_state tape::R

# The following uses the macro to revert the head of tapeA and exit with state
# "increment", a state that starts the program above.
revert(revert_tapeA, tapeA, increment)

# It is also possible to undefine macros:
undef revert

```

### Program Syntax

`turingo` expects one instruction per _logical_ line (lines that end with a
backslash are joined with their s)
__Example:__ The following is an exemplary Turing program instruction that follows
`turingo`'s syntax.
```text
StateA foo:1 -> StateB bar:1:R
```

## Curing

Who would think that one Turing Machine implementation is enough? Right!
In addition to `turingo`, the [curing](curing) folder holds a C-implementation
that sheds off all the go-induced overhead and, hence, may speed up the
simulation. At least, that's the idea. Note, however, that `curing`'s has its
own program syntax.

See the [Readme](curing/Readme.md) for more information.
