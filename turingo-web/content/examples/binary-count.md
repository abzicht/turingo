---
title: Binary Count
type: EXAMPLE PROGRAM
description: Increment a binary counter represented by a single tape.
maxSteps: "1004"
input: ""
entryFile: main.tm
isReadonly: true
files:
  main.tm: |
    /* Binary Count
     * ------------
     * Increments number in working tape "counter" without terminating.
     * Entrypoint: State "countbinary"
     */
    countbinary -> increment

    // Add 1 to the front of the number
    increment counter:# -> propagate counter:1:L
    // Increment 0 to 1 and set all previous bits to 0
    increment counter:0 -> propagate counter:1:L
    // Skip over a bit with value 1
    increment counter:1 -> increment counter::R
    // Set all previous bits to 0
    propagate counter:1 -> propagate counter:0:L
    // Reached end of the number. Switch back to incrementing
    propagate counter:# -> increment counter::R
    /*
     * ------------
     * Binary Count
    */

    // Program entry
    main -> countbinary
---

This example increments a binary number, starting at zero.

The Turing machine does not terminate by itself.

