include cpu.tm
// Write HELLO to str_a and str_b
main count:# -> main str_a:O:L str_b:O:L count:1 cpu_s:term_match:R
main count:1 -> main str_a:L:L str_b:L:L count:2
main count:2 -> main str_a:L:L str_b:L:L count:3
main count:3 -> main str_a:E:L str_b:E:L count:4
main count:4 -> main str_a:H   str_b:H   count:5
// Perform match
main count:5 -> cpu cpu_s:str_match count:#
cpu cpu_s:term_match -> main count:6

// Verify match (reg_cond = 1)
main count:6 reg_cond:1 -> main count:7 reg_cond:#

// Write HELLOELLO to str_a and HELL0ELLO to str_b (mismatch)
main count:7  -> main str_a:O:L str_b:0:L count:8 cpu_s:term_mismatch:R
main count:8  -> main str_a:L:L str_b:L:L count:9
main count:9  -> main str_a:L:L str_b:L:L count:10
main count:10 -> main str_a:E:L str_b:E:L count:11
main count:11 -> main str_a:H   str_b:H   count:12
// Perform match
main count:12 -> cpu cpu_s:str_match count:#
cpu cpu_s:term_mismatch -> main count:13

// Verify mismatch (reg_cond = 0)
main count:13 reg_cond:0 -> term


term
