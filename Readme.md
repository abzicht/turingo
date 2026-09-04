# Turingo

This is a Turing Machine simulator for the terminal.
Write your own Turing program and watch it being executed!

## Installation

Ensure that Go (version 1.26) is installed.

Either 
* install `turingo` via `make install`, or
* build it locally via `make` and run it from `./build/turingo`.

## Usage

To run `turingo`, specify a Turing program (identified by its file path).

```bash
turingo --program turing-programs/binarycount.tm.txt
```

This invokes a terminal screen that displays the current Turing state, all
input, output, and working tapes, and much more.

Use the keyboard to control the simulation.

* Press `SPACE` to step through the Turing program.
* Press `A` for continuous simulation (pause with `SPACE`).
* Press `+` or `-` to increase or decrease simulation speed.
* Press `Q` to quit the screen.

![Video of the turingo program](turingo-viewer-30.avif)

### Input Tape

The Turing program above (binary counting) does not use the input tape.
However, some programs may do so.

To provide data to the input tape before program execution, specify,
e.g.,
`--input "1 0 1 0"`. This fills the first four cells of the input tape with the
values 1, 0, 1, 0, respectively.

It is also possible to add values during program execution. For this, press
`:`, followed by the desired value and `ENTER`.

### Timeout

Instead of displaying all steps from the start, it is possible to define a
timeout. The program runs for the provided time in headless mode. Only after
the time limit has been reached, the Turing Machine's current state is being
displayed.

E.g., to run the binary count for exactly 5 seconds, run the following:

```bash
turingo --program turing-programs/binarycount.tm.txt --timeout 5s
```

## Turingo Programs

The program files passed to `turingo` must follow a syntax that is defined in
this section.

In general, a program defines _states_ and _state transitions_. During every
step of the Turing machine, a valid transition for the current state is
searched. If one is found, then it is being applied. Else, the machine aborts.

Every state transition defines the _preconditions_ that must be met for it to be valid.
This includes

* the Turing machine's current state and
* the cell values of the input and working tapes (optional).

In addition, the transition defines the following _postconditions_:

* The state that the Turing machine enters after the transition was applied
  and
* the values that are being written to the current tape cells (optional).

### Program Syntax

__Example:__ The following is an exemplary Turing program instruction that follows
`turingo`'s syntax.
```text
StateA _ 0 -> StateB 1 N R 0
```

This line describes the transition from state `StateA` to `StateB` under the
following conditions:

* `StateA`: The Turing machine is in the given state.
* `_`: The current cell of the input tape is being ignored.
* `0`: The current cell of working tape #1 has value `0`.

After the transition is applied, the Turing machine is in state `StateB` and
the following actions are being performed:
* `1`: the value `1` is being written to working tape #1.
* `N`: the input tape is NOT being moved.
* `R`: working tape #1 is being moved one cell to the right.
* `0`: the value `0` is being written to the output tape.

__State Transition Syntax:__ Given a Turing machine with `n-1` working tapes, then the exact syntax for state transitions is as
follows:

```text
{CURRENT STATE} {REQUIRED INPUT & n-1 WORKING TAPE VALUE(S)} -> \
{NEXT STATE} {n-1 NEW WORKING TAPE VALUE(S)} {INPUT & n-1 WORKING TAPE DIRECTION(S)} {OUTPUT TAPE VALUE}
```

```regex
^\s*(\w+)\s+(([_#]|(-?\d+))\s+){n,}\s*->\s+(\w+)\s+(([_#]|(-?\d+))\s+){n,}\s*([LNR]\s+){n,}([_#]|(-?\d+))\s*$
```

Note:

* the number of entries for input/working tape values and the number of tape
  directions must exactly match `n`.
* the names of the _current_ and _next_ states do not have to preexist. I.e.,
  they can be introduced within the context of state transitions and reused in
  further transitions.

__Cell Values:__ The `turingo` library does not restrict the data type of data stored in tapes. However, the terminal-based executable only supports signed integers.

In the context of state transitions, two special characters are defined:

* `#`: Precondition: The cell is empty. Postcondition: The cell's value is
  being erased.
* `_`: Precondition: The cell's value is not used for matching the transition. Postcondition: the cell's current value is preserved / not being modified.

__Terminating State__ (`^\s*(\w+)\s*$`): In addition to state transitions, the
Turing program may define states that, when reached, indicate valid program
termination.
Such states are defined simply by a line that only holds their name.

__Entrypoint:__ Every program needs an entrypoint. Otherwise, it would only be
a library. `turingo` expects a state to be named `main` and uses this as the
initial state during Turing machine simulation.

__Comments__: (`^\s*#.*$`): Lines with prefix `#` are being ignored by the
parser. They may be used to annotate the program.

### Example Program

To get familiar with the syntax, consider the following program:

```text
# Add 1 to the front of the number
increment _ # -> propagate 1 N L _

# Increment 0 to 1 and set all previous bits to 0
increment _ 0 -> propagate 1 N L _

# Skip over a bit with value 1
increment _ 1 -> increment _ N R _

# Set all previous bits to 0
propagate _ 1 -> propagate 0 N L _

# Reached end of the number. Switch back to incrementing
propagate _ # -> increment _ N R _

# Program entry
main _ _ -> increment _ N N _
```

You can watch its execution with this command:
```bash
turingo --program turing-programs/binarycount.tm.txt
```

In short, the program uses one working tape where it counts to infinity with
only two states, `increment` and `propagate`.

All values on the input tape are being ignored (`_`) and no values are being
written to the output tape (`_`).

## Curing

Who would think that one Turing Machine implementation is enough? Right!
In addition to `turingo`, the [curing](curing) folder holds a C-implementation
that sheds off all the go-induced overhead and, hence, may speed up the
simulation. At least, that's the idea.

Curing
* does not boast a visually pleasing Turing Machine Viewer,
* supports the Turing program syntax described above,
* but is limited to the character set `01#`.
* also allows execution until a given timeout or step limit.

### Usage

Build `curing` via

```bash

cd curing
make
```

This builds two binaries, `curing/build/curing` and `curing/build/curing_dbg`.
The latter is compiled with increased logging capabilities that may slow the
simulation down.

`curing` accepts similar flags as `turingo`. Example:

```bash

./curing --program turing-programs/binarycount.tm.txt --timeout-ms 5000
--log-level 2
```

This runs the binary count program for 5 seconds (5000 milliseconds) and then
exits.

Note that log level 2 is the default. Choose between
* 1 (DEBUG)
* 2 (INFO)
* 3 (WARNING)
* 4 (ERROR)
