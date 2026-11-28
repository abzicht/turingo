---
title: Copy input
description: Copy binary symbols from the input tape to the output tape.
---

Use input such as `1 0 1 1` to copy each symbol to the output tape.

```text
main in:# -> done
main in:0 -> main in::R out:0:R
main in:1 -> main in::R out:1:R
done
```
