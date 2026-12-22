---
title: Busy Beaver BB(5)
type: EXAMPLE PROGRAM
description: The Turing machine that defines the step count for BB(5)
maxSteps: "100000"
entryFile: main.tm
isReadonly: true
files:
  bb5.tm: |
    define a main
    z
    a t:# -> b t:1:R
    a t:1 -> c t::L
    b t:# -> c t:1:R
    b t:1 -> b t::R
    c t:# -> d t:1:R
    c t:1 -> e t:#:L
    d t:# -> a t:1:L
    d t:1 -> d t::L
    e t:# -> z t:1:R
    e t:1 -> a t:#:L
---

The Busy Beaver Game _plays_ with the halting problem Turing
machines.
It poses the question about the maximum number of steps that any _n_-state
Turing machine can take on a blank tape using _m_ symbols. This number of steps is known as the solution to the Busy Beaver function _BB(n,m)_.

To learn more about Busy Beavers, head to [bbchallenge.org](https://wiki.bbchallenge.org/wiki/Main_Page)!

This example Turing machine is the solution to _BB(5, 1)_, halting after 
47176870 steps
(see _BB(5,1)_ at [bbchallenge.org](https://wiki.bbchallenge.org/wiki/5-state_busy_beaver_winner)).

The Turingo browser simulation is capable of reaching the halting state.
To
reproduce this, increase the clock speed to _∞_ and set the number of steps to
simulate at a time to, e.g., _1000000_. Your browser may complain that a script
is busy. But that's expected since after all, this is a Busy Beaver!
