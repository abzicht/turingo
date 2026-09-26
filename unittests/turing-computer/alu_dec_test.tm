include cpu.tm

alu_a:1:L
alu_a:1:L
alu_a:0:L
alu_a:1:L
alu_a:0:L
alu_a:1:L
alu_a:0

cpu_s:term:R
cpu_s:alu_dec:R
cpu_s:alu_dec:R
cpu_s:alu_dec:R
cpu_s:alu_dec:R
cpu_s:alu_dec:R
cpu_s:alu_dec:R
cpu_s:alu_dec:R
cpu_s:alu_dec:R
cpu_s:alu_dec:R
cpu_s:alu_dec:R
cpu_s:alu_dec

main -> cpu

cpu cpu_s:term -> verify

verify alu_a:1 count:# -> verify count:1 alu_a::R
verify alu_a:1 count:1 -> verify count:2 alu_a::R
verify alu_a:1 count:2 -> verify count:3 alu_a::R
verify alu_a:1 count:3 -> verify count:4 alu_a::R
verify alu_a:1 count:4 -> verify count:5 alu_a::R
verify alu_a:0 count:5 -> verify count:6 alu_a::R
verify alu_a:1 count:6 -> term
term
