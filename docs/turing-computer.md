# Turing Computer

The [Turing computer](../turing-computer) is a collection of `turingo` program
files that aim to implement a computer for the [Little Computer 3 (LC3)](https://en.wikipedia.org/wiki/Little_Computer_3) assembly language.

## Usage - Quick Guide

The Turing computer program files form a `turingo` library that programmers can use to run assembly code.

To include the library, use the `turingo` flag `-I path/to/turing-computer`.
In the following example, the library is included in order to run the program `program_add_test.tm`:

```bash
turingo -I turing-computer -program unittests/turing-computer/program_add_test.tm
```

In this example, the program file preinitializes a tape with assembly code and specifies an entrypoint for the library.

The assembly code execution is typically started by including `cpu.tm` and entering state `cpu` with the current cell of tape `cpu_s` being set to `program_read_ins`:
```tm
include cpu.tm
main -> cpu cpu_s:program_read_ins
```

The `cpu` expects assembly code to be present on tape `program`.
This tape is typically initialized as shown in the following example.
```tm
/* Register assembly code
 * "ldv reg_a 0 1 ;
 *  ldv reg_b 1 1 ;
 *  add reg_b reg_a ;"
 */
program:;:L
program:reg_a:L
program:reg_b:L
program:add:L
program:;:L
program:1:L
program:1:L
program:reg_b:L
program:ldv:L
program:;:L
program:1:L
program:0:L
program:reg_a:L
program:ldv
```

Note that the program is written bottom-to-top. This is due to the nature of
tape initialization: in order to have the tape head point to the first
instruction when the Turing machine starts, it is the easiest to write the first
instruction last.

To facilitate inizialization of assembly code, dedicated macros exist in
[asm.tm](../turing-computer/asm.tm).
Using these macros, the code above can be expressed as follows:
```tm
include asm.tm
asm_add(reg_b, reg_a)
asm_ldv2(reg_b, 1, 1)
asm_ldv2(reg_a, 0, 1)
asm_start
```

To learn the meaning of instructions `ldv` and `add` and of `reg_a` and
`reg_b`, continue reading!

## Turing Machine

The Turing Machine that implements the computer is kept modular.

The main component, `cpu.tm`, defines a primary state `cpu` and a primary tape
`cpu_s` that is treated as a stack of sub-states.

Submodules offer interfaces that are typically entered by pushing a
submodule-related state entry into `cpu_s`.
Submodules are expected to return to state `cpu` with transition `cpu cpu_s:#:L`. I.e.,
they pop the state stack.

`asm.tm` is not a submodule. It provides macros for easier coding of computer
programs that can be run by the Turing Computer.

## CPU

The CPU defines multiple registers, each having its own tape.

| Register | Name | Description |
| -------- | ---- | ----------- |
| `reg_a`, `reg_b`, `reg_c`, `reg_d` | General purpose registers | Free to use by program. |
| `reg_cond` | Condition register | Stores the result of a previous operation. E.g., may be `1` after instruction `eq`. |
| `reg_pc` | Program counter | Holds the index of the currently executed instruction in the program. First instruction has program counter value `0` |

