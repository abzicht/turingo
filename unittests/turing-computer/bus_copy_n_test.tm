// Test: copy 3 bits of 10101 from reg_a to reg_c via bus_copy_n.tm
include cpu.tm

reg_a:1:L
reg_a:0:L
reg_a:1:L
reg_a:0:L
reg_a:1

reg_b:1:L
reg_b:1

cpu_s:return:R
cpu_s:test_bus_copy_n:R

// Entrypoint
main -> cpu cpu_s:bus_copy bus_from:reg_b bus_to:bus_n
cpu cpu_s:test_bus_copy_n -> cpu cpu_s:bus_copy_n bus_from:reg_a bus_to:reg_c

// Copy finished
cpu cpu_s:return -> assert_reg_c

// Test correctness of values
assert_reg_c count:# reg_a:1 reg_c:1 -> assert_reg_c count:1 reg_a::R reg_c::R
assert_reg_c count:1 reg_a:0 reg_c:0 -> assert_reg_c count:2 reg_a::R reg_c::R
assert_reg_c count:2 reg_a:1 reg_c:1 -> assert_reg_c count:3 reg_a::R reg_c::R
assert_reg_c count:3 reg_a:0 reg_c:# -> assert_reg_c count:4 reg_a::R reg_c::R
assert_reg_c count:4 reg_a:1 reg_c:# -> assert_reg_c count:5 reg_a::R reg_c::R
assert_reg_c count:5 reg_a:# reg_c:# -> term

// Termination
term

