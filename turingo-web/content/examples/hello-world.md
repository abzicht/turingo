---
title: Hello World
description: Write two symbols to the output tape and halt.
---

This minimal program writes `Hello` and `World` to the output tape.

```text
main count:# -> main count:1 out:Hello
main count:1 -> main count:2 out:World
main count:2 -> term count:#
term
```
