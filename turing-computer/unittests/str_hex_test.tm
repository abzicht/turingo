include cpu.tm
# Write 0x94EF to str_a
main count:# -> main str_a:F:L count:1 cpu_s:term:R
main count:1 -> main str_a:E:L count:2
main count:2 -> main str_a:4:L count:3
main count:3 -> main str_a:9 count:4
# Write binary result to str_b
main count:4 -> cpu cpu_s:str_hex2bin count:#
cpu cpu_s:term -> main count:5

# Verify binary result (expected: 1001 0010 0111 1111 #)
main count:5 str_b:1 -> main str_b::R count:6
main count:6 str_b:0 -> main str_b::R count:7
main count:7 str_b:0 -> main str_b::R count:8
main count:8 str_b:1 -> main str_b::R count:9

main count:9 str_b:0 -> main str_b::R count:10
main count:10 str_b:0 -> main str_b::R count:11
main count:11 str_b:1 -> main str_b::R count:12
main count:12 str_b:0 -> main str_b::R count:13

main count:13 str_b:0 -> main str_b::R count:14
main count:14 str_b:1 -> main str_b::R count:15
main count:15 str_b:1 -> main str_b::R count:16
main count:16 str_b:1 -> main str_b::R count:17

main count:17 str_b:1 -> main str_b::R count:18
main count:18 str_b:1 -> main str_b::R count:19
main count:19 str_b:1 -> main str_b::R count:20
main count:20 str_b:1 -> main str_b::R count:21

main count:21 str_b:# -> term

term
