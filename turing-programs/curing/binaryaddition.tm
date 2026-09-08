# Binary Addition from input tape
# -------------------------------
# Adds two binary numbers and stores result in third working tape.
# Copies two numbers from input tape to working tapes #1 and #2. Expects the two
# binary numbers to be separated by "-1".
# Entrypoint: State "cp1"
# Precondition: Working tapes #1, #2, #3 are empty.
# Input: Number 1 (binary number), "-1" (separator), number 2 (binary number)
# Output: None

addition       _ 0 0 _ -> addition       _ _ 0 N R R R _
addition       _ # 0 _ -> addition       _ _ 0 N N R R _
addition       _ 0 # _ -> addition       _ _ 0 N R N R _
addition       _ 0 1 _ -> addition       _ _ 1 N R R R _
addition       _ # 1 _ -> addition       _ _ 1 N N R R _
addition       _ 1 0 _ -> addition       _ _ 1 N R R R _
addition       _ 1 # _ -> addition       _ _ 1 N R N R _
addition       _ 1 1 _ -> addition_carry _ _ 0 N R R R _

addition_carry _ 0 0 _ -> addition       _ _ 1 N R R R _
addition_carry _ 0 # _ -> addition       _ _ 1 N R N R _
addition_carry _ # 0 _ -> addition       _ _ 1 N N R R _

addition_carry _ 0 1 _ -> addition_carry _ _ 0 N R R R _
addition_carry _ # 1 _ -> addition_carry _ _ 0 N N R R _
addition_carry _ 1 0 _ -> addition_carry _ _ 0 N R R R _
addition_carry _ 1 # _ -> addition_carry _ _ 0 N R N R _
addition_carry _ 1 1 _ -> addition_carry _ _ 1 N R R R _

addition_carry _ # # _ -> terminating    _ _ 1 N N N R _
addition       _ # # _ -> terminating    _ _ _ N N N N _

terminating

# Copy first number to working tape #1
main _ _ _ _ -> cp1  _ _ _ N N N N _
cp1  0 _ _ _ -> cp1  0 _ _ R R N N _
cp1  1 _ _ _ -> cp1  1 _ _ R R N N _
cp1  -1 _ _ _ -> rev1 _ _ _ N L N N _

rev1 _ 1 _ _ -> rev1 _ _ _ N L N N _
rev1 _ 0 _ _ -> rev1 _ _ _ N L N N _
rev1 _ # _ _ -> cp2  _ _ _ R R N N _

# Copy second number to working tape #2
cp2  0 _ _ _ -> cp2  _ 0 _ R N R N _
cp2  1 _ _ _ -> cp2  _ 1 _ R N R N _
cp2  # _ _ _ -> rev2 _ _ _ N N L N _

rev2 _ _ 1 _ -> rev2 _ _ _ N N L N _
rev2 _ _ 0 _ -> rev2 _ _ _ N N L N _
rev2 _ _ # _ -> addition _ _ _ R N R N _
