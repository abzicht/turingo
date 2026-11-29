---
title: Hello World
type: EXAMPLE PROGRAM
description: Write two symbols to the output tape and halt.
input: ""
entryFile: main.tm
isReadonly: true
files:
  main.tm: |
    main -> write out:Hello
    write -> terminate out:World
    terminate
---

The editor below is preloaded with the program.
