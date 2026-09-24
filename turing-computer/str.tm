// str offers various string operations

str str_s:str_finished -> cpu cpu_s:#:L str_s:#

/* str revert: Revert position of str_a and str_b {
 * To be called after any str operation finishes.
 * "Walks back" all utilized str character tapes to starting position, removes
 * current str_s state and moves str_s one to the left, entering state "str".
 * Utilizes Turing machine's "best match" approach for transition selection.
 */
str_revert -> str_revert_a
str_revert_a         -> str_revert_a str_a::L
str_revert_a str_a:# -> str_revert_b str_a::R

str_revert_b         -> str_revert_b str_b::L
str_revert_b str_b:# -> str str_s:#:L str_b::R
// }

// String match {
// Entrypoint
cpu cpu_s:str_match -> str_match str_s:str_finished:R reg_cond:#
// Return
// No match (reg_cond = 0)
str_match                 -> str_revert                   reg_cond:0
// str_a terminates early. No match (reg_cond = 0)
str_match str_a:#         -> str_revert str_a::L          reg_cond:0
// str_b terminates early. No match (reg_cond = 0)
str_match str_b:#         -> str_revert str_b::L          reg_cond:0
// str_a and str_b terminated. Match (reg_cond = 1)!
str_match str_a:# str_b:# -> str_revert str_a::L str_b::L reg_cond:1

define macro_str_match(value) str_match str_a:value str_b:value -> str_match str_a::R str_b::R
macro_str_match(0)
macro_str_match(1)
macro_str_match(2)
macro_str_match(3)
macro_str_match(4)
macro_str_match(5)
macro_str_match(6)
macro_str_match(7)
macro_str_match(8)
macro_str_match(9)
macro_str_match(A)
macro_str_match(B)
macro_str_match(C)
macro_str_match(D)
macro_str_match(E)
macro_str_match(F)
macro_str_match(G)
macro_str_match(H)
macro_str_match(I)
macro_str_match(J)
macro_str_match(K)
macro_str_match(L)
macro_str_match(M)
macro_str_match(N)
macro_str_match(O)
macro_str_match(P)
macro_str_match(Q)
macro_str_match(R)
macro_str_match(S)
macro_str_match(T)
macro_str_match(U)
macro_str_match(V)
macro_str_match(W)
macro_str_match(X)
macro_str_match(Y)
macro_str_match(Z)
undef macro_str_match

// }
