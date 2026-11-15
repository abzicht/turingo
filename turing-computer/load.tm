cpu cpu_s:ldv -> load_ldv_start
load_ldv_finished -> cpu cpu_s:#:L load_to:#

/*
 * ldv { Loads a binary value from program tape to a given register specified
 * by load_to.
 * Stops at  ";" in program tape and adds terminating "#" to register.
 * Reverts to start value in register by marking that one.
 */
define macro_load_ldv_reg(register) \
    load_ldv_start load_to:register program:0 -> load_ldv program::R register:start_0:R \
    load_ldv_start load_to:register program:1 -> load_ldv program::R register:start_1:R \
    load_ldv_start load_to:register program:; -> load_ldv_finished program::L register:#:N \
    load_ldv load_to:register program:1 -> load_ldv program::R register:1:R \
    load_ldv load_to:register program:0 -> load_ldv program::R register:0:R \
    load_ldv load_to:register program:; -> load_ldv_revert program::L register:#:L \
    load_ldv_revert load_to:register                  -> load_ldv_revert register::L \
    load_ldv_revert load_to:register register:start_0 -> load_ldv_finished register:0 \
    load_ldv_revert load_to:register register:start_1 -> load_ldv_finished register:1

/* } */

cpu cpu_s:ldi -> load_ldi count:# cpu_s:load_ldi_cpy_ram_a_finished:R
/*
 * LDI { Load indirect
 * Syntax in program tape: reg_ram_addr reg_length reg_dst;
 * Loads binary "reg_length" bits from RAM to reg_dst.
 * Steps:
 *   1. copy from program to ram_a, move program to R
 *   2. copy from program to bus_n, move program to R
 *   3. bus_copy_n from ram_memory to register specified by program
*/

define macro_load_ldi_reg(register) \
    load_ldi program:register count:# -> cpu cpu_s:bus_copy bus_from:register bus_to:ram_a program::R \
    load_ldi program:register count:2 -> cpu cpu_s:bus_copy bus_from:register bus_to:bus_n program::R \
    load_ldi program:register count:3 -> cpu cpu_s:bus_copy_n bus_from:ram_memory bus_to:register

cpu cpu_s:load_ldi_cpy_ram_a_finished -> load_ldi count:1 cpu_s:load_ldi_ram_finished:R
load_ldi count:1 -> cpu cpu_s:ram_goto
cpu cpu_s:load_ldi_ram_finished -> load_ldi count:2 cpu_s:load_ldi_cpy_length_finished:R
cpu cpu_s:load_ldi_cpy_length_finished -> load_ldi count:3 cpu_s:load_ldi_cpy_reg_finished:R
cpu cpu_s:load_ldi_cpy_reg_finished -> cpu cpu_s:#:L count:#

/* } */
