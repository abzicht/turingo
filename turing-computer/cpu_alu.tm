# Enter state cpu_alu with command in tape cpu_alu_s.
#
# States:
# cpu_alu: When entered, action is performed according to cpu_alu_s.
#          Thereafter, state cpu is entered.
# Tapes:
# cpu_alu_s: Sub state. Defines ALU command

# cpu_alu_finish {
# To be called after any ALU operation finishes.
# "Walks back" all utilized ALU number tapes to starting position, removes state
# information in cpu_alu_s, and enters state cpu.
cpu_alu_finish alu_a:0 -> cpu_alu_finish alu_a::L
cpu_alu_finish alu_a:1 -> cpu_alu_finish alu_a::L
cpu_alu_finish alu_b:0 -> cpu_alu_finish alu_b::L
cpu_alu_finish alu_b:1 -> cpu_alu_finish alu_b::L

cpu_alu_finish alu_a:# alu_b:# -> cpu cpu_alu_s:# alu_a::R alu_b::R
# }


# cpu_alu cpu_alu_s:add {
# Addition: alu_a = alu_a + alu_b
# Exits with state cpu.

cpu_alu cpu_alu_s:add -> cpu_alu_add

cpu_alu_add alu_a:0 alu_b:0 -> cpu_alu_add alu_a:0:R alu_b::R
cpu_alu_add alu_a:# alu_b:0 -> cpu_alu_add alu_a:0:R alu_b::R
cpu_alu_add alu_a:0 alu_b:# -> cpu_alu_add alu_a:0:R alu_b::R

cpu_alu_add alu_a:0 alu_b:1 -> cpu_alu_add alu_a:1:R alu_b::R
cpu_alu_add alu_a:# alu_b:1 -> cpu_alu_add alu_a:1:R alu_b::R

cpu_alu_add alu_a:1 alu_b:0 -> cpu_alu_add alu_a:1:R alu_b::R
cpu_alu_add alu_a:1 alu_b:# -> cpu_alu_add alu_a:1:R alu_b::R

cpu_alu_add alu_a:1 alu_b:1 -> cpu_alu_add_carry alu_a:0:R alu_b::R

cpu_alu_add_carry alu_a:0 alu_b:0 -> cpu_alu_add alu_a:1:R alu_b::R
cpu_alu_add_carry alu_a:0 alu_b:# -> cpu_alu_add alu_a:1:R alu_b::R
cpu_alu_add_carry alu_a:# alu_b:0 -> cpu_alu_add alu_a:1:R alu_b::R

cpu_alu_add_carry alu_a:0 alu_b:1 -> cpu_alu_add_carry alu_a:0:R alu_b::R
cpu_alu_add_carry alu_a:# alu_b:1 -> cpu_alu_add_carry alu_a:0:R alu_b::R

cpu_alu_add_carry alu_a:1 alu_b:0 -> cpu_alu_add_carry alu_a:0:R alu_b::R
cpu_alu_add_carry alu_a:1 alu_b:# -> cpu_alu_add_carry alu_a:0:R alu_b::R

cpu_alu_add_carry alu_a:1 alu_b:1 -> cpu_alu_add_carry alu_a:1:R alu_b::R

cpu_alu_add_carry alu_a:# alu_b:# -> cpu_alu_finish alu_a:1:N alu_b::L
cpu_alu_add       alu_a:# alu_b:# -> cpu_alu_finish alu_a::L alu_b::L

# }
