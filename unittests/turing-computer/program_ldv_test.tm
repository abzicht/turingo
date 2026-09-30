/* Test: Run instruction "ldv reg_b 1100101;" on reg_b=110 and verify
 * that result is reg_b=1100101. I.e., the value has been loaded to reg_b.
 */
include cpu.tm

program:;:L
program:1:L
program:0:L
program:1:L
program:0:L
program:0:L
program:1:L
program:1:L
program:reg_b:L
program:ldv

reg_b:0:L
reg_b:1:L
reg_b:0

cpu_s:return:R
cpu_s:program_read_ins

// Entrypoint
main -> cpu count:#

// Verification
cpu cpu_s:return -> assert_reg_b
assert_reg_b count:# reg_b:1 -> assert_reg_b count:1 reg_b::R
assert_reg_b count:1 reg_b:1 -> assert_reg_b count:2 reg_b::R
assert_reg_b count:2 reg_b:0 -> assert_reg_b count:3 reg_b::R
assert_reg_b count:3 reg_b:0 -> assert_reg_b count:4 reg_b::R
assert_reg_b count:4 reg_b:1 -> assert_reg_b count:5 reg_b::R
assert_reg_b count:5 reg_b:0 -> assert_reg_b count:6 reg_b::R
assert_reg_b count:6 reg_b:1 -> term
term

