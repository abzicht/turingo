/*
 * sti: stores a binary value (RAM address) from program tape to ram_a, then
 * moves ram_addr to that address (ram_a) and copies data from the given tape
 * (store_from) to ram_memory.
 */

cpu cpu_s:sti -> store_sti_start

// Copy address to ram_a
store_sti_start program:0 -> store_sti program::R ram_a:start_0:R
store_sti_start program:1 -> store_sti program::R ram_a:start_1:R
store_sti       program:1 -> store_sti program::R ram_a:1:R
store_sti       program:0 -> store_sti program::R ram_a:0:R
store_sti       program:; -> store_sti_revert program::L ram_a:#:L cpu_s:store_ram_goto_finished:R
/* Then revert ram_a and, when finished, run ram_goto
 * (moving ram_memory to the given address). */
store_sti_revert -> store_sti_revert ram_a::L
store_sti_revert ram_a:start_0 -> cpu ram_a:0 cpu_s:ram_goto
store_sti_revert ram_a:start_1 -> cpu ram_a:1 cpu_s:ram_goto

define macro_store_sti_reg(register) \
    cpu cpu_s:store_ram_goto_finished store_from:register -> cpu cpu_s:bus_copy bus_from:register bus_to:ram_memory bus_param:no_trailing_null store_from:#
