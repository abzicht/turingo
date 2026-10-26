/* BUS: Move data from one register / RAM tape to another
 *
 * Enter state "cpu cpu_s:bus_copy_n" with bus_from and bus_to holding each one tape name
 * (copy source and destination) and bus_n holding a binary number.
 * Then bus will copy (bus_n) bits from source to destination.
 * Bus will revert the head of both "source" and "destination".
 * Bus will exit by removing the current cpu_s state and moving the head of
 * cpu_s one to the left.
 *
 * Example:
 *  State: cpu
 *  Tapes:
 *   cpu_s: some_state (head)bus_copy
 *   bus_from: (head)reg_a
 *   bus_to:   (head)reg_b
 *   bus_n: (head)1 1 #
 *   reg_a:    (head)1 0 1 0 #
 *   reg_b:    (head)#
 *
 *  On return:
 *  State: cpu
 *  Tapes:
 *   cpu_s: (head)some_state #
 *   bus_from: (head)#
 *   bus_to: (head)#
 *   bus_n: (head)1 1 #
 *   reg_a: (head)1 0 1 0 #
 *   reg_b: (head)1 0 1 #
 */

define macro_bus_copy_n_register_tape(tape) \
  macro_bus_copy_n_fromto(tape) \
  macro_bus_copy_n_revert(tape)

// bus_copy_n {

// Return:
bus_copy_n bus_s:copy_finished -> cpu cpu_s:#:L bus_from:# bus_to:# bus_param:#

// Entrypoint:
// First, copy bus_n to bus_count
cpu cpu_s:bus_copy_n -> bus_copy_n_reset_count cpu_s:bus_copy_n_from:R bus_from::R bus_to::R bus_param::R
bus_copy_n_reset_count -> cpu cpu_s:bus_copy bus_from:bus_n bus_to:bus_count
// bus_count now holds value of bus_n
cpu cpu_s:bus_copy_n_from -> bus_copy_n bus_s:copy_from bus_from:#:L bus_to:#:L bus_param::L

/* copy bits and update counter */
define macro_bus_copy_n_fromto(tape) \
    bus_copy_n bus_s:copy_from bus_from:tape    tape:0 -> bus_copy_n_count tape::R bus_cache:bus_copy_0:R \
    bus_copy_n bus_s:copy_from bus_from:tape    tape:1 -> bus_copy_n_count tape::R bus_cache:bus_copy_1:R \
    bus_copy_n bus_s:copy_from bus_from:tape    tape:# -> bus_copy_n_count tape::R bus_cache:bus_copy_#:R \
    bus_copy_n bus_s:copy_to   bus_to:tape bus_cache:# -> bus_copy_n_revert bus_cache::L tape::L \
    bus_copy_n bus_s:copy_to   bus_to:tape bus_cache:bus_copy_0 -> bus_copy_n bus_cache::R tape:0:R \
    bus_copy_n bus_s:copy_to   bus_to:tape bus_cache:bus_copy_1 -> bus_copy_n bus_cache::R tape:1:R \
    bus_copy_n bus_s:copy_to   bus_to:tape bus_cache:bus_copy_# -> bus_copy_n bus_cache::R tape:#:R \
    /* counter is zero, go to next step (copy to) */ \
    bus_copy_n_count bus_count:# bus_from:tape -> bus_copy_n_revert bus_cache:#:L tape::L
/* revert bus_cache and tape, then go to respective next step */
define macro_bus_copy_n_revert(tape) \
    bus_copy_n_revert bus_s:copy_from bus_from:tape bus_cache:# -> bus_copy_n bus_s:copy_to bus_cache::R tape::R bus_from:#:R \
    bus_copy_n_revert bus_s:copy_from bus_from:tape bus_cache:bus_copy_0 -> bus_copy_n_revert tape::L bus_cache::L \
    bus_copy_n_revert bus_s:copy_from bus_from:tape bus_cache:bus_copy_1 -> bus_copy_n_revert tape::L bus_cache::L \
    bus_copy_n_revert bus_s:copy_from bus_from:tape bus_cache:bus_copy_# -> bus_copy_n_revert tape::L bus_cache::L \
    bus_copy_n_revert bus_s:copy_to bus_to:tape bus_cache:# -> bus_copy_n bus_cache::R tape::R bus_to:# bus_s:copy_finished \
    bus_copy_n_revert bus_s:copy_to bus_to:tape bus_cache:bus_copy_0 -> bus_copy_n_revert tape::L bus_cache:#:L \
    bus_copy_n_revert bus_s:copy_to bus_to:tape bus_cache:bus_copy_1 -> bus_copy_n_revert tape::L bus_cache:#:L \
    bus_copy_n_revert bus_s:copy_to bus_to:tape bus_cache:bus_copy_# -> bus_copy_n_revert tape::L bus_cache:#:L

/* counter is not zero, decrement it */
bus_copy_n_count -> bus_copy_n_dec_count

bus_copy_n_dec_count bus_count:1 -> bus_copy_n_dec_count_finish bus_count:0:R
bus_copy_n_dec_count bus_count:# -> bus_copy_n_dec_count_revert bus_count::L
bus_copy_n_dec_count bus_count:0 -> bus_copy_n_dec_count bus_count:1:R

bus_copy_n_dec_count_finish bus_count:0 -> bus_copy_n_dec_count_revert bus_count:#
bus_copy_n_dec_count_finish bus_count:1 -> bus_copy_n_dec_count_revert
bus_copy_n_dec_count_finish bus_count:# -> bus_copy_n_dec_count_finish2 bus_count::L
bus_copy_n_dec_count_finish2 bus_count:0 -> bus_copy_n_dec_count_finish2 bus_count:#:L
bus_copy_n_dec_count_finish2 bus_count:# -> bus_copy_n_count bus_count::R
bus_copy_n_dec_count_finish2 bus_count:1 -> bus_copy_n_dec_count_revert

bus_copy_n_dec_count_revert bus_count:0 -> bus_copy_n_dec_count_revert bus_count::L
bus_copy_n_dec_count_revert bus_count:1 -> bus_copy_n_dec_count_revert bus_count::L
bus_copy_n_dec_count_revert bus_count:# -> bus_copy_n bus_count::R
