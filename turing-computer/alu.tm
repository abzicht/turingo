/* Enter state alu with command in tape alu_s.
 *
 * Enter state "cpu cpu_s:alu_add" for addition.
 * Alu will exit by removing the current cpu_s state and moving the head of
 * cpu_s one to the left.
 */

// Entrypoint:
cpu cpu_s:alu_add -> alu alu_s:add
cpu cpu_s:alu_sub -> alu alu_s:sub
cpu cpu_s:alu_eq  -> alu alu_s:eq
cpu cpu_s:alu_cmp -> alu alu_s:cmp
cpu cpu_s:alu_inc -> alu alu_s:inc
cpu cpu_s:alu_dec -> alu alu_s:dec
cpu cpu_s:alu_not -> alu alu_s:not
cpu cpu_s:alu_xor -> alu alu_s:xor
cpu cpu_s:alu_and -> alu alu_s:and
// Return:
alu alu_s:alu_finished -> cpu cpu_s:#:L alu_s:#

/* Alu revert: Revert position of alu_a and alu_b {
 * To be called after any ALU operation finishes.
 * "Walks back" all utilized ALU number tapes to starting position, removes
 * current alu_s state and moves alu_s one to the left, entering state "alu".
 */
alu_revert alu_a:0 -> alu_revert alu_a::L
alu_revert alu_a:1 -> alu_revert alu_a::L
alu_revert alu_b:0 -> alu_revert alu_b::L
alu_revert alu_b:1 -> alu_revert alu_b::L
// Return:
alu_revert alu_a:# alu_b:# -> alu alu_s:#:L alu_a::R alu_b::R
// }

/* Alu a revert: Revert position of alu_a {
 * "Walks back" alu_a tape to starting position, removes
 * current alu_s state and moves alu_s one to the left, entering state "alu".
 */
alu_a_revert alu_a:0 -> alu_a_revert alu_a::L
alu_a_revert alu_a:1 -> alu_a_revert alu_a::L
// Return:
alu_a_revert alu_a:# -> alu alu_s:#:L alu_a::R
// }

/*alu_empty_it: special state required for cleaning up leftover bits in
 * alu_a from previous calls.
 * Consider alu_a: 0 1 # 1 1 #.
 * Clearly, the user only initialized it with "0 1".
 * A previous operation left over the bits "1 1".
 * In case of alu_add, a sufficiently large alu_b will cause alu_a to reach these bits.
 * The "alu_empty_it" state removes those leftover bits on the fly.
 */
define macro_alu_empty_it(state)\
    alu_empty_it alu_s:state -> state alu_s:# alu_a:#


/* alu alu_s:add {
 * Addition: alu_a = alu_a + alu_b
 * Exits with state alu_revert.
 */

macro_alu_empty_it(alu_add)
macro_alu_empty_it(alu_add_carry)

alu alu_s:add -> alu_add alu_s:alu_finished:R
alu_add alu_a:0 alu_b:0 -> alu_add alu_a:0:R alu_b::R
alu_add alu_a:# alu_b:0 -> alu_empty_it alu_s:alu_add alu_a:0:R alu_b::R
alu_add alu_a:0 alu_b:# -> alu_add alu_a:0:R

alu_add alu_a:0 alu_b:1 -> alu_add alu_a:1:R alu_b::R
alu_add alu_a:# alu_b:1 -> alu_empty_it alu_s:alu_add alu_a:1:R alu_b::R

alu_add alu_a:1 alu_b:0 -> alu_add alu_a:1:R alu_b::R
alu_add alu_a:1 alu_b:# -> alu_add alu_a:1:R

alu_add alu_a:1 alu_b:1 -> alu_add_carry alu_a:0:R alu_b::R

alu_add_carry alu_a:0 alu_b:0 -> alu_add alu_a:1:R alu_b::R
alu_add_carry alu_a:0 alu_b:# -> alu_add alu_a:1:R
alu_add_carry alu_a:# alu_b:0 -> alu_empty_it alu_s:alu_add alu_a:1:R alu_b::R

alu_add_carry alu_a:0 alu_b:1 -> alu_add_carry alu_a:0:R alu_b::R
alu_add_carry alu_a:# alu_b:1 -> alu_empty_it alu_s:alu_add_carry alu_a:0:R alu_b::R

alu_add_carry alu_a:1 alu_b:0 -> alu_add_carry alu_a:0:R alu_b::R
alu_add_carry alu_a:1 alu_b:# -> alu_add_carry alu_a:0:R

alu_add_carry alu_a:1 alu_b:1 -> alu_add_carry alu_a:1:R alu_b::R

alu_add_carry alu_a:# alu_b:# -> alu_add_carry_finish alu_a:1:R
/* alu_add_carry_finish: write final "#" behind the last bit */
alu_add_carry_finish          -> alu_revert alu_a:#:L alu_b::L

