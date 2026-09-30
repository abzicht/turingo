// Central macro for registering same functionality for multiple tapes

define macro_tape_register(tape_x) macro_bus_register_tape(tape_x)

macro_tape_register(reg_a)
macro_tape_register(reg_b)
macro_tape_register(reg_c)
macro_tape_register(reg_pc)
macro_tape_register(alu_a)
macro_tape_register(alu_b)
macro_tape_register(ram_a)
macro_tape_register(ram_addr)
macro_tape_register(ram_memory)
