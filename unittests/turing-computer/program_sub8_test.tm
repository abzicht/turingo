/* Test: Run instruction "add8 reg_b reg_a" on reg_b=01101111, reg_a=1101 and verify
 * that result is reg_a=10000000 (all little-endian).
 */
include cpu.tm

// program: (head) sub8 reg_b reg_a ;
program:;:L
program:reg_a:L
program:reg_b:L
program:sub8

reg_a:1:L
reg_a:0:L
reg_a:1:L
reg_a:1

reg_b:1:L
reg_b:1:L
reg_b:1:L
reg_b:1:L
reg_b:0:L
reg_b:1:L
reg_b:1:L
reg_b:0

cpu_s:return:R
cpu_s:program_read_ins

// Entrypoint
main -> cpu count:#

// Verification
cpu cpu_s:return -> assert_reg_a
assert_reg_a count:# reg_a:1 -> assert_reg_a count:1 reg_a::R
assert_reg_a count:1 reg_a:0 -> assert_reg_a count:2 reg_a::R
assert_reg_a count:2 reg_a:1 -> assert_reg_a count:3 reg_a::R
assert_reg_a count:3 reg_a:0 -> assert_reg_a count:4 reg_a::R
assert_reg_a count:4 reg_a:1 -> assert_reg_a count:5 reg_a::R
assert_reg_a count:5 reg_a:0 -> assert_reg_a count:6 reg_a::R
assert_reg_a count:6 reg_a:0 -> assert_reg_a count:7 reg_a::R
assert_reg_a count:7 reg_a:0 -> term
term


