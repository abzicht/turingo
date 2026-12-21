---
title: Turing Computer
type: EDITOR
description: Editor that includes the Turing Computer lib.
input: ""
speed: 84
entryFile: example-xor.tm
isReadonly: false
includedirs: 
  - lib
filePaths:
  example-xor.tm:             static/programs/turing-computer-example-xor.tm
  example-subroutines.tm:             static/programs/turing-computer-example-subroutines.tm
  lib/alu.tm:          static/build/turing-computer/alu.tm
  lib/alu8.tm:         static/build/turing-computer/alu8.tm
  lib/asm.tm:          static/build/turing-computer/asm.tm
  lib/bus.tm:          static/build/turing-computer/bus.tm
  lib/bus_copy_n.tm:   static/build/turing-computer/bus_copy_n.tm
  lib/cpu.tm:          static/build/turing-computer/cpu.tm
  lib/cpu_pc.tm:       static/build/turing-computer/cpu_pc.tm
  lib/cpu_register.tm: static/build/turing-computer/cpu_register.tm
  lib/jmp.tm:          static/build/turing-computer/jmp.tm
  lib/load.tm:         static/build/turing-computer/load.tm
  lib/program.tm:      static/build/turing-computer/program.tm
  lib/ram.tm:          static/build/turing-computer/ram.tm
  lib/store.tm:        static/build/turing-computer/store.tm
  lib/str.tm:          static/build/turing-computer/str.tm
  lib/str_hex.tm:      static/build/turing-computer/str_hex.tm
  lib/tapes.tm:        static/build/turing-computer/tapes.tm
  LICENSE:             static/build/LICENSE
---

Write programs using the Turing Computer library.

Select the example program `example-xor.tm` or `example-subroutines.tm` as
entrypoint to test the library.
