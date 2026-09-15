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
include str.tm
include str_hex.tm


# instruction todos:
# see LC-3
# cmp compare
# le lessequal
# eq equal
# jmp jump


# jmp LABEL
# call LABEL:
# create compiler that takes label and creates additional states
# Non-compiled: "cpu cpu_s:program_read_ins program:jmp -> cpu_jmp cpu_s::R program::R"
# Compiled for each label: {
# cpu_jmp program:LABEL  -> cpu_search cpu_s:search_LABEL
# # Found label
# cpu_search cpu_s:search_LABEL label:LABEL -> cpu cpu_s:#:L
# cpu_search cpu_s:search_LABEL program:; -> cpu_search program::L label::L
# cpu_search cpu_s:search_LABEL program:_ -> cpu_search program::L
# }
