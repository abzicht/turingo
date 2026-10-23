/* RAM: a big chunk of memory. Unit: bit! I.e., each bit has an address.
 * This file holds operations for moving, modifying, and reading RAM.
 */

// ram_goto: absolute address is present in tape ram_a and requires conversion to relative offset using current ram address.
cpu cpu_s:ram_goto -> ram_cmp_addr count:# cpu_s:ram_copy_a_finished:R
// Return:
ram_finished -> cpu cpu_s:#:L

/* ram_goto
 * Moves ram_memory tape until address (ram_addr) matches ram_a.
 * Entered with "ram_cmp_addr count:#".
 * Returns to state "ram_finished".
 * {
 */
// copy ram_a to alu_b and ram_addr to alu_a
ram_cmp_addr count:# -> cpu cpu_s:bus_copy bus_from:ram_a bus_to:alu_b
cpu cpu_s:ram_copy_a_finished -> ram_cmp_addr count:1 cpu_s:ram_copy_addr_finished:R
ram_cmp_addr count:1 -> cpu cpu_s:bus_copy bus_from:ram_addr bus_to:alu_a
cpu cpu_s:ram_copy_addr_finished -> ram_cmp_addr count:2
// cmp alu_a, alu_b
ram_cmp_addr count:2 -> ram_cmp_addr count:3 cpu_s:ram_cmp_finished:R
ram_cmp_addr count:3 -> cpu cpu_s:alu_cmp
cpu cpu_s:ram_cmp_finished -> ram_cmp_addr count:4
// if equal, we are at the correct address
ram_cmp_addr count:4 reg_cond:#  -> ram_apply_addr ram_dir:# count:# reg_cond:# cpu_s:ram_copy_addr_back_finished:R
// else, we must move to a given direction based on the cmp result
ram_cmp_addr count:4 reg_cond:1  -> ram_search ram_dir:left  count:# reg_cond:#
ram_cmp_addr count:4 reg_cond:-1 -> ram_search ram_dir:right count:# reg_cond:#

ram_apply_addr -> cpu cpu_s:bus_copy bus_from:alu_a bus_to:ram_addr
cpu cpu_s:ram_copy_addr_back_finished -> ram_finished

ram_search count:# -> ram_search count:1 cpu_s:ram_incdec_finished:R
// move left and increment addr
ram_search count:1 ram_dir:right -> cpu cpu_s:alu_inc ram_memory::R
// move right and decrement addr
ram_search count:1 ram_dir:left -> cpu cpu_s:alu_dec ram_memory::L
// afterwards, compare ram_a and ram_addr again
cpu cpu_s:ram_incdec_finished -> ram_cmp_addr count:2

/* } */