alu_add       alu_a:# alu_b:# -> alu_revert alu_a::L alu_b::L
// }

/* alu alu_s:sub {
* Subtraction: alu_a = alu_a - alu_b
* Sets reg_cond=1, if alu_a became negative
* Exits with state alu_revert.
*/

macro_alu_empty_it(alu_sub)
macro_alu_empty_it(alu_sub_carry)

alu alu_s:sub -> alu_sub alu_s:alu_finished:R
alu_sub alu_a:1 alu_b:1 -> alu_sub alu_a:0:R alu_b::R

alu_sub alu_a:1 alu_b:0 -> alu_sub alu_a:1:R alu_b::R
alu_sub alu_a:1 alu_b:# -> alu_sub alu_a:1:R alu_b::N

alu_sub alu_a:0 alu_b:0 -> alu_sub alu_a:0:R alu_b::R
alu_sub alu_a:0 alu_b:# -> alu_sub alu_a:0:R alu_b::N

alu_sub alu_a:0 alu_b:0 -> alu_sub alu_a:0:R alu_b::R
alu_sub alu_a:# alu_b:0 -> alu_empty_it alu_s:alu_sub alu_a:0:R alu_b::R

alu_sub alu_a:0 alu_b:1 -> alu_sub_carry alu_a:1:R alu_b::R reg_cond:1
alu_sub alu_a:# alu_b:1 -> alu_empty_it  alu_a:1:R alu_b::R reg_cond:1 alu_s:alu_sub_carry

alu_sub_carry alu_a:0 alu_b:0 -> alu_sub alu_a:1:R alu_b::R
alu_sub_carry alu_a:# alu_b:0 -> alu_empty_it alu_s:alu_sub alu_a:1:R alu_b::R
alu_sub_carry alu_a:0 alu_b:# -> alu_sub alu_a:1:R alu_b::N

alu_sub_carry alu_a:1 alu_b:0 -> alu_sub alu_a:0:R alu_b::R reg_cond:#
alu_sub_carry alu_a:1 alu_b:# -> alu_sub alu_a:0:R alu_b::N reg_cond:#

alu_sub_carry alu_a:0 alu_b:1 -> alu_sub_carry alu_a:0:R alu_b::R
alu_sub_carry alu_a:# alu_b:1 -> alu_empty_it alu_s:alu_sub_carry alu_a:0:R alu_b::R

alu_sub_carry alu_a:1 alu_b:1 -> alu_sub alu_a:1:R alu_b::R

alu_sub_carry alu_a:# alu_b:# -> alu_sub_carry_finish alu_a:1:R
alu_sub_carry_finish          -> alu_revert alu_a:#:L alu_b::L
alu_sub       alu_a:# alu_b:# -> alu_sub_cleanup_a alu_a::L alu_b::L
/* remove leading zeros */
alu_sub_cleanup_a alu_a:0 -> alu_sub_cleanup_a alu_a:#:L
alu_sub_cleanup_a -> alu_revert

// }

/* alu alu_s:eq {
 * Equals: reg_cond = (alu_a == alu_b) ? 1 : #
 * reg_cond is set to "1", iff alu_a and alu_b are equal
 * Exits with state alu_revert.
 */
alu alu_s:eq -> alu_equal reg_cond:# alu_s:alu_finished:R

alu_equal alu_a:1 alu_b:1 -> alu_equal alu_a::R alu_b::R
alu_equal alu_a:0 alu_b:0 -> alu_equal alu_a::R alu_b::R
alu_equal alu_a:1 alu_b:0 -> alu_revert reg_cond:#
alu_equal alu_a:0 alu_b:1 -> alu_revert reg_cond:#
alu_equal alu_a:#         -> alu_revert reg_cond:# alu_a::L
alu_equal alu_b:#         -> alu_revert reg_cond:# alu_b::L

alu_equal alu_a:# alu_b:# -> alu_revert alu_a::L alu_b::L reg_cond:1
// }

/* alu alu_s:cmp {
 * Compare: reg_cond = (alu_a == alu_b) ? # : (alu_a > alu_b) ? 1 : -1
 * Exits with state alu_revert.
 */
alu alu_s:cmp -> alu_cmp reg_cond:# alu_s:alu_finished:R

alu_cmp alu_a:1 alu_b:1 -> alu_cmp alu_a::R alu_b::R
alu_cmp alu_a:0 alu_b:0 -> alu_cmp alu_a::R alu_b::R
alu_cmp alu_a:1 alu_b:0 -> alu_cmp alu_a::R alu_b::R reg_cond:1
alu_cmp alu_a:0 alu_b:1 -> alu_cmp alu_a::R alu_b::R reg_cond:-1

alu_cmp alu_a:# alu_b:1 -> alu_revert reg_cond:-1 alu_a::L
alu_cmp alu_a:# alu_b:0 -> alu_revert reg_cond:-1 alu_a::L

