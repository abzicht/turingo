# Tapes:
# program: Instructions, separated by placeholder ";"
# Entrypoint: cpu cpu_s:program_read_ins.
# In case of program having an empty cell, revert to the previous state in
# cpu_s. This is supposed to terminate the program
cpu cpu_s:program_read_ins cpu_ins:# program:# -> cpu cpu_s::L

# Skip ";" if no instruction is currently set
cpu cpu_s:program_read_ins cpu_ins:# program:; -> cpu program::R

# Generic helper: Store program_finish_ins in cpu_s and move tape head to the right
cpu cpu_s:program_exec_ins -> cpu_exec_ins cpu_s:program_finish_ins:R

# Read instruction ADD/SUB {
# Syntax: "add b a ;" = "a <- b + a"
#         "sub b a ;" = "a <- a - b"
cpu cpu_s:program_read_ins program:add       -> cpu cpu_ins:add cpu_s:program_read_alu_b program::R
cpu cpu_s:program_read_ins program:sub       -> cpu cpu_ins:sub cpu_s:program_read_alu_b program::R

# Generic copy fragments for copying to ALU (FROM param must already be set in bus_param)
cpu_copy_alu_b -> cpu cpu_s:bus_copy bus_param:alu_b:L
cpu_copy_alu_a -> cpu cpu_s:bus_copy bus_param:alu_a:L

define macro_program_addsub(tape) \
    cpu cpu_s:program_read_alu_b program:tape -> cpu_copy_alu_b cpu_s:program_read_alu_a:R bus_param:tape:R program::R \
    cpu cpu_s:program_read_alu_a program:tape -> cpu_copy_alu_a cpu_s:program_exec_ins:R bus_param:tape:R \
    cpu_copy_program             program:tape -> cpu cpu_s:bus_copy bus_param:tape:L

macro_program_addsub(reg_a)
macro_program_addsub(reg_b)
macro_program_addsub(reg_c)
undef macro_program_addsub

cpu_exec_ins cpu_ins:add -> cpu cpu_s:alu_add
cpu_exec_ins cpu_ins:sub -> cpu cpu_s:alu_sub

cpu cpu_s:program_finish_ins   cpu_ins:add -> cpu_copy_program cpu_s:program_finish_ins_2:R bus_param:alu_a:R
cpu cpu_s:program_finish_ins   cpu_ins:sub -> cpu_copy_program cpu_s:program_finish_ins_2:R bus_param:alu_a:R

cpu cpu_s:program_finish_ins_2 cpu_ins:add -> cpu cpu_s:program_read_ins program::R cpu_ins:#
cpu cpu_s:program_finish_ins_2 cpu_ins:sub -> cpu cpu_s:program_read_ins program::R cpu_ins:#
# }

# Read instruction EQ {
# Syntax: "eq b a ;" = "reg_cond <- (a == b) ? 1 : 0"
cpu cpu_s:program_read_ins program:eq -> cpu cpu_ins:eq cpu_s:program_read_alu_b program::R

cpu_exec_ins cpu_ins:eq -> cpu cpu_s:alu_eq

cpu cpu_s:program_finish_ins   cpu_ins:eq -> cpu cpu_s:program_read_ins program::R cpu_ins:#
# }

# Read instruction BRlz/BRrz/BRlp/BRrp {
# Branch left or right (similar to jmp) depending on current value of reg_cond
# (z: zero(=#), p: positive(=1)).
define macro_cpu_branch_entry(branch_ins, cond_val, cpu_ins_val) \
    cpu cpu_s:program_read_ins program:branch_ins reg_cond:cond_val -> cpu cpu_ins:cpu_ins_val cpu_s:jmp_read_label program::R \
    cpu cpu_s:program_read_ins program:branch_ins                   -> cpu reg_cond:# cpu_ins:skip_label program::R
macro_cpu_branch_entry(brlp, 1, jmpl)
macro_cpu_branch_entry(brrp, 1, jmpr)
macro_cpu_branch_entry(brlz, #, jmpl)
macro_cpu_branch_entry(brrz, #, jmpr)
undef macro_cpu_branch_entry
# }

# Read label {
# Syntax: label LABEL ;
# LABEL may be any string.
# Labels are actually being ignored within this state. They are only relevant
# when reading e.g. Call / Jmp instructions.
# For Call / Jmp to work, dedicated transitions must be defined for all labels.
cpu cpu_s:program_read_ins program:label -> cpu cpu_ins:skip_label program::R
# skip the label value
cpu cpu_s:program_read_ins cpu_ins:skip_label -> cpu cpu_ins:# program::R
# Expect ";" thereafter
# }

# Read instruction JMP {
# jump to direction left
cpu cpu_s:program_read_ins program:jmpl -> cpu cpu_ins:jmpl cpu_s:jmp_read_label program::R
# jump to direction right
cpu cpu_s:program_read_ins program:jmpr -> cpu cpu_ins:jmpr cpu_s:jmp_read_label program::R
# }
