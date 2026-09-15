# Enter state str with command in tape str_s.
#
# Enter state "cpu cpu_s:str_hex2bin" for conversion of hex-nibbles(!) (not
# bytes) to binary.
# str will exit by removing the current cpu_s state and moving the head of
# cpu_s one to the left.

# Hex 2 Bin {
# Writes hex vstre in str_a to str_b.
# Example:
# str_a: # f e 1 2 # -> str_b: # 1 1 1 1  0 1 1 1  1 0 0 0  0 1 0 0 #

# Entrypoint:
cpu cpu_s:str_hex2bin -> str_hex2bin str_s:str_finished:R str_c:#
# Return
str_hex2bin str_a:# -> str_revert str_a::L str_b::L

str_hex2bin str_a:0 str_c:# -> str_hex2bin str_b:0:R str_c:1
str_hex2bin str_a:0 str_c:1 -> str_hex2bin str_b:0:R str_c:2
str_hex2bin str_a:0 str_c:2 -> str_hex2bin str_b:0:R str_c:3
str_hex2bin str_a:0 str_c:3 -> str_hex2bin str_b:0:R str_c:# str_a::R

str_hex2bin str_a:1 str_c:# -> str_hex2bin str_b:1:R str_c:1
str_hex2bin str_a:1 str_c:1 -> str_hex2bin str_b:0:R str_c:2
str_hex2bin str_a:1 str_c:2 -> str_hex2bin str_b:0:R str_c:3
str_hex2bin str_a:1 str_c:3 -> str_hex2bin str_b:0:R str_c:# str_a::R

str_hex2bin str_a:2 str_c:# -> str_hex2bin str_b:0:R str_c:1
str_hex2bin str_a:2 str_c:1 -> str_hex2bin str_b:1:R str_c:2
str_hex2bin str_a:2 str_c:2 -> str_hex2bin str_b:0:R str_c:3
str_hex2bin str_a:2 str_c:3 -> str_hex2bin str_b:0:R str_c:# str_a::R

str_hex2bin str_a:3 str_c:# -> str_hex2bin str_b:1:R str_c:1
str_hex2bin str_a:3 str_c:1 -> str_hex2bin str_b:1:R str_c:2
str_hex2bin str_a:3 str_c:2 -> str_hex2bin str_b:0:R str_c:3
str_hex2bin str_a:3 str_c:3 -> str_hex2bin str_b:0:R str_c:# str_a::R

str_hex2bin str_a:4 str_c:# -> str_hex2bin str_b:0:R str_c:1
str_hex2bin str_a:4 str_c:1 -> str_hex2bin str_b:0:R str_c:2
str_hex2bin str_a:4 str_c:2 -> str_hex2bin str_b:1:R str_c:3
str_hex2bin str_a:4 str_c:3 -> str_hex2bin str_b:0:R str_c:# str_a::R

str_hex2bin str_a:5 str_c:# -> str_hex2bin str_b:1:R str_c:1
str_hex2bin str_a:5 str_c:1 -> str_hex2bin str_b:0:R str_c:2
str_hex2bin str_a:5 str_c:2 -> str_hex2bin str_b:1:R str_c:3
str_hex2bin str_a:5 str_c:3 -> str_hex2bin str_b:0:R str_c:# str_a::R

str_hex2bin str_a:6 str_c:# -> str_hex2bin str_b:0:R str_c:1
str_hex2bin str_a:6 str_c:1 -> str_hex2bin str_b:1:R str_c:2
str_hex2bin str_a:6 str_c:2 -> str_hex2bin str_b:1:R str_c:3
str_hex2bin str_a:6 str_c:3 -> str_hex2bin str_b:0:R str_c:# str_a::R

str_hex2bin str_a:7 str_c:# -> str_hex2bin str_b:1:R str_c:1
str_hex2bin str_a:7 str_c:1 -> str_hex2bin str_b:1:R str_c:2
str_hex2bin str_a:7 str_c:2 -> str_hex2bin str_b:1:R str_c:3
str_hex2bin str_a:7 str_c:3 -> str_hex2bin str_b:0:R str_c:# str_a::R

str_hex2bin str_a:8 str_c:# -> str_hex2bin str_b:0:R str_c:1
str_hex2bin str_a:8 str_c:1 -> str_hex2bin str_b:0:R str_c:2
str_hex2bin str_a:8 str_c:2 -> str_hex2bin str_b:0:R str_c:3
str_hex2bin str_a:8 str_c:3 -> str_hex2bin str_b:1:R str_c:# str_a::R

str_hex2bin str_a:9 str_c:# -> str_hex2bin str_b:1:R str_c:1
str_hex2bin str_a:9 str_c:1 -> str_hex2bin str_b:0:R str_c:2
str_hex2bin str_a:9 str_c:2 -> str_hex2bin str_b:0:R str_c:3
str_hex2bin str_a:9 str_c:3 -> str_hex2bin str_b:1:R str_c:# str_a::R

str_hex2bin str_a:A str_c:# -> str_hex2bin str_b:0:R str_c:1
str_hex2bin str_a:A str_c:1 -> str_hex2bin str_b:1:R str_c:2
str_hex2bin str_a:A str_c:2 -> str_hex2bin str_b:0:R str_c:3
str_hex2bin str_a:A str_c:3 -> str_hex2bin str_b:1:R str_c:# str_a::R

str_hex2bin str_a:B str_c:# -> str_hex2bin str_b:1:R str_c:1
str_hex2bin str_a:B str_c:1 -> str_hex2bin str_b:1:R str_c:2
str_hex2bin str_a:B str_c:2 -> str_hex2bin str_b:0:R str_c:3
str_hex2bin str_a:B str_c:3 -> str_hex2bin str_b:1:R str_c:# str_a::R

str_hex2bin str_a:C str_c:# -> str_hex2bin str_b:0:R str_c:1
str_hex2bin str_a:C str_c:1 -> str_hex2bin str_b:0:R str_c:2
str_hex2bin str_a:C str_c:2 -> str_hex2bin str_b:1:R str_c:3
str_hex2bin str_a:C str_c:3 -> str_hex2bin str_b:1:R str_c:# str_a::R

str_hex2bin str_a:D str_c:# -> str_hex2bin str_b:1:R str_c:1
str_hex2bin str_a:D str_c:1 -> str_hex2bin str_b:0:R str_c:2
str_hex2bin str_a:D str_c:2 -> str_hex2bin str_b:1:R str_c:3
str_hex2bin str_a:D str_c:3 -> str_hex2bin str_b:1:R str_c:# str_a::R

str_hex2bin str_a:E str_c:# -> str_hex2bin str_b:0:R str_c:1
str_hex2bin str_a:E str_c:1 -> str_hex2bin str_b:1:R str_c:2
str_hex2bin str_a:E str_c:2 -> str_hex2bin str_b:1:R str_c:3
str_hex2bin str_a:E str_c:3 -> str_hex2bin str_b:1:R str_c:# str_a::R

str_hex2bin str_a:F str_c:# -> str_hex2bin str_b:1:R str_c:1
str_hex2bin str_a:F str_c:1 -> str_hex2bin str_b:1:R str_c:2
str_hex2bin str_a:F str_c:2 -> str_hex2bin str_b:1:R str_c:3
str_hex2bin str_a:F str_c:3 -> str_hex2bin str_b:1:R str_c:# str_a::R

# }
