/* Test: Run instructions "add reg_b reg_c" and "add reg_a reg_c" on reg_a=11,
 * reg_b=1101, and reg_c=1111. Expects correct results in reg_b and reg_a,
 * indicating that values from reg_b did not "leak" to reg_a. Leakage may
 * occur, if previous values in alu_a tape is not cleared correctly.
 */
include cpu.tm

// program: (head) add reg_b reg_a ;
program:;:L
program:reg_a:L
program:reg_c:L
program:add:L
program:;:L
program:reg_b:L
program:reg_c:L
program:add

reg_a:1:L
reg_a:1

reg_b:1:L
reg_b:0:L
reg_b:1:L
reg_b:1

reg_c:1:L
reg_c:1:L
reg_c:1:L
reg_c:1

cpu_s:return:R
cpu_s:program_read_ins

// Entrypoint
main -> cpu count:#

// Verification
cpu cpu_s:return -> assert_reg_a
assert_reg_a count:# reg_a:0 reg_b:0 -> assert_reg_a count:1 reg_a::R reg_b::R
assert_reg_a count:1 reg_a:1 reg_b:1 -> assert_reg_a count:2 reg_a::R reg_b::R
assert_reg_a count:2 reg_a:0 reg_b:0 -> assert_reg_a count:3 reg_a::R reg_b::R
assert_reg_a count:3 reg_a:0 reg_b:1 -> assert_reg_a count:4 reg_a::R reg_b::R
assert_reg_a count:4 reg_a:1 reg_b:1 -> assert_reg_a count:5 reg_a::R reg_b::R
assert_reg_a count:5 reg_a:# reg_b:# -> term
term

