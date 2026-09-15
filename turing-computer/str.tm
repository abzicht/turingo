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
