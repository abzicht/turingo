---
layout: single
input: 1 0 1 1
entryFile: main.tm
files:
  main.tm: |
    main in:# -> done
    main in:0 -> main in::R out:0
    main in:1 -> main in::R out:1
    done
---
