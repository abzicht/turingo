/* States:
 * cpu: main state. Nearly everything else is a sub state
 * Tapes:
 * cpu_s: Primary sub state. Tape records current CPU state
 * cpu_ins: Current instruction
 */

include bus.tm
include tapes.tm
include program.tm
include ram.tm
include cpu_register.tm
include alu.tm
include jmp.tm
include str.tm
include str_hex.tm


/* instruction TODO:
 * see LC-3
 * program ins cmp compare
 * instruction load ld / set st for writing to ram
 * ldv(?) load value for setting value from program tape to register
 * alu not, alu xor.
 * program counter: similar to ram_addr, but for program tape (may also use
 * inc for normal use cases).

 TODO: term: RegisterBreakpoint: on automatic execution, checks on each cycle, if state is in breakpoint
 state
 TODO: recursion limit for macros
 */


/*
cpu_pc_inc: increment value of reg_pc and return to cpu, moving cpu_s one to
the left
*/
reg_pc:1

// {
cpu_pc_inc reg_pc:0 -> cpu_pc_revert     reg_pc:1
cpu_pc_inc reg_pc:# -> cpu_pc_inc_finish reg_pc:0:R
cpu_pc_inc reg_pc:1 -> cpu_pc_inc_carry  reg_pc:0:R

cpu_pc_inc_carry reg_pc:0 -> cpu_pc_revert     reg_pc:1
cpu_pc_inc_carry reg_pc:# -> cpu_pc_inc_finish reg_pc:1:R
cpu_pc_inc_carry reg_pc:1 -> cpu_pc_inc_carry  reg_pc:0:R

cpu_pc_inc_finish -> cpu_pc_revert reg_pc:#:L

cpu_pc_revert reg_pc:0 -> cpu_pc_revert reg_pc::L
cpu_pc_revert reg_pc:1 -> cpu_pc_revert reg_pc::L
cpu_pc_revert reg_pc:# -> cpu cpu_s:#:L reg_pc::R
// }

/*
cpu_pc_dec: decrement value of reg_pc and return to cpu, moving cpu_s one to
the left
*/

// {
cpu_pc_dec reg_pc:1 -> cpu_pc_dec_finish reg_pc:0:R
cpu_pc_dec reg_pc:# -> cpu_pc_revert reg_pc::L
cpu_pc_dec reg_pc:0 -> cpu_pc_dec  reg_pc:1:R

cpu_pc_dec_finish reg_pc:0 -> cpu_pc_revert
cpu_pc_dec_finish reg_pc:1 -> cpu_pc_revert
cpu_pc_dec_finish reg_pc:# -> cpu_pc_dec_finish2 reg_pc::L
cpu_pc_dec_finish2 reg_pc:0 -> cpu_pc_dec_finish2 reg_pc:#:L
cpu_pc_dec_finish2 reg_pc:# -> cpu_pc_dec_finish3 reg_pc::R
cpu_pc_dec_finish3 -> cpu cpu_s:#:L reg_pc:0
cpu_pc_dec_finish2 reg_pc:1 -> cpu_pc_revert
// }