alu_cmp alu_a:1 alu_b:# -> alu_revert reg_cond:1 alu_b::L
alu_cmp alu_a:0 alu_b:# -> alu_revert reg_cond:1 alu_b::L

alu_cmp alu_a:# alu_b:# -> alu_revert alu_a::L alu_b::L
// }

/* alu alu_s:inc {
 * Increment: alu_a += 1
 * Exits with state alu_a_revert.
 */
alu alu_s:inc -> alu_inc reg_cond:# alu_s:alu_finished:R

alu_inc alu_a:0 -> alu_a_revert alu_a:1
alu_inc alu_a:# -> alu_inc_finish  alu_a:1:R
alu_inc alu_a:1 -> alu_inc_carry alu_a:0:R

alu_inc_carry alu_a:0 -> alu_a_revert alu_a:1
alu_inc_carry alu_a:# -> alu_inc_finish alu_a:1:R
alu_inc_carry alu_a:1 -> alu_inc_carry alu_a:0:R

alu_inc_finish -> alu_a_revert  alu_a:#:L
// }

/* alu alu_s:dec {
 * Decrement: alu_a -= 1
 * Exits with state alu_a_revert.
 */
alu alu_s:dec -> alu_dec reg_cond:# alu_s:alu_finished:R

alu_dec alu_a:1 -> alu_dec_finish alu_a:0:R
alu_dec alu_a:# -> alu_a_revert  alu_a::L
alu_dec alu_a:0 -> alu_dec alu_a:1:R

alu_dec_finish alu_a:0 -> alu_a_revert
alu_dec_finish alu_a:1 -> alu_a_revert
alu_dec_finish alu_a:# -> alu_dec_finish2 alu_a::L
alu_dec_finish2 alu_a:0 -> alu_dec_finish2 alu_a:#:L
alu_dec_finish2 alu_a:# -> alu_dec_finish3 alu_a::R
alu_dec_finish3 -> alu alu_s:#:L alu_a:0
alu_dec_finish2 alu_a:1 -> alu_a_revert
// }

/* alu alu_s:not {
 * Invert: alu_a ^= 0b11...1
 * Exits with state alu_a_revert.
 */
alu alu_s:not -> alu_not reg_cond:# alu_s:alu_finished:R

alu_not alu_a:1 -> alu_not alu_a:0:R
alu_not alu_a:0 -> alu_not alu_a:1:R
alu_not alu_a:# -> alu_a_revert alu_a::L
// }

/* alu alu_s:xor {
 * Invert: alu_a ^= alu_b
 * Exits with state alu_a_revert.
 */
alu alu_s:xor -> alu_xor reg_cond:# alu_s:alu_finished:R

macro_alu_empty_it(alu_xor)

alu_xor alu_a:1 alu_b:1 -> alu_xor alu_a:0:R alu_b::R
alu_xor alu_a:0 alu_b:0 -> alu_xor alu_a:0:R alu_b::R
alu_xor alu_a:0 alu_b:1 -> alu_xor alu_a:1:R alu_b::R
alu_xor alu_a:1 alu_b:0 -> alu_xor alu_a:1:R alu_b::R
alu_xor alu_a:# alu_b:0 -> alu_empty_it alu_s:alu_xor alu_a:0:R alu_b::R
alu_xor alu_a:# alu_b:1 -> alu_empty_it alu_s:alu_xor alu_a:1:R alu_b::R
alu_xor alu_a:0 alu_b:# -> alu_xor alu_a:0:R
alu_xor alu_a:1 alu_b:# -> alu_xor alu_a:1:R
alu_xor alu_a:# alu_b:# -> alu_revert alu_a::L alu_b::L
// }

/* alu alu_s:and {
 * Invert: alu_a &= alu_b
 * Exits with state alu_a_revert.
 */
alu alu_s:and -> alu_and reg_cond:# alu_s:alu_finished:R

macro_alu_empty_it(alu_and)

alu_and alu_a:1 alu_b:1 -> alu_and alu_a:1:R alu_b::R
alu_and alu_a:0 alu_b:0 -> alu_and alu_a:0:R alu_b::R
alu_and alu_a:0 alu_b:1 -> alu_and alu_a:0:R alu_b::R
alu_and alu_a:1 alu_b:0 -> alu_and alu_a:0:R alu_b::R
alu_and alu_a:# alu_b:0 -> alu_empty_it alu_s:alu_and alu_a:0:R alu_b::R
alu_and alu_a:# alu_b:1 -> alu_empty_it alu_s:alu_and alu_a:0:R alu_b::R
alu_and alu_a:0 alu_b:# -> alu_and alu_a:0:R
alu_and alu_a:1 alu_b:# -> alu_and alu_a:0:R
alu_and alu_a:# alu_b:# -> alu_revert alu_a::L alu_b::L
// }
