# Binary Count
# ------------
# Increments number in working tape without terminating
# Entrypoint: State "count"
# Precondition: Working tape #1 is empty
# Input: Ignored
# Output: None

countbinary -> increment

# Add 1 to the front of the number
increment b:# -> propagate b:1:L
# Increment 0 to 1 and set all previous bits to 0
increment b:0 -> propagate b:1:L
# Skip over a bit with value 1
increment b:1 -> increment b::R
# Set all previous bits to 0
propagate b:1 -> propagate b:0:L
# Reached end of the number. Switch back to incrementing
propagate b:# -> increment b::R
# ------------
# Binary Count

# Program entry
main -> countbinary
