# Enter state alu with command in tape alu_s.
#
# Enter state "cpu cpu_s:alu_hex2bin" for conversion of hex-nibbles(!) (not
# bytes) to binary.
# Alu will exit by removing the current cpu_s state and moving the head of
# cpu_s one to the left.

# Hex 2 Bin {
# Writes hex value in alu_a to alu_b.
# Example:
# alu_a: # f e 1 2 # -> alu_b: # 1 1 1 1  0 1 1 1  1 0 0 0  0 1 0 0 #

# Entrypoint:
cpu cpu_s:alu_hex2bin -> alu_hex2bin alu_s:alu_finished:R alu_b:#:R alu_c:#
# Return
alu_hex2bin alu_a:# -> alu_revert alu_a::L alu_b::L

alu_hex2bin alu_a:0 alu_c:# -> alu_b:0:R alu_c:1
alu_hex2bin alu_a:0 alu_c:1 -> alu_b:0:R alu_c:2
alu_hex2bin alu_a:0 alu_c:2 -> alu_b:0:R alu_c:3
alu_hex2bin alu_a:0 alu_c:3 -> alu_b:0:R alu_c:# alu_a::R

alu_hex2bin alu_a:1 alu_c:# -> alu_b:1:R alu_c:1
alu_hex2bin alu_a:1 alu_c:1 -> alu_b:0:R alu_c:2
alu_hex2bin alu_a:1 alu_c:2 -> alu_b:0:R alu_c:3
alu_hex2bin alu_a:1 alu_c:3 -> alu_b:0:R alu_c:# alu_a::R

alu_hex2bin alu_a:2 alu_c:# -> alu_b:0:R alu_c:1
alu_hex2bin alu_a:2 alu_c:1 -> alu_b:1:R alu_c:2
alu_hex2bin alu_a:2 alu_c:2 -> alu_b:0:R alu_c:3
alu_hex2bin alu_a:2 alu_c:3 -> alu_b:0:R alu_c:# alu_a::R

alu_hex2bin alu_a:3 alu_c:# -> alu_b:1:R alu_c:1
alu_hex2bin alu_a:3 alu_c:1 -> alu_b:1:R alu_c:2
alu_hex2bin alu_a:3 alu_c:2 -> alu_b:0:R alu_c:3
alu_hex2bin alu_a:3 alu_c:3 -> alu_b:0:R alu_c:# alu_a::R

alu_hex2bin alu_a:4 alu_c:# -> alu_b:0:R alu_c:1
alu_hex2bin alu_a:4 alu_c:1 -> alu_b:0:R alu_c:2
alu_hex2bin alu_a:4 alu_c:2 -> alu_b:1:R alu_c:3
alu_hex2bin alu_a:4 alu_c:3 -> alu_b:0:R alu_c:# alu_a::R

alu_hex2bin alu_a:5 alu_c:# -> alu_b:1:R alu_c:1
alu_hex2bin alu_a:5 alu_c:1 -> alu_b:0:R alu_c:2
alu_hex2bin alu_a:5 alu_c:2 -> alu_b:1:R alu_c:3
alu_hex2bin alu_a:5 alu_c:3 -> alu_b:0:R alu_c:# alu_a::R

alu_hex2bin alu_a:6 alu_c:# -> alu_b:0:R alu_c:1
alu_hex2bin alu_a:6 alu_c:1 -> alu_b:1:R alu_c:2
alu_hex2bin alu_a:6 alu_c:2 -> alu_b:1:R alu_c:3
alu_hex2bin alu_a:6 alu_c:3 -> alu_b:0:R alu_c:# alu_a::R

alu_hex2bin alu_a:7 alu_c:# -> alu_b:1:R alu_c:1
alu_hex2bin alu_a:7 alu_c:1 -> alu_b:1:R alu_c:2
alu_hex2bin alu_a:7 alu_c:2 -> alu_b:1:R alu_c:3
alu_hex2bin alu_a:7 alu_c:3 -> alu_b:0:R alu_c:# alu_a::R

alu_hex2bin alu_a:8 alu_c:# -> alu_b:0:R alu_c:1
alu_hex2bin alu_a:8 alu_c:1 -> alu_b:0:R alu_c:2
alu_hex2bin alu_a:8 alu_c:2 -> alu_b:0:R alu_c:3
alu_hex2bin alu_a:8 alu_c:3 -> alu_b:1:R alu_c:# alu_a::R

alu_hex2bin alu_a:9 alu_c:# -> alu_b:1:R alu_c:1
alu_hex2bin alu_a:9 alu_c:1 -> alu_b:0:R alu_c:2
alu_hex2bin alu_a:9 alu_c:2 -> alu_b:0:R alu_c:3
alu_hex2bin alu_a:9 alu_c:3 -> alu_b:1:R alu_c:# alu_a::R

alu_hex2bin alu_a:A alu_c:# -> alu_b:0:R alu_c:1
alu_hex2bin alu_a:A alu_c:1 -> alu_b:1:R alu_c:2
alu_hex2bin alu_a:A alu_c:2 -> alu_b:0:R alu_c:3
alu_hex2bin alu_a:A alu_c:3 -> alu_b:1:R alu_c:# alu_a::R

alu_hex2bin alu_a:B alu_c:# -> alu_b:1:R alu_c:1
alu_hex2bin alu_a:B alu_c:1 -> alu_b:1:R alu_c:2
alu_hex2bin alu_a:B alu_c:2 -> alu_b:0:R alu_c:3
alu_hex2bin alu_a:B alu_c:3 -> alu_b:1:R alu_c:# alu_a::R

alu_hex2bin alu_a:C alu_c:# -> alu_b:0:R alu_c:1
alu_hex2bin alu_a:C alu_c:1 -> alu_b:0:R alu_c:2
alu_hex2bin alu_a:C alu_c:2 -> alu_b:1:R alu_c:3
alu_hex2bin alu_a:C alu_c:3 -> alu_b:1:R alu_c:# alu_a::R

alu_hex2bin alu_a:D alu_c:# -> alu_b:1:R alu_c:1
alu_hex2bin alu_a:D alu_c:1 -> alu_b:0:R alu_c:2
alu_hex2bin alu_a:D alu_c:2 -> alu_b:1:R alu_c:3
alu_hex2bin alu_a:D alu_c:3 -> alu_b:1:R alu_c:# alu_a::R

alu_hex2bin alu_a:E alu_c:# -> alu_b:0:R alu_c:1
alu_hex2bin alu_a:E alu_c:1 -> alu_b:1:R alu_c:2
alu_hex2bin alu_a:E alu_c:2 -> alu_b:1:R alu_c:3
alu_hex2bin alu_a:E alu_c:3 -> alu_b:1:R alu_c:# alu_a::R

alu_hex2bin alu_a:F alu_c:# -> alu_b:1:R alu_c:1
alu_hex2bin alu_a:F alu_c:1 -> alu_b:1:R alu_c:2
alu_hex2bin alu_a:F alu_c:2 -> alu_b:1:R alu_c:3
alu_hex2bin alu_a:F alu_c:3 -> alu_b:1:R alu_c:# alu_a::R

# }
