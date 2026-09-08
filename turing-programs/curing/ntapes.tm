# Program with multiple working tapes
# -----------------------------------
# Writes XOR result of two values to output tape.
# Write binary values A and B to input. They must be of the same length and
# separated by value "-1".
# Example:
#  Input:  1 0 1 0 -1 0 0 1 1
#  Output: 1 0 0 1

# Entrypoint: State "copyA"
# Precondition: Working tapes #1 and #2 are empty
# Input: Value A, separator "-1", value B
# Output: XOR result of value A and value B

# Reset position in input tape
copyA 0 _ _ -> copyA 0 _ R R N _
copyA 1 _ _ -> copyA 1 _ R R N _
copyA -1 _ _ -> copyB _ _ R N N _
copyB 0 _ _ -> copyB _ 0 R N R _
copyB 1 _ _ -> copyB _ 1 R N R _
copyB # _ _ -> resetA _ _ N L L _

resetA _ 0 _ -> resetA _ _ N L N _
resetA _ 1 _ -> resetA _ _ N L N _
resetA _ # _ -> resetB _ _ N R N _
resetB _ _ 0 -> resetB _ _ N N L _
resetB _ _ 1 -> resetB _ _ N N L _
resetB _ _ # -> xor _ _ N N R _

xor _ 0 0 -> xor _ _ N R R 0
xor _ 0 1 -> xor _ _ N R R 1
xor _ 1 0 -> xor _ _ N R R 1
xor _ 1 1 -> xor _ _ N R R 0
xor _ # # -> term _ _ N N N _

# Terminating state:
term

# Program entry
main _ _ _ -> copyA _ _ N N N _

