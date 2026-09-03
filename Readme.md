# Turingo

This is a Turing Machine simulator for the terminal.
Write your own Turing program and watch it being executed!


## Usage

Ensure that Go (version 1.26) is installed.

Either 
* install `turingo` via `make install`, or
* build it locally via `make` and run it from `./build/turingo`.

To run `turingo`, specify a Turing program (identified by its file path).

```bash
turingo --program turing-programs/decimalcount.tm.txt
```

This invokes a terminal screen that displays the current Turing state, all
input, output, and working bands, and much more.

Use the keyboard to control the simulation.

* Press `SPACE` to step through the Turing program.
* Press `A` for continuous simulation (pause with `SPACE`).
* Press `+` or `-` to increase or decrease simulation speed.
* Press `Q` to quit the screen.

![Video of the turingo program](turingo-viewer-30.avif)

### Input Band

The Turing program above (decimal counting) does not use the input band.
However, some programs may do so.

To provide data to the input band before program execution, specify,
e.g.,
`--input "1 0 1 0"`. This fills the first four cells of the input band with the
values 1, 0, 1, 0, respectively.

It is also possible to add values during program execution. For this, press
`:`, followed by the desired value and `ENTER`.

### Timeout

Instead of displaying all steps from the start, it is possible to define a
timeout. The program runs for the provided time in headless mode. Only after
the time limit has been reached, the Turing Machine's current state is being
displayed.

E.g., to run the decimal count for exactly 5 seconds, run the following:

```bash
turingo --program turing-programs/decimalcount.tm.txt --timeout 5s
```

## Turing Program Syntax

## Curing

Who would think that one Turing Machine implementation is enough? Right!
In addition to `turingo`, the [curing](curing) folder holds a C-implementation
that sheds off all the go-induced overhead and, hence, may speed up the
simulation. At least, that's the idea.

Curing does not boast a visually pleasing Turing Machine Viewer. Besides that,
it fully supports the Turing program syntax described above and also allows,
e.g. execution until a given timeout.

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

./curing --program turing-programs/decimalcount.tm.txt --timeout-ms 5000
--log-level 2
```

This runs the decimal count program for 5 seconds (5000 milliseconds) and then
exits.

Note that log level 2 is the default. Choose between 1 (DEBUG), 2 (INFO), 3
(WARNING), and 4 (ERROR).
