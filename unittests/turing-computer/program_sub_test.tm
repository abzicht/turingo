/* Test: Run instruction "sub reg_b reg_a" on reg_b=110, reg_a=1101 and verify
 * that result is reg_a=0001 (all little-endian).
 */
include cpu.tm

// Entrypoint
main count:# -> main count:1 cpu_s:return:R program:;:L             reg_a:1:L reg_b:0:L
main count:1 -> main count:2 cpu_s:program_read_ins program:reg_a:L reg_a:0:L reg_b:1:L
main count:2 -> main count:3 program:reg_b:L                        reg_a:1:L reg_b:1
main count:3 -> cpu  count:# program:sub                            reg_a:1

// Verification
cpu cpu_s:return -> assert_reg_a
assert_reg_a count:# reg_a:0 -> assert_reg_a count:1 reg_a::R
assert_reg_a count:1 reg_a:0 -> assert_reg_a count:2 reg_a::R
assert_reg_a count:2 reg_a:0 -> assert_reg_a count:3 reg_a::R
assert_reg_a count:3 reg_a:1 -> term
term
