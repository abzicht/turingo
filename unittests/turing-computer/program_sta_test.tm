/* Test: Run instruction "sta reg_b 01;" with reg_b=110111100 and ram_memory=1010101010 and verify
 * that result is ram_memory=110111100 at ram_addr=01. I.e., the value has been
 * written to ram_memory at address 0b10.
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
program:1:L
program:0:L
program:reg_b:L
program:sta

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


