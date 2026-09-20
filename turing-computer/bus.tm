# BUS: Move data from one register / RAM tape to another
#
# Enter state "cpu cpu_s:bus_copy" with bus_param holding two tape names
# (copy source and destination).
# Then bus will copy the value from source to destination until an empty cell
# is found in source. Bus will revert the head of both "source" and "destination".
# Bus will exit by removing the current cpu_s state and moving the head of
# cpu_s one to the left.
#
# # Example:
#  State: cpu
#  Tapes:
#   cpu_s: some_state (head)bus_copy
#   bus_param: (head)reg_a reg_b
#   reg_a: (head)1 0 1 0 #
#   reg_b: (head)#
#
#  On return:
#  State: cpu
#  Tapes:
#   cpu_s: (head)some_state #
#   bus_param: (head)# #
#   reg_a: (head)1 0 1 0 #
#   reg_b: (head)1 0 1 0 #

# Entrypoint:
cpu cpu_s:bus_copy -> bus_copy bus_s:copy_from bus_cache:#
# Return:
bus_copy bus_s:copy_finished -> cpu cpu_s:#:L


# Store source in cache {

define macro_bus_copy_from(tape_from) \
    bus_copy bus_s:copy_from bus_param:tape_from tape_from:0 -> bus_copy tape_from::R bus_cache:0:R \
    bus_copy bus_s:copy_from bus_param:tape_from tape_from:1 -> bus_copy tape_from::R bus_cache:1:R \
    bus_copy bus_s:copy_from bus_param:tape_from tape_from:# -> bus_copy_revert bus_s:copy_from_finished tape_from::L bus_cache:#:L

macro_bus_copy_from(reg_a)
macro_bus_copy_from(reg_b)
macro_bus_copy_from(reg_c)
macro_bus_copy_from(alu_a)
macro_bus_copy_from(alu_b)
undef macro_bus_copy_from

    # Read next bus param (destination)
    bus_copy bus_s:copy_from_finished -> bus_copy bus_s:copy_to bus_param:#:R
# }

# Write to destination {

define macro_bus_copy_to(tape_to) \
    bus_copy bus_s:copy_to bus_param:tape_to bus_cache:0 -> bus_copy tape_to:0:R bus_cache::R \
    bus_copy bus_s:copy_to bus_param:tape_to bus_cache:1 -> bus_copy tape_to:1:R bus_cache::R \
    bus_copy bus_s:copy_to bus_param:tape_to bus_cache:# -> bus_copy_revert bus_s:copy_to_finished tape_to:#:L bus_cache::L

macro_bus_copy_to(reg_a)
macro_bus_copy_to(reg_b)
macro_bus_copy_to(reg_c)
macro_bus_copy_to(alu_a)
macro_bus_copy_to(alu_b)

undef macro_bus_copy_to

    # Erase param and finish
    bus_copy bus_s:copy_to_finished -> bus_copy bus_s:copy_finished bus_param:#:L
# }

# Revert: revert cache and current param, then enter bus_copy again. {
define macro_bus_copy_revert(tape_x) \
    bus_copy_revert             bus_param:tape_x -> bus_copy_revert bus_cache::L tape_x::L \
    bus_copy_revert bus_cache:# bus_param:tape_x -> bus_copy bus_cache::R tape_x::R

macro_bus_copy_revert(reg_a)
macro_bus_copy_revert(reg_b)
macro_bus_copy_revert(reg_c)
macro_bus_copy_revert(alu_a)
macro_bus_copy_revert(alu_b)
undef macro_bus_copy_revert
# }
