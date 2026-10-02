cpu cpu_s:ldv -> load_ldv_start
load_ldv_finished -> cpu cpu_s:#:L load_to:#

/*
 * ldv: Loads a binary value from program tape to a given register.
 * Stops at  ";" in program tape. Reverts to start value in register by marking that one.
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

/* TODO
 * LDI: Load indirect
 * LDI TAPE, NUMBER OF BYTES, ADDRESS
*/
