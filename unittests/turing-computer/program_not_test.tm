/* Test: Run instruction "not reg_a" on reg_a=1101 and verify
 * that result is reg_a=0010.
 */
include cpu.tm
include asm.tm

cpu_s:term:R
asm_not(reg_a)

asm_ldv4(reg_a, 1, 1, 0, 1)

asm_start

cpu cpu_s:term -> assert_reg_a count:#

// Verification
assert_reg_a count:# reg_a:0 -> assert_reg_a count:1 reg_a::R
assert_reg_a count:1 reg_a:0 -> assert_reg_a count:2 reg_a::R
assert_reg_a count:2 reg_a:1 -> assert_reg_a count:3 reg_a::R
assert_reg_a count:3 reg_a:0 -> term
term

