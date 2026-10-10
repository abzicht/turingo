/* Test: Run instruction "sti reg_b reg_a;" with reg_a=01, reg_b=110111100, and
 * ram_memory=1010101010 and verify that result is ram_addr=01 and ram_memory=110111100 at
 * given ram_addr. I.e., the value of reg_b has been written to ram_memory at address stored in reg_a.
 */
include cpu.tm

ram_memory:0:L
ram_memory:1:L
ram_memory:0:L
ram_memory:1:L
ram_memory:0:L
ram_memory:1:L
ram_memory:0:L
ram_memory:1:L
ram_memory:0:L
ram_memory:1

program:;:L
program:reg_a:L
program:reg_b:L
program:sti

reg_a:1:L
reg_a:0

reg_b:0:L
reg_b:0:L
reg_b:1:L
reg_b:1:L
reg_b:1:L
reg_b:1:L
reg_b:0:L
reg_b:1:L
reg_b:1

cpu_s:return:R
cpu_s:program_read_ins

// Entrypoint
main -> cpu count:#

// Verification
cpu cpu_s:return -> assert_ram
assert_ram count:# ram_addr:0 ram_memory:1 -> assert_ram count:1 ram_addr::R ram_memory::R
assert_ram count:1 ram_addr:1 ram_memory:1 -> assert_ram count:2 ram_addr::R ram_memory::R
assert_ram count:2 ram_addr:# ram_memory:0 -> assert_ram count:3 ram_memory::R
assert_ram count:3            ram_memory:1 -> assert_ram count:4 ram_memory::R
assert_ram count:4            ram_memory:1 -> assert_ram count:5 ram_memory::R
assert_ram count:5            ram_memory:1 -> assert_ram count:6 ram_memory::R
assert_ram count:6            ram_memory:1 -> assert_ram count:7 ram_memory::R
assert_ram count:7            ram_memory:0 -> assert_ram count:8 ram_memory::R
assert_ram count:8            ram_memory:0 -> term
term



