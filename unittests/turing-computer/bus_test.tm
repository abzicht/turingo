// Test: copy 10101 from reg_a to reg_b via bus.tm
include cpu.tm

reg_a:1:L
reg_a:0:L
reg_a:1:L
reg_a:0:L
reg_a:1

cpu_s:return:R

// Entrypoint
main -> cpu cpu_s:bus_copy bus_from:reg_a bus_to:reg_b

// Copy finished
cpu cpu_s:return -> assert_reg_b

// Test correctness of values
assert_reg_b count:# reg_a:1 reg_b:1 -> assert_reg_b count:1 reg_a::R reg_b::R
assert_reg_b count:1 reg_a:0 reg_b:0 -> assert_reg_b count:2 reg_a::R reg_b::R
assert_reg_b count:2 reg_a:1 reg_b:1 -> assert_reg_b count:3 reg_a::R reg_b::R
assert_reg_b count:3 reg_a:0 reg_b:0 -> assert_reg_b count:4 reg_a::R reg_b::R
assert_reg_b count:4 reg_a:1 reg_b:1 -> assert_reg_b count:5 reg_a::R reg_b::R
assert_reg_b count:5 reg_a:# reg_b:# -> term

// Termination
term
