# Decimal Count
# ------------
# Increments number in working tape without terminating
# Entrypoint: State "count"
# Precondition: Working tape #1 is empty
# Input: Ignored
# Output: None

countdecimal _ _ -> increment _ N N _

increment _ # -> propagate 1 N R _
increment _ 0 -> propagate 1 N R _
increment _ 1 -> propagate 2 N R _
increment _ 2 -> propagate 3 N R _
increment _ 3 -> propagate 4 N R _
increment _ 4 -> propagate 5 N R _
increment _ 5 -> propagate 6 N R _
increment _ 6 -> propagate 7 N R _
increment _ 7 -> propagate 8 N R _
increment _ 8 -> propagate 9 N R _
increment _ 9 -> increment _ N L _

propagate _ 9 -> propagate 0 N R _
propagate _ # -> increment _ N L _
# ------------
# Decimal Count

# Program entry
main _ _ -> countdecimal _ N N _
