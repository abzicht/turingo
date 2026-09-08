# Binary Count
# ------------
# Increments number in working tape without terminating
# Entrypoint: State "countbinary"
# Precondition: Working tape #1 is empty
# Input: Ignored
# Output: None

countbinary _ _ -> increment _ N N _

# Add 1 to the front of the number
increment _ # -> propagate 1 N L _
# Increment 0 to 1 and set all previous bits to 0
increment _ 0 -> propagate 1 N L _
# Skip over a bit with value 1
increment _ 1 -> increment _ N R _
# Set all previous bits to 0
propagate _ 1 -> propagate 0 N L _
# Reached end of the number. Switch back to incrementing
propagate _ # -> increment _ N R _
# ------------
# Binary Count

# Program entry
main _ _ -> countbinary _ N N _
