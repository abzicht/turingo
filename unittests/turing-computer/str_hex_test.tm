include cpu.tm
// Write 0x94EF to str_a
str_a:F:L
str_a:E:L
str_a:4:L
str_a:9

cpu_s:term:R

main -> cpu cpu_s:str_hex2bin
cpu cpu_s:term -> match_bin

// Verify binary result (expected: 1001 0010 0111 1111 #)

define macro_match_bin(count_from, count_to, value) match_bin count:count_from str_b:value -> match_bin str_b::R count:count_to
macro_match_bin(#, 1, 1)
macro_match_bin(1, 2, 0)
macro_match_bin(2, 3, 0)
macro_match_bin(3, 4, 1)
macro_match_bin(4, 5, 0)
macro_match_bin(5, 6, 0)
macro_match_bin(6, 7, 1)
macro_match_bin(7, 8, 0)
macro_match_bin(8, 9, 0)
macro_match_bin(9, A, 1)
macro_match_bin(A, B, 1)
macro_match_bin(B, C, 1)
macro_match_bin(C, D, 1)
macro_match_bin(D, E, 1)
macro_match_bin(E, F, 1)
macro_match_bin(F, 10, 1)
undef macro_match_bin
match_bin count:10 str_b:# -> term

term
