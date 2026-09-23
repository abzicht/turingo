include cpu.tm


alu_a:1:L
alu_a:0:L
alu_a:0:L
alu_a:1:L
alu_a:1:L
alu_a:1:L
alu_a:1

alu_b:1:L
alu_b:0:L
alu_b:0:L
alu_b:1:L
alu_b:1:L
alu_b:0

cpu_s:term:R
cpu_s:alu_cmp

main -> cpu

cpu cpu_s:term reg_cond:1 -> term
term
