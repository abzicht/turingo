/*
 * Program counter updates in reg_pc.
 * Program counter should be incremented (decremented) whenever a ";" is
 * stepped over to the right (left) in the program tape.
 */

// Initial program counter is 0
reg_pc:0


cpu_pc_inc_finish -> cpu_pc_revert reg_pc:#:L

cpu_pc_revert reg_pc:0 -> cpu_pc_revert reg_pc::L
cpu_pc_revert reg_pc:1 -> cpu_pc_revert reg_pc::L
cpu_pc_revert reg_pc:# -> cpu cpu_s:#:L reg_pc::R

/*
 * cpu_pc_inc: increment value of reg_pc and return to cpu, moving cpu_s one to
 * the left
 */

// {
cpu_pc_inc reg_pc:0 -> cpu_pc_revert     reg_pc:1
cpu_pc_inc reg_pc:# -> cpu_pc_inc_finish reg_pc:0:R
cpu_pc_inc reg_pc:1 -> cpu_pc_inc_carry  reg_pc:0:R

cpu_pc_inc_carry reg_pc:0 -> cpu_pc_revert     reg_pc:1
cpu_pc_inc_carry reg_pc:# -> cpu_pc_inc_finish reg_pc:1:R
cpu_pc_inc_carry reg_pc:1 -> cpu_pc_inc_carry  reg_pc:0:R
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
