include cpu.tm

cpu_s:term:R
cpu_s:alu_inc:R
cpu_s:alu_inc:R
cpu_s:alu_inc:R
cpu_s:alu_inc:R
cpu_s:alu_inc:R
cpu_s:alu_inc:R
cpu_s:alu_inc:R
cpu_s:alu_inc:R
cpu_s:alu_inc:R
cpu_s:alu_inc:R
cpu_s:alu_inc

main -> cpu

cpu cpu_s:term -> verify

verify alu_a:1 count:# -> verify count:1 alu_a::R
verify alu_a:1 count:1 -> verify count:2 alu_a::R
verify alu_a:0 count:2 -> verify count:3 alu_a::R
verify alu_a:1 count:3 -> term
term
