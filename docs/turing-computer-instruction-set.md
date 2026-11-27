This document specifies the instruction set of the Turing computer.
See also [Turing computer docs](turing-computer.md).

# Instruction Set

Instructions are written to the _program_ tape.
All instructions are separated with a cell of value `;`.
Binary numbers are always assumed to be little endian.

## add

Format: `add reg_1 reg_2 ;`.

The `add` instruction calculates the sum of two numbers referenced by
registers and writes back the result.

The result is written to the second argument (`reg_2`): `reg_2 <- reg_2 + reg_1`.

## add8

Format: `add8 reg_1 reg_2 ;`.

The `add8` instruction calculates the sum of two 8-bit numbers referenced by
registers and writes back the 8-bit result.

If empty cells are encountered in input registers, they are being read any further and
remaining bits are assumed to be `0`.

The 8-bit result is written to the second argument (`reg_2`): `reg_2 <- (reg_2 + reg_1) mod 256`.
In case of integer overflow, `reg_cond` is set to value `1` (`#` else).

## sub

Format: `sub reg_1 reg_2 ;`.

The `sub` instruction subtracts two numbers referenced by
registers and writes back the result.

The result is written to the second argument (`reg_2`): `reg_2 <- reg_2 - reg_1`.

Note that integer underflow cannot be detected with this instruction and may
lead to unexpected results.

Use finite numbers (e.g., `sub8`), if detection is desired.

## sub8

Format: `sub8 reg_1 reg_2 ;`.

The `sub8` instruction subtracts two 8-bit numbers referenced by
registers and writes back the 8-bit result.

If empty cells are encountered in input registers, they are being read any further and
remaining bits are assumed to be `0`.

The 8-bit result is written to the second argument (`reg_2`): `reg_2 <- (reg_2 - reg_1) mod 256`.
In case of integer underflow, `reg_cond` is set to value `1` (`#` else).

## xor

Format: `xor reg_1 reg_2 ;`.

The `xor` instruction performs a logical exclusive OR on two numbers referenced by
registers and writes back the result.

The result is written to the second argument (`reg_2`): `reg_2 <- reg_2 ^ reg_1`.

## not

Format: `not reg_1 ;`.

The `not` instruction inverts the bits of a single number referenced by
a register and writes back the result: `reg_1 <- ! reg_1`.

## eq (Equals)

Format: `eq reg_1 reg_2 ;`.

The `eq` instruction tests, if two binary strings are equal and reports the
result in `reg_cond` with `reg_cond <- reg_2 == reg_1 ? 1 : 0`.

Not compatible with leading zeroes.

## cmp (Compare)

Format: `cmp reg_1 reg_2 ;`.

The `cmp` instruction compares two binary strings and reports the
result in `reg_cond` with `reg_cond <- (reg_1 == reg_2) ? 0 : (reg_1 < reg_2) ? 1 : -1 `.

Not compatible with leading zeroes.

## label

Format: `label name ;`.

The `label` instruction is skipped by the CPU.
It is used in different instructions such as `jmpl name` to jump to the given
location of the `label`.

The name of a label (`name`) can be chosen freely.
All label names must be registered in the turing machine using the macro
`jmp_register_label(name)`.

## jmpl, jmpr

Format: `jmpl name ;`, `jmpr name ;`.

With `jmpl` and `jmpr`, the program continues execution at the location of the
referenced label that matches `name`.
The program counter is updated accordingly.

The CPU searches the program tape for a matching label. To facilitate the
search, one must choose between `jmpl` and `jmpr` as follows:
- If the associated `label name` instruction is to the left of the jump
  instruction, then `jmpl` (jump left) must be used.
- Else, `jmpr` (jump right) must be used.

## jmp

Format: `jmp reg ;`.

Jump to any address in the program tape (based on program counter `reg_pc`).
The address must be stored in a referenced register.

## brlp, brrp, brlz, brrz

Format: `brlp name ;`.

Branch, if the `reg_cond` register is positive (`brlP`) or zero (`brlZ`).
If the conidition is met, jump to the left (`brLp`) or right (`brRp`).
The program counter is updated accordingly.

If the condition is not met, the program continues with next instruction.

The CPU searches the program tape for a matching label. To facilitate the
search, one must choose between `brLp` and `brRp` as follows:
- If the associated `label name` instruction is to the left of the branch
  instruction, then `brLp` / `brLz` (jump left) must be used.
- Else, `brRp` / `brRz` (jump right) must be used.

## brp, brz

Format: `brp reg ;`.

Branch, if the `reg_cond` register is positive (`brp`) or zero (`brz`).
If the condition is met, jump to the address stoerd in `reg`.

## jsrr

Format: `jsrr reg ;`.

Equal to `jmp` instruction. In addition, the current value of `reg_pc` is
pushed to a stack (tape `pc_stack`) before the jump is performed.

Use `jsrr` to jump to sub-routines.

## ret

Format: `ret ;`.

Counterpart of `jsrr`. Pops an address from `pc_stack` and jumps to it using
`jmp`.

Use `ret` to return from sub-routines.

## ldv (Load Value)

Format `ldv reg 0 1 0 1 1 ;`.

Load a binary string (`0b11010`) of variable length into a register (`reg`): `reg <- 0 1 0 1 1`.

## ldi (Load Indirect)

Format `ldi reg_x reg_y reg_z;`.

Go to RAM address specified by register `reg_x` and copy `reg_y` bits to
register `reg_z`.

## sta (Store Address)

Format `sta reg 0 0 1 1 ;`.

Write the value in a register (`reg`) to RAM at a given binary address (`0b1100`).

## sti (Store Indirect)

Format `sta reg_x reg_y ;`.

Write the value in register (`reg_x`) to RAM at a given binary address stored in `reg_y`.

