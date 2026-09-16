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

define str_match_MACRO(value) str_match str_a:value str_b:value -> str_match str_a::R str_b::R
str_match_MACRO(0)
str_match_MACRO(1)
str_match_MACRO(2)
str_match_MACRO(3)
str_match_MACRO(4)
str_match_MACRO(5)
str_match_MACRO(6)
str_match_MACRO(7)
str_match_MACRO(8)
str_match_MACRO(9)
str_match_MACRO(A)
str_match_MACRO(B)
str_match_MACRO(C)
str_match_MACRO(D)
str_match_MACRO(E)
str_match_MACRO(F)
str_match_MACRO(G)
str_match_MACRO(H)
str_match_MACRO(I)
str_match_MACRO(J)
str_match_MACRO(K)
str_match_MACRO(L)
str_match_MACRO(M)
str_match_MACRO(N)
str_match_MACRO(O)
str_match_MACRO(P)
str_match_MACRO(Q)
str_match_MACRO(R)
str_match_MACRO(S)
str_match_MACRO(T)
str_match_MACRO(U)
str_match_MACRO(V)
str_match_MACRO(W)
str_match_MACRO(X)
str_match_MACRO(Y)
str_match_MACRO(Z)
undef str_match_MACRO

# }
