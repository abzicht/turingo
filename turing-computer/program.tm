# Tapes:
# program: Instructions, separated by placeholder ";"

# Generic copy fragments for copying to ALU (FROM param must already be set in bus_param)
cpu_copy_alu_b -> cpu cpu_s:bus_copy bus_param:alu_b:L
cpu_copy_alu_a -> cpu cpu_s:bus_copy bus_param:alu_a:L
# Generic copy fragments for copying to whatever reg "program" is set to (FROM param must already be set in bus_param)
cpu_copy_program program:reg_a -> cpu cpu_s:bus_copy bus_param:reg_a:L
cpu_copy_program program:reg_b -> cpu cpu_s:bus_copy bus_param:reg_b:L

# Skip ";" if no instruction is currently set
cpu cpu_s:program_read_ins cpu_ins:# program:; -> cpu program::R
# In case of program having an empty cell, revert to the previous state in
# cpu_s
cpu cpu_s:program_read_ins cpu_ins:# program:# -> cpu cpu_s::L

# Generic helper: Store program_finish_ins in cpu_s and move tape head to the right
cpu cpu_s:program_exec_ins -> cpu_exec_ins cpu_s:program_finish_ins:R

# Read instruction ADD/SUB {
# Syntax: "add b a ;" = "a <- b + a"
#         "sub b a ;" = "a <- a - b"
cpu cpu_s:program_read_ins program:add       -> cpu cpu_ins:add cpu_s:program_read_alu_b program::R
cpu cpu_s:program_read_ins program:sub       -> cpu cpu_ins:sub cpu_s:program_read_alu_b program::R

cpu cpu_s:program_read_alu_b program:reg_a   -> cpu_copy_alu_b  cpu_s:program_read_alu_a:R bus_param:reg_a:R program::R
cpu cpu_s:program_read_alu_b program:reg_b   -> cpu_copy_alu_b  cpu_s:program_read_alu_a:R bus_param:reg_b:R program::R

cpu cpu_s:program_read_alu_a program:reg_a   -> cpu_copy_alu_a  cpu_s:program_exec_ins:R bus_param:reg_a:R
cpu cpu_s:program_read_alu_a program:reg_b   -> cpu_copy_alu_a  cpu_s:program_exec_ins:R bus_param:reg_b:R

cpu_exec_ins cpu_ins:add -> cpu cpu_s:alu_add
cpu_exec_ins cpu_ins:sub -> cpu cpu_s:alu_sub

cpu cpu_s:program_finish_ins   cpu_ins:add -> cpu_copy_program cpu_s:program_finish_ins_2:R bus_param:alu_a:R
cpu cpu_s:program_finish_ins   cpu_ins:sub -> cpu_copy_program cpu_s:program_finish_ins_2:R bus_param:alu_a:R

cpu cpu_s:program_finish_ins_2 cpu_ins:add -> cpu cpu_s:program_read_ins program::R cpu_ins:#
cpu cpu_s:program_finish_ins_2 cpu_ins:sub -> cpu cpu_s:program_read_ins program::R cpu_ins:#
# }

# Read label {
# Syntax: label LABEL ;
# LABEL may be any string.
# Labels are actually being ignored within this state. They are only relevant
# when reading e.g. Call / Jmp instructions.
cpu cpu_s:program_read_ins program:label -> cpu cpu_ins:label program::R
cpu cpu_s:program_read_ins cpu_ins:label -> cpu cpu_ins:# program::R
# Expect ";" thereafter
# }

# Read instruction JMP {
# jump to direction left
cpu cpu_s:program_read_ins program:jmpl -> cpu cpu_ins:jmpl cpu_s:jmp_read_label program::R label:#:R
# jump to direction right
cpu cpu_s:program_read_ins program:jmpr -> cpu cpu_ins:jmpr cpu_s:jmp_read_label program::R label:#:R

cpu cpu_s:jmp_read_label program:A -> cpu label:A:R program::R
cpu cpu_s:jmp_read_label program:B -> cpu label:B:R program::R
cpu cpu_s:jmp_read_label program:C -> cpu label:C:R program::R
cpu cpu_s:jmp_read_label program:D -> cpu label:D:R program::R
cpu cpu_s:jmp_read_label program:E -> cpu label:E:R program::R
cpu cpu_s:jmp_read_label program:F -> cpu label:F:R program::R
cpu cpu_s:jmp_read_label program:; -> cpu label:#:L cpu_s:jmp_search

cpu cpu_s:jmp_search program:label -> cpu cpu_s:jmp_match program::R
cpu cpu_ins:jmpl cpu_s:jmp_search -> cpu program::L
cpu cpu_ins:jmpr cpu_s:jmp_search -> cpu program::R

# TODO: in jmp_match, compare tapes label and program.
# TODO: after jmp_read_label, revert label to start.
# TODO: create string.tm for string comparison (label and program) and copy (program to label)
# }
