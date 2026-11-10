include cpu.tm
include asm.tm

/*
 * 7. label reached_0x20
 * 8. reg_a=2, reg_c=8
 * 9. reg_b <- ram[reg_a : reg_a+reg_c]
 * 10. reg_a=0x20
 * 11: reg_b==reg_a ? terminate : jmp 2
 */
asm_label(term)
asm_jmp(reg_a)
asm_ldv2(reg_a, 0, 1)
asm_brrz(term)
asm_cmp(reg_b, reg_a)
asm_ldv8(reg_a, 0, 0, 0, 1, 0, 0, 0, 0)
asm_ldi(reg_a, reg_c, reg_b)
asm_ldv2(reg_a, 0, 1)
asm_ldv3(reg_c, 0, 0, 1)
asm_label(reached_0x20)

/*
 * 4. reg_b == reg_c ? branch to reached_0x20
 * 5. reg_a = b0100
 * 6. jmp(reg_a)
*/
asm_jmp(reg_a)
asm_ldv2(reg_a, 0, 1)
asm_brrz(reached_0x20)
asm_cmp(reg_b, reg_c)

/*
 * 1. reg_a=1, reg_b=0x20, reg_c=0
 * 2. reg_c += reg_a
 * 3. ram(b0100) <- reg_c
*/
asm_sta2(reg_c, 0, 1)
asm_add8(reg_a, reg_c)
asm_ldv1(reg_a, 1)
asm_ldv8(reg_b, 0, 0, 0, 1, 0, 0, 0, 0)
asm_ldv1(reg_c, 0)

cpu_s:return:R
// Entrypoint
asm_start

// Verification
cpu cpu_s:return -> assert
assert count:# reg_a:0 reg_b:0 ram_memory:0 -> assert count:1 reg_a::R reg_b::R ram_memory::R
assert count:1 reg_a:0 reg_b:0 ram_memory:0 -> assert count:2 reg_a::R reg_b::R ram_memory::R
assert count:2 reg_a:0 reg_b:0 ram_memory:0 -> assert count:3 reg_a::R reg_b::R ram_memory::R
assert count:3 reg_a:1 reg_b:1 ram_memory:1 -> assert count:4 reg_a::R reg_b::R ram_memory::R
assert count:4 reg_a:0 reg_b:0 ram_memory:0 -> term
term


