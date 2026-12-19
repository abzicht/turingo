# Turingo

```text
/* Turingo program that prints "Hello World" */
main count:# -> main count:1 out:Hello
main count:1 -> main count:2 out:World
main count:2 -> term count:#
term
```

__Turingo__ is
1. a Turing Machine simulator (terminal and [browser](https://turingo.unorder.xyz/)),
2. a dedicated programming language for Turing machines, and
3. the basis for a Turing machine termed [Turing computer](#turing-computer) that runs assembler code.

Use Turingo to create your own Turing machine and watch it being simulated!

Use the browser application to [learn Turingo online](https://turingo.unorder.xyz/)!

## Outline

* [Installation](#installation)
* [Usage (Terminal)](#usage-terminal)
* [Usage (Browser)](#usage-browser)
* [Turing Machine Viewer](#turing-machine-viewer)
* [Turingo Language](#turingo-language)
* [Turing Computer](#turing-computer)
* [Curing](#curing)

## Prerequisites

* Ensure that `go` (version 1.26) is installed.
* For the web-version, ensure that `hugo` (version 0.165.0) is installed.

## Usage (Terminal)

Either 
* install `turingo` via `make install` or
* build it locally via `make` to run it from `./build/turingo`.

To run `turingo`, specify a Turing program (identified by its file path).

```bash
turingo --program turing-programs/turingo/binarycount.tm
```

For more options, see `turingo --help`

### Turing Machine Viewer

The command listed above invokes a terminal screen that displays the current Turing state, all tapes, and much more.

Use the keyboard to control the simulation.

![Video of the turingo program](turingo-viewer-30.avif)

## Usage (Browser)

Either
- compile the static website via `make web` and host a web server in
  `turingo-web/public` or
- run `hugo` live via `make run_web`.

The browser version uses Turingo via Web Assembly.
This enables Turingo programs to be compiled and simulated locally within the
browser.

## Turingo Language

The program files passed to `turingo` are written in the Turingo language.
The language can be used to define __states__, __transitions__ and to __preinitialize
tapes__ with desired symbols.

The language has support for __macros__ that are
evaluated by a preprocessor that is built into `turingo`.

The following is an example program that demonstrates some of the language's
features. For complete documentation and [grammar specification](docs/grammar.md), see [the docs](docs/).

```text
// Line comments start with "//"
/* 
 * Block comments may span
 * multiple lines.
 */

/* 
 * In Turingo, "main" is always defined as the initial state. This state serves
 * as entrypoint.
 * The following defines a transition from state "main" to state "revert_tapeA"
 */
main -> revert_tapeA

/* Simple program that increments the binary value on tapeA.
 * Note: this program never halts.
 * { { {
 */

/*
 * The following transition defines the precondition "tapeA:#". "#" is a special
 * character that marks empty cells.
 * I.e., the cell under tapeA's head must be empty.
 * After the transition finishes, 
 * - the machine is in state "propagate",
 * - the current cell of tapeA was filled with symbol "1"
 * - after writing to tapeA, its head was moved to the cell's left ("L") neighbor.
 */
increment tapeA:# -> propagate tapeA:1:L

/* Increment from 0 to 1 and set all previous bits to 0 via propagate */
increment tapeA:0 -> propagate tapeA:1:L
/* Skip over a bit with value 1 */
increment tapeA:1 -> increment tapeA::R

/* Set all previous bits to 0 */
propagate tapeA:1 -> propagate tapeA:0:L

/* Reached start of number. Switch back to incrementing */
propagate tapeA:# -> increment tapeA::R
/* } } }*/

/* Tapes can be preinitialized before the Turing machine is started.
 * The following initializes tape "tapeA" with (1, 1, (head)1).
*/
tapeA:1:R
tapeA:1:R
tapeA:1

/* Macros are a powerful tool. Turingo supports multiline macros.
 * The following macro "revert" moves a given tape head to the left until it
 * finds an empty cell.
 * Upon the empty cell, it enters an exit state and moves the tape head to the
 * last cell that was not yet empty.
 */
define revert(state, tape, exit_state) \
    state        -> state tape::L \
    state tape:# -> exit_state tape::R

/*
 * The following uses the macro to revert the head of tapeA and exit with state
 * "increment", a state that starts the program above.
 */
revert(revert_tapeA, tapeA, increment)

/* It is also possible to undefine macros: */
undef revert

```
## Turing Computer

Having a language for writing Turing machines and a corresponding tool for
simulating these machines is cool.
However, we can take it one step further: With [turing-computer](turing-computer),
this project hosts a Turing machine library
that simulates a complete computer on tapes.
This includes a CPU, ALU, RAM, and BUS.

The computer runs assembly programs that are stored in a corresponding tape.
With the Turing computer, programmers can feed custom assembly programs into a
Turing machine and, using `turingo`, watch it the assembly code being executed.

For more information, see [turing-computer](turing-computer).

## Curing

Who would think that one Turing machine implementation is enough? Right!
In addition to `turingo`, the folder [curing](curing) holds a C-implementation
that sheds off all the go-induced overhead and, hence, may speed up the
simulation. At least, that's the idea. Note, however, that `curing`'s has its
own program syntax that is not as rich as that of `turingo`.

See the [Readme](curing/Readme.md) for more information.
