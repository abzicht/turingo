include cpu.tm
include asm.tm

reg_a:1:L
reg_a:1:L
reg_a:1

reg_b:1

/* reg_d stores jump address */
reg_d:1

cpu_s:term:R
cpu cpu_s:term -> term

asm_label(finish)
asm_jmp(reg_d)
asm_brrp(finish)
asm_eq(reg_a, reg_c)
asm_add(reg_b, reg_c)
asm_sub(reg_b, reg_c)

asm_start
term
