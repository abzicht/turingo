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
    # reg_a {
    bus_copy bus_s:copy_from bus_param:reg_a reg_a:0 -> bus_copy reg_a::R bus_cache:0:R
    bus_copy bus_s:copy_from bus_param:reg_a reg_a:1 -> bus_copy reg_a::R bus_cache:1:R
    # Revert cache and reg_a, then enter bus_s:copy_to
    bus_copy bus_s:copy_from bus_param:reg_a reg_a:# -> bus_copy_revert bus_s:copy_from_finished reg_a::L bus_cache:#:L
    # }
    # reg_b {
    bus_copy bus_s:copy_from bus_param:reg_b reg_b:0 -> bus_copy reg_b::R bus_cache:0:R
    bus_copy bus_s:copy_from bus_param:reg_b reg_b:1 -> bus_copy reg_b::R bus_cache:1:R
    # Revert cache and reg_b, then enter bus_s:copy_to
    bus_copy bus_s:copy_from bus_param:reg_b reg_b:# -> bus_copy_revert bus_s:copy_from_finished reg_b::L bus_cache:#:L
    # }
    # alu_a {
    bus_copy bus_s:copy_from bus_param:alu_a alu_a:0 -> bus_copy alu_a::R bus_cache:0:R
    bus_copy bus_s:copy_from bus_param:alu_a alu_a:1 -> bus_copy alu_a::R bus_cache:1:R
    # Revert cache and alu_a, then enter bus_s:copy_to
    bus_copy bus_s:copy_from bus_param:alu_a alu_a:# -> bus_copy_revert bus_s:copy_from_finished alu_a::L bus_cache:#:L
    # }
    # alu_b {
    bus_copy bus_s:copy_from bus_param:alu_b alu_b:0 -> bus_copy alu_b::R bus_cache:0:R
    bus_copy bus_s:copy_from bus_param:alu_b alu_b:1 -> bus_copy alu_b::R bus_cache:1:R
    # Revert cache and alu_b, then enter bus_s:copy_to
    bus_copy bus_s:copy_from bus_param:alu_b alu_b:# -> bus_copy_revert bus_s:copy_from_finished alu_b::L bus_cache:#:L
    # }

    # Read next bus param (destination)
    bus_copy bus_s:copy_from_finished -> bus_copy bus_s:copy_to bus_param:#:R
# }

# Write to destination {
    # reg_a {
    bus_copy bus_s:copy_to bus_param:reg_a bus_cache:0 -> bus_copy reg_a:0:R bus_cache::R
    bus_copy bus_s:copy_to bus_param:reg_a bus_cache:1 -> bus_copy reg_a:1:R bus_cache::R
    # Revert cache and reg_a, then enter bus_s:copy_finished
    bus_copy bus_s:copy_to bus_param:reg_a bus_cache:# -> bus_copy_revert bus_s:copy_to_finished reg_a:#:L bus_cache::L
    # }
    # reg_b {
    bus_copy bus_s:copy_to bus_param:reg_b bus_cache:0 -> bus_copy reg_b:0:R bus_cache::R
    bus_copy bus_s:copy_to bus_param:reg_b bus_cache:1 -> bus_copy reg_b:1:R bus_cache::R
    # Revert cache and reg_b, then enter bus_s:copy_finished
    bus_copy bus_s:copy_to bus_param:reg_b bus_cache:# -> bus_copy_revert bus_s:copy_to_finished reg_b:#:L bus_cache::L
    # }
    # alu_a {
    bus_copy bus_s:copy_to bus_param:alu_a bus_cache:0 -> bus_copy alu_a:0:R bus_cache::R
    bus_copy bus_s:copy_to bus_param:alu_a bus_cache:1 -> bus_copy alu_a:1:R bus_cache::R
    # Revert cache and alu_a, then enter bus_s:copy_finished
    bus_copy bus_s:copy_to bus_param:alu_a bus_cache:# -> bus_copy_revert bus_s:copy_to_finished alu_a:#:L bus_cache::L
    # }
    # alu_b {
    bus_copy bus_s:copy_to bus_param:alu_b bus_cache:0 -> bus_copy alu_b:0:R bus_cache::R
    bus_copy bus_s:copy_to bus_param:alu_b bus_cache:1 -> bus_copy alu_b:1:R bus_cache::R
    # Revert cache and alu_b, then enter bus_s:copy_finished
    bus_copy bus_s:copy_to bus_param:alu_b bus_cache:# -> bus_copy_revert bus_s:copy_to_finished alu_b:#:L bus_cache::L
    # }

    # Erase param and finish
    bus_copy bus_s:copy_to_finished -> bus_copy bus_s:copy_finished bus_param:#:L
# }

# Revert: revert cache and current param, then enter bus_copy again. {
    # reg_a {
    bus_copy_revert bus_cache:0 bus_param:reg_a -> bus_copy_revert bus_cache::L reg_a::L
    bus_copy_revert bus_cache:1 bus_param:reg_a -> bus_copy_revert bus_cache::L reg_a::L
    bus_copy_revert bus_cache:# bus_param:reg_a -> bus_copy        bus_cache::R reg_a::R
    # }
    # reg_b {
    bus_copy_revert bus_cache:0 bus_param:reg_b -> bus_copy_revert bus_cache::L reg_b::L
    bus_copy_revert bus_cache:1 bus_param:reg_b -> bus_copy_revert bus_cache::L reg_b::L
    bus_copy_revert bus_cache:# bus_param:reg_b -> bus_copy        bus_cache::R reg_b::R
    # }
    # alu_a {
    bus_copy_revert bus_cache:0 bus_param:alu_a -> bus_copy_revert bus_cache::L alu_a::L
    bus_copy_revert bus_cache:1 bus_param:alu_a -> bus_copy_revert bus_cache::L alu_a::L
    bus_copy_revert bus_cache:# bus_param:alu_a -> bus_copy        bus_cache::R alu_a::R
    # }
    # alu_b {
    bus_copy_revert bus_cache:0 bus_param:alu_b -> bus_copy_revert bus_cache::L alu_b::L
    bus_copy_revert bus_cache:1 bus_param:alu_b -> bus_copy_revert bus_cache::L alu_b::L
    bus_copy_revert bus_cache:# bus_param:alu_b -> bus_copy        bus_cache::R alu_b::R
    # }
# }
