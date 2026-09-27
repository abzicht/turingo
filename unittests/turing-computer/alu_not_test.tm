include cpu.tm

alu_a:1:L
alu_a:1:L
alu_a:0:L
alu_a:1:L
alu_a:1

cpu_s:term:R
cpu_s:alu_not

main -> cpu

cpu cpu_s:term count:# reg_cond:# -> verify

verify alu_a:0 count:# -> verify count:1 alu_a::R
verify alu_a:0 count:1 -> verify count:2 alu_a::R
verify alu_a:1 count:2 -> verify count:3 alu_a::R
verify alu_a:0 count:3 -> verify count:4 alu_a::R
verify alu_a:0 count:4 -> term
term


