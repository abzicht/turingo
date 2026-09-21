# Test: copy 10101 from reg_a to reg_b via bus.tm
include bus.tm

#Entrypoint
main -> main2 cpu_s:return:R bus_param:reg_b:L
main2 -> fill_a bus_param:reg_a

fill_a count:# -> fill_a count:1 reg_a:1:L
fill_a count:1 -> fill_a count:2 reg_a:0:L
fill_a count:2 -> fill_a count:3 reg_a:1:L
fill_a count:3 -> fill_a count:4 reg_a:0:L
fill_a count:4 -> fill_a count:5 reg_a:1
fill_a count:5 -> cpu count:# cpu_s:bus_copy

# Copy finished
cpu cpu_s:return -> assert_reg_b

# Test correctness of values
assert_reg_b count:# reg_a:1 reg_b:1 -> assert_reg_b count:1 reg_a::R reg_b::R
assert_reg_b count:1 reg_a:0 reg_b:0 -> assert_reg_b count:2 reg_a::R reg_b::R
assert_reg_b count:2 reg_a:1 reg_b:1 -> assert_reg_b count:3 reg_a::R reg_b::R
assert_reg_b count:3 reg_a:0 reg_b:0 -> assert_reg_b count:4 reg_a::R reg_b::R
assert_reg_b count:4 reg_a:1 reg_b:1 -> assert_reg_b count:5 reg_a::R reg_b::R
assert_reg_b count:5 reg_a:# reg_b:# -> term

# Termination
term
