---
title: Copy input
type: EXAMPLE PROGRAM
description: Copy binary symbols from the input tape to the output tape.
input: 1 0 1 1
entryFile: main.tm
isReadonly: true
files:
  main.tm: |
    include copy-rules.tm
    main in:# -> done
    done
  copy-rules.tm: |
    main in:0 -> main in::R out:0
    main in:1 -> main in::R out:1
---

Use input such as `1 0 1 1` to copy each symbol to the output tape.

The editor below is preloaded with a main program and a separate file containing its copy rules.
