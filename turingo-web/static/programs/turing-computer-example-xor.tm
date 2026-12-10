/* Test: Run instruction "xor reg_b reg_a" on reg_b=1001, reg_a=1100 and verify
 * that result is reg_a=0101.
 */
include cpu.tm
include asm.tm

cpu_s:term:R
asm_sti(reg_a, reg_c)
asm_ldv4(reg_c, 0, 1, 0, 0)
asm_xor(reg_b, reg_a)
asm_ldv4(reg_b, 1, 0, 0, 1)
asm_ldv4(reg_a, 1, 1, 0, 0)

asm_start

cpu cpu_s:term -> assert_reg_a count:#

// Verification
assert_reg_a count:# reg_a:0 -> assert_reg_a count:1 reg_a::R
assert_reg_a count:1 reg_a:1 -> assert_reg_a count:2 reg_a::R
assert_reg_a count:2 reg_a:0 -> assert_reg_a count:3 reg_a::R
assert_reg_a count:3 reg_a:1 -> term
term

