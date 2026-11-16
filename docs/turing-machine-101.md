# What is a Turing Machine?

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
the machine _halts_.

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
