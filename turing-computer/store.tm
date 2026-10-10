/*
 * sta: stores a binary value (RAM address) from program tape to ram_a, then
 * moves ram_addr to that address (ram_a) and copies data from the given tape
 * (store_from) to ram_memory.
 * {
 */

cpu cpu_s:sta -> store_sta_start

// Copy address to ram_a
store_sta_start program:0 -> store_sta program::R ram_a:start_0:R
store_sta_start program:1 -> store_sta program::R ram_a:start_1:R
store_sta       program:1 -> store_sta program::R ram_a:1:R
store_sta       program:0 -> store_sta program::R ram_a:0:R
store_sta       program:; -> store_sta_revert program::L ram_a:#:L cpu_s:store_ram_goto_finished:R
/* Then revert ram_a and, when finished, run ram_goto
 * (moving ram_memory to the given address). */
store_sta_revert -> store_sta_revert ram_a::L
store_sta_revert ram_a:start_0 -> cpu ram_a:0 cpu_s:ram_goto
store_sta_revert ram_a:start_1 -> cpu ram_a:1 cpu_s:ram_goto

/* } */

/*
 * sti: stores a binary value (RAM address) from register defined in "store_addr" to ram_a, then
 * moves ram_addr to that address (ram_a) and copies data from the given tape
 * (store_from) to ram_memory.
 * {
 */
cpu cpu_s:sti -> store_sti_addr cpu_s:store_sti_addr_copy_finished:R

define macro_store_sti(register) \
    store_sti_addr store_addr:register -> cpu cpu_s:bus_copy bus_from:register bus_to:ram_a

cpu cpu_s:store_sti_addr_copy_finished -> store_sti_val cpu_s:store_ram_goto_finished:R
store_sti_val -> cpu cpu_s:ram_goto
/* } */

/* Macro used by both sti and sta to copy value from register to RAM
 * Also registers tape for macro_store_sti to copy RAM addresses from given
 * tape
 */
define macro_store(register) \
    cpu cpu_s:store_ram_goto_finished store_from:register -> cpu cpu_s:bus_copy bus_from:register bus_to:ram_memory bus_param:no_trailing_null store_from:# \
    macro_store_sti(register)

