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

Use the editor below to define a Turing machine and simulate it.
