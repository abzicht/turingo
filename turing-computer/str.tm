# str offers various string operations

str str_s:str_finished -> cpu cpu_s:#:L str_s:#

# str revert: Revert position of str_a and str_b {
# To be called after any str operation finishes.
# "Walks back" all utilized str character tapes to starting position, removes
# current str_s state and moves str_s one to the left, entering state "str".
# Utilizes Turing machine's "best match" approach for transition selection.
str_revert -> str_revert_a
str_revert_a         -> str_revert_a str_a::L
str_revert_a str_a:# -> str_revert_b str_a::R

str_revert_b         -> str_revert_b str_b::L
str_revert_b str_b:# -> str str_s:#:L str_b::R
# }

# String match {
# Entrypoint
cpu cpu_s:str_match -> str_match str_s:str_finished:R str_c:#
# Return
# No match (str_c = 0)
str_match                 -> str_revert                   str_c:0
# str_a terminates early. No match (str_c = 0)
str_match str_a:#         -> str_revert str_a::L          str_c:0
# str_b terminates early. No match (str_c = 0)
str_match str_b:#         -> str_revert str_b::L          str_c:0
# str_a and str_b terminated. Match (str_c = 1)!
str_match str_a:# str_b:# -> str_revert str_a::L str_b::L str_c:1

str_match str_a:0 str_b:0 -> str_match str_a::R str_b::R
str_match str_a:1 str_b:1 -> str_match str_a::R str_b::R
str_match str_a:2 str_b:2 -> str_match str_a::R str_b::R
str_match str_a:3 str_b:3 -> str_match str_a::R str_b::R
str_match str_a:4 str_b:4 -> str_match str_a::R str_b::R
str_match str_a:5 str_b:5 -> str_match str_a::R str_b::R
str_match str_a:6 str_b:6 -> str_match str_a::R str_b::R
str_match str_a:7 str_b:7 -> str_match str_a::R str_b::R
str_match str_a:8 str_b:8 -> str_match str_a::R str_b::R
str_match str_a:9 str_b:9 -> str_match str_a::R str_b::R
str_match str_a:A str_b:A -> str_match str_a::R str_b::R
str_match str_a:B str_b:B -> str_match str_a::R str_b::R
str_match str_a:C str_b:C -> str_match str_a::R str_b::R
str_match str_a:D str_b:D -> str_match str_a::R str_b::R
str_match str_a:E str_b:E -> str_match str_a::R str_b::R
str_match str_a:F str_b:F -> str_match str_a::R str_b::R
str_match str_a:G str_b:G -> str_match str_a::R str_b::R
str_match str_a:H str_b:H -> str_match str_a::R str_b::R
str_match str_a:I str_b:I -> str_match str_a::R str_b::R
str_match str_a:J str_b:J -> str_match str_a::R str_b::R
str_match str_a:K str_b:K -> str_match str_a::R str_b::R
str_match str_a:L str_b:L -> str_match str_a::R str_b::R
str_match str_a:M str_b:M -> str_match str_a::R str_b::R
str_match str_a:N str_b:N -> str_match str_a::R str_b::R
str_match str_a:O str_b:O -> str_match str_a::R str_b::R
str_match str_a:P str_b:P -> str_match str_a::R str_b::R
str_match str_a:Q str_b:Q -> str_match str_a::R str_b::R
str_match str_a:R str_b:R -> str_match str_a::R str_b::R
str_match str_a:S str_b:S -> str_match str_a::R str_b::R
str_match str_a:T str_b:T -> str_match str_a::R str_b::R
str_match str_a:U str_b:U -> str_match str_a::R str_b::R
str_match str_a:V str_b:V -> str_match str_a::R str_b::R
str_match str_a:W str_b:W -> str_match str_a::R str_b::R
str_match str_a:X str_b:X -> str_match str_a::R str_b::R
str_match str_a:Y str_b:Y -> str_match str_a::R str_b::R
str_match str_a:Z str_b:Z -> str_match str_a::R str_b::R

# }
