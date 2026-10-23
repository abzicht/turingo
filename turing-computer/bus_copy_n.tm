/* BUS: Move data from one register / RAM tape to another
 *
 * Enter state "cpu cpu_s:bus_copy_n" with bus_from and bus_to holding each one tape name
 * (copy source and destination) and bus_count holding a binary number.
 * Then bus will copy the value from source to destination and simultaneously
 * decrement bus_count until bus_count is
 * zero.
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
 *   bus_count: (head)1 1 #
 *   reg_a:    (head)1 0 1 0 #
 *   reg_b:    (head)#
 *
 *  On return:
 *  State: cpu
 *  Tapes:
 *   cpu_s: (head)some_state #
 *   bus_from: (head)#
 *   bus_to: (head)#
 *   bus_count: 0
 *   reg_a: (head)1 0 1 0 #
 *   reg_b: (head)1 0 1 #
 */

define macro_bus_copy_n_register_tape(tape) \
  macro_bus_copy_n_from(tape) \
  macro_bus_copy_n_to(tape) \
  macro_bus_copy_n_revert(tape)

// bus_copy_n {

// Entrypoint:
cpu cpu_s:bus_copy_n -> bus_copy_n bus_s:copy_from bus_cache:#
// Return:
bus_copy_n bus_s:copy_finished -> cpu cpu_s:#:L bus_param:#

// Store source in cache {

define macro_bus_copy_n_from(tape_from) \
    bus_copy_n bus_s:copy_from bus_from:tape_from tape_from:0 -> bus_copy_n tape_from::R bus_cache:0:R \
    bus_copy_n bus_s:copy_from bus_from:tape_from tape_from:1 -> bus_copy_n tape_from::R bus_cache:1:R \
    bus_copy_n bus_s:copy_from bus_from:tape_from tape_from:# -> bus_copy_n_revert bus_s:copy_from_finished tape_from::L bus_cache:#:L


// Read next bus param (destination)
    bus_copy_n bus_s:copy_from_finished -> bus_copy_n bus_s:copy_to bus_from:#
// }

// Write to destination {

define macro_bus_copy_n_to(tape_to) \
    bus_copy_n bus_s:copy_to bus_to:tape_to bus_cache:0 -> bus_copy_n tape_to:0:R bus_cache::R \
    bus_copy_n bus_s:copy_to bus_to:tape_to bus_cache:1 -> bus_copy_n tape_to:1:R bus_cache::R \
    bus_copy_n bus_s:copy_to bus_to:tape_to bus_cache:# bus_param:#                -> bus_copy_n_revert bus_s:copy_to_finished tape_to:#:L bus_cache::L
    bus_copy_n bus_s:copy_to bus_to:tape_to bus_cache:# bus_param:no_trailing_null -> bus_copy_n_revert bus_s:copy_to_finished tape_to::L bus_cache::L

// Erase param and finish
    bus_copy_n bus_s:copy_to_finished -> bus_copy_n bus_s:copy_finished bus_to:#
// }

// Revert: revert cache and current param, then enter bus_copy_n again. {
define macro_bus_copy_n_revert(tape_x) \
    bus_copy_n_revert             bus_from:tape_x -> bus_copy_n_revert bus_cache::L tape_x::L \
    bus_copy_n_revert bus_cache:# bus_from:tape_x -> bus_copy_n bus_cache::R tape_x::R \
    bus_copy_n_revert             bus_from:# bus_to:tape_x -> bus_copy_n_revert bus_cache::L tape_x::L \
    bus_copy_n_revert bus_cache:# bus_from:# bus_to:tape_x -> bus_copy_n bus_cache::R tape_x::R
// }
