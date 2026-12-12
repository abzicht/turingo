---
layout: single
entryFile: main.tm
files:
  main.tm: |
    // Turing machine for addition of equal-length numbers.
    // Calculate sum = a + b.

    main -> add /* Entrypoint */
    add a:0 b:0 -> add a::R b::R sum:0:R
    add a:0 b:1 -> add a::R b::R sum:1:R
    add a:1 b:0 -> add a::R b::R sum:1:R
    add a:1 b:1 -> add_carry a::R b::R sum:0:R /* Remember carry bit */
    add_carry a:0 b:0 -> add a::R b::R sum:1:R
    add_carry a:1 b:0 -> add_carry a::R b::R sum:0:R
    add_carry a:0 b:1 -> add_carry a::R b::R sum:0:R
    add_carry a:1 b:1 -> add_carry a::R b::R sum:1:R

    /* Upon reaching end of a and b: */
    add -> finish
    add_carry -> finish sum:1:R
    finish /* Terminating state */

    /* Initialize values in tapes a and b */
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

Use the editor below to define a Turing machine and simulate it.
