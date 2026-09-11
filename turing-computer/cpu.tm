# States:
# cpu: main state. Nearly everything else is a sub state
# Tapes:
# cpu_s: Primary sub state. Tape records current CPU state
# cpu_ins: Current instruction
# cpu_ins_param: Parameters for current instruction

include bus.tm
include program.tm
include cpu_register.tm
include cpu_alu.tm
