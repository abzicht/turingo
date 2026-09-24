/* Enter state str with command in tape str_s.
 *
 * Enter state "cpu cpu_s:str_hex2bin" for conversion of hex-nibbles(!) (not
 * bytes) to binary.
 * str will exit by removing the current cpu_s state and moving the head of
 * cpu_s one to the left.

 * Hex 2 Bin {
 * Writes hex vstre in str_a to str_b.
 * Example:
 * str_a: # f e 1 2 # -> str_b: # 1 1 1 1  0 1 1 1  1 0 0 0  0 1 0 0 #
 */

// Entrypoint:
cpu cpu_s:str_hex2bin -> str_hex2bin str_s:str_finished:R count:#
// Return
str_hex2bin str_a:# -> str_revert str_a::L str_b::L

define macro_hex2bin(from_hex, bin1, bin2, bin3, bin4) \
    str_hex2bin str_a:from_hex count:# -> str_hex2bin str_b:bin1:R count:1 \
    str_hex2bin str_a:from_hex count:1 -> str_hex2bin str_b:bin2:R count:2 \
    str_hex2bin str_a:from_hex count:2 -> str_hex2bin str_b:bin3:R count:3 \
    str_hex2bin str_a:from_hex count:3 -> str_hex2bin str_b:bin4:R count:# str_a::R

macro_hex2bin(0, 0, 0, 0, 0)
macro_hex2bin(1, 1, 0, 0, 0)
macro_hex2bin(2, 0, 1, 0, 0)
macro_hex2bin(3, 1, 1, 0, 0)
macro_hex2bin(4, 0, 0, 1, 0)
macro_hex2bin(5, 1, 0, 1, 0)
macro_hex2bin(6, 0, 1, 1, 0)
macro_hex2bin(7, 1, 1, 1, 0)
macro_hex2bin(8, 0, 0, 0, 1)
macro_hex2bin(9, 1, 0, 0, 1)
macro_hex2bin(A, 0, 1, 0, 1)
macro_hex2bin(B, 1, 1, 0, 1)
macro_hex2bin(C, 0, 0, 1, 1)
macro_hex2bin(D, 1, 0, 1, 1)
macro_hex2bin(E, 0, 1, 1, 1)
macro_hex2bin(F, 1, 1, 1, 1)
undef macro_hex2bin

// }
