# Binary Count with Limit
# -----------------------
# Increments number in working tape. Terminates, if number in working tape
# matches number in input tape. Does not support all-zero input ("0").
# Entrypoint: State "compare"
# Precondition: Working tape #1 is empty
# Input: Limit (binary number)
# Output: None

# Reset position in input tape
resetinput 1 _ -> resetinput _ L N _
resetinput 0 _ -> resetinput _ L N _
resetinput # _ -> resetworking _ R N _

# Reset position in working tape
resetworking _ 0 -> resetworking _ N L _
resetworking _ 1 -> resetworking _ N L _
resetworking _ # -> increment _ N R _

# Compare working and input tape. If match, terminate
compare 1 1 -> compare _ R R _
compare 0 0 -> compare _ R R _
compare # # -> limit _ N N _
compare 0 1 -> resetinput _ L L _
compare 1 0 -> resetinput _ L L _
compare # 1 -> resetinput _ L L _
compare # 0 -> resetinput _ L L _
compare 1 # -> resetinput _ L L _
compare 0 # -> resetinput _ L L _

increment _ # -> propagate 1 N L _
increment _ 0 -> propagate 1 N L _
increment _ 1 -> increment _ N R _
propagate _ 1 -> propagate 0 N L _
propagate _ # -> compare _ N R _
# (propagate -> compare -> reset -> increment)

# Terminating state:
limit
# -----------------------
# Binary Count with Limit

# Program entry
main _ _ -> compare _ N N _
