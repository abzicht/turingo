# States:
# cpu: main state. Nearly everything else is a sub state
# Tapes:
# cpu_s: Primary sub state. Tape records current CPU state
# cpu_ins: Current instruction
# cpu_ins_param: Parameters for current instruction

include bus.tm
include program.tm
include cpu_register.tm
include alu.tm
include jmp.tm
include str.tm
include str_hex.tm


# instruction todos:
# see LC-3
# cmp compare
# le lessequal
# eq equal
# add support for multiline macros. use macros for bus.tm for various registers
# add turing-machines as unittests, add to makefile target test
