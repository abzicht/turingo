// Central macro for registering same functionality for multiple tapes

define macro_tape_bus_register(tape_x) \
    macro_bus_register_tape(tape_x) \
    macro_bus_copy_n_register_tape(tape_x)
define macro_tape_ram_register(tape_x) \
    macro_program_addsubxor(tape_x) \
    macro_program_not(tape_x) \
    macro_program_ldv(tape_x) \
    macro_program_ldi(tape_x) \
    macro_program_sta(tape_x) \
    macro_program_sti(tape_x) \
    macro_program_jmp(tape_x) \
    macro_store(tape_x)

macro_tape_bus_register(reg_a)
macro_tape_bus_register(reg_b)
macro_tape_bus_register(reg_c)
macro_tape_bus_register(reg_d)
macro_tape_bus_register(reg_pc)
macro_tape_bus_register(reg_sp)
macro_tape_bus_register(pc_stack)
macro_tape_bus_register(alu_a)
macro_tape_bus_register(alu_b)
macro_tape_bus_register(ram_a)
macro_tape_bus_register(ram_addr)
macro_tape_bus_register(ram_memory)
macro_tape_bus_register(jmp_address)
macro_tape_bus_register(bus_n)
macro_tape_bus_register(bus_count)

macro_tape_ram_register(reg_a)
macro_tape_ram_register(reg_b)
macro_tape_ram_register(reg_c)
macro_tape_ram_register(reg_d)
macro_tape_ram_register(reg_pc)
macro_tape_ram_register(reg_sp)
