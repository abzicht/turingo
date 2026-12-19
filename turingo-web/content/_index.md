---
layout: single
entryFile: main.tm
files:
  main.tm: |
    // Turing machine for binary addition (little-endian)
    // Calculates sum = a + b.

    main -> add /* Machine entrypoint */

    /* 1 <- 1 + 0 */
    add a:0 b:0 -> add a::R b::R sum:0:R
    add a:# b:0 -> add      b::R sum:0:R
    add a:0 b:# -> add a::R      sum:0:R
    add a:0 b:1 -> add a::R b::R sum:1:R
    add a:# b:1 -> add      b::R sum:1:R
    add a:1 b:0 -> add a::R b::R sum:1:R
    add a:1 b:# -> add a::R      sum:1:R
    add a:1 b:1 -> carry a::R b::R sum:0:R /* Remember carry bit */

    /* With carry bit:
     * 1 <- 0 + 0
     * 0 <- 1 + 0
     * 1 <- 1 + 1
     */
    carry a:0 b:0 -> add a::R b::R sum:1:R
    carry a:# b:0 -> add      b::R sum:1:R
    carry a:0 b:# -> add a::R      sum:1:R
    carry a:0 b:1 -> carry a::R b::R sum:0:R
    carry a:# b:1 -> carry      b::R sum:0:R
    carry a:1 b:0 -> carry a::R b::R sum:0:R
    carry a:1 b:# -> carry a::R      sum:0:R
    carry a:1 b:1 -> carry a::R b::R sum:1:R

    /* Upon reaching end of a and b: */
    add -> finish
    carry -> finish sum:1:R
    finish /* Terminating state */

    /* Initialize example values in tapes a and b */
    a:1:L
    a:1:L
    a:0:L
    a:1:L
    a:1:L
    a:0

    b:1:L
    b:0:L
    b:1:L
    b:0:L
    b:1:L
    b:0

---

__Turingo__ is a programming language that describes and simulates [Turing
Machines](/documentation/turing-machine-101/).  

__Features:__
- Simple syntax for __multi-tape__ programming
- Preprocessor with __C-style macro support__
- __"include"__ statements for using libraries and for development in multiple files
- Terminal program with __debugging__ capabilities (conditional breakpoints, etc.)

The Turingo simulator is written in Go. It is available for the
[terminal](https://github.com/abzicht/turingo) and in the browser.
Use the [editor below](#turingo-editor) to try out Turingo and run a Turing machine!

See the [list of examples](/examples/) for exemplary Turingo programs and the
[documentation](/documentation/) for a description of the programming language.

Turingo is the foundation of an ambitious project: The [Turing
Computer](/turing-computer/)!
The Turing Computer is a _Turingo library_ that runs human-readable assembler
code within a Turing machine.
Learn, [how to write your own
assembler programs and run them in a Turing machine](/turing-computer/)!

To get familiar with Turingo, try it out with the editor below!
