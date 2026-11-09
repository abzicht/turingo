/* Test: Run instruction "ldi reg_b reg_c reg_a;" on reg_b=1, reg_c=11 and verify
 * that result is reg_a=110. I.e., the value 110 has been loaded from ram
 * address 1 to reg_a.
 */
include cpu.tm
include asm.tm

ram_memory:1:L
ram_memory:1:L
ram_memory:1:L
ram_memory:0:L
ram_memory:1:L
ram_memory:1:L
ram_memory:1

reg_b:1

reg_c:1:L
reg_c:1

asm_ldi(reg_b, reg_c, reg_a)


cpu_s:return:R
// Entrypoint
asm_start

// Verification
cpu cpu_s:return -> assert_reg_a
assert_reg_a count:# reg_a:1 -> assert_reg_a count:1 reg_a::R
assert_reg_a count:1 reg_a:1 -> assert_reg_a count:2 reg_a::R
assert_reg_a count:2 reg_a:0 -> assert_reg_a count:3 reg_a::R
assert_reg_a count:3 reg_a:# -> term
term


