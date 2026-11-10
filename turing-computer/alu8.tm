/* alu.tm, but for 8-bit numbers 
 * Supports working subtraction and overflow bit (reg_cond)
 */

// Entrypoint:
cpu cpu_s:alu8_add -> alu alu_s:add8
cpu cpu_s:alu8_sub -> alu alu_s:sub8
cpu cpu_s:alu8_inc -> alu alu_s:inc8
cpu cpu_s:alu8_dec -> alu alu_s:dec8

define macro_alu8_count_return(state) \
    alu8_count_return alu_s:state -> state alu_s:#

alu8_count count:# -> alu8_count_return count:1
alu8_count count:1 -> alu8_count_return count:2
alu8_count count:2 -> alu8_count_return count:3
alu8_count count:3 -> alu8_count_return count:4
alu8_count count:4 -> alu8_count_return count:5
alu8_count count:5 -> alu8_count_return count:6
alu8_count count:6 -> alu8_count_return count:7
alu8_count count:7 -> alu_revert alu_s:# alu_a::L alu_b::L count:#

/* alu alu_s:add8 {
 * Addition of 8 bits: alu_a = alu_a + alu_b
 * Sets reg_cond:1 if overflow occured
 * Exits with state alu_revert.
 */
macro_alu8_count_return(alu8_add)

alu alu_s:add8 -> alu8_add reg_cond:# count:# alu_s:alu_finished:R
/* reg_cond:# -> no carry bit */
alu8_add alu_a:0 alu_b:0 reg_cond:# -> alu8_count alu_s:alu8_add alu_a:0:R alu_b::R
alu8_add alu_a:0 alu_b:# reg_cond:# -> alu8_count alu_s:alu8_add alu_a:0:R alu_b::N
alu8_add alu_a:# alu_b:# reg_cond:# -> alu8_count alu_s:alu8_add alu_a:0:R alu_b::N
alu8_add alu_a:# alu_b:0 reg_cond:# -> alu8_count alu_s:alu8_add alu_a:0:R alu_b::R

alu8_add alu_a:0 alu_b:1 reg_cond:# -> alu8_count alu_s:alu8_add alu_a:1:R alu_b::R
alu8_add alu_a:# alu_b:1 reg_cond:# -> alu8_count alu_s:alu8_add alu_a:1:R alu_b::R

alu8_add alu_a:1 alu_b:0 reg_cond:# -> alu8_count alu_s:alu8_add alu_a:1:R alu_b::R
alu8_add alu_a:1 alu_b:# reg_cond:# -> alu8_count alu_s:alu8_add alu_a:1:R alu_b::N

alu8_add alu_a:1 alu_b:1 reg_cond:# -> alu8_count alu_s:alu8_add alu_a:0:R alu_b::R reg_cond:1

/* reg_cond:1 -> apply carry bit */
alu8_add alu_a:0 alu_b:0 reg_cond:1 -> alu8_count alu_s:alu8_add alu_a:1:R alu_b::R reg_cond:#
alu8_add alu_a:# alu_b:0 reg_cond:1 -> alu8_count alu_s:alu8_add alu_a:1:R alu_b::R reg_cond:#
alu8_add alu_a:0 alu_b:# reg_cond:1 -> alu8_count alu_s:alu8_add alu_a:1:R alu_b::N reg_cond:#
alu8_add alu_a:# alu_b:# reg_cond:1 -> alu8_count alu_s:alu8_add alu_a:1:R alu_b::N reg_cond:#

alu8_add alu_a:0 alu_b:1 reg_cond:1 -> alu8_count alu_s:alu8_add alu_a:0:R alu_b::R
alu8_add alu_a:# alu_b:1 reg_cond:1 -> alu8_count alu_s:alu8_add alu_a:0:R alu_b::R

alu8_add alu_a:1 alu_b:0 reg_cond:1 -> alu8_count alu_s:alu8_add alu_a:0:R alu_b::R
alu8_add alu_a:1 alu_b:# reg_cond:1 -> alu8_count alu_s:alu8_add alu_a:0:R alu_b::N

alu8_add alu_a:1 alu_b:1 reg_cond:1 -> alu8_count alu_s:alu8_add alu_a:1:R alu_b::R
// }

/* alu alu_s:sub8 {
* Subtraction of 8 bits: alu_a = alu_a - alu_b
* Sets reg_cond=1, if alu_a toggles sign
* Exits with state alu_revert.
*/

macro_alu8_count_return(alu8_sub)

/* reg_cond:# -> no carry bit */
alu alu_s:sub8 -> alu8_sub reg_cond:# count:# alu_s:alu_finished:R

alu8_sub alu_a:1 alu_b:1 reg_cond:# -> alu8_count alu_s:alu8_sub alu_a:0:R alu_b::R

alu8_sub alu_a:1 alu_b:0 reg_cond:# -> alu8_count alu_s:alu8_sub alu_a:1:R alu_b::R
alu8_sub alu_a:1 alu_b:# reg_cond:# -> alu8_count alu_s:alu8_sub alu_a:1:R alu_b::N

alu8_sub alu_a:0 alu_b:0 reg_cond:# -> alu8_count alu_s:alu8_sub alu_a:0:R alu_b::R
alu8_sub alu_a:# alu_b:0 reg_cond:# -> alu8_count alu_s:alu8_sub alu_a:0:R alu_b::R
alu8_sub alu_a:0 alu_b:# reg_cond:# -> alu8_count alu_s:alu8_sub alu_a:0:R alu_b::N
alu8_sub alu_a:# alu_b:# reg_cond:# -> alu8_count alu_s:alu8_sub alu_a:0:R alu_b::N

alu8_sub alu_a:0 alu_b:1 reg_cond:# -> alu8_count alu_s:alu8_sub alu_a:1:R alu_b::R reg_cond:1
alu8_sub alu_a:# alu_b:1 reg_cond:# -> alu8_count alu_s:alu8_sub alu_a:1:R alu_b::R reg_cond:1

/* reg_cond:1 -> apply carry bit */
alu8_sub alu_a:1 alu_b:1 reg_cond:1 -> alu8_count alu_s:alu8_sub alu_a:1:R alu_b::R

alu8_sub alu_a:1 alu_b:0 reg_cond:1 -> alu8_count alu_s:alu8_sub alu_a:0:R alu_b::R reg_cond:#
alu8_sub alu_a:1 alu_b:# reg_cond:1 -> alu8_count alu_s:alu8_sub alu_a:0:R alu_b::N reg_cond:#

alu8_sub alu_a:0 alu_b:0 reg_cond:1 -> alu8_count alu_s:alu8_sub alu_a:1:R alu_b::R reg_cond:#
alu8_sub alu_a:# alu_b:0 reg_cond:1 -> alu8_count alu_s:alu8_sub alu_a:1:R alu_b::R reg_cond:#
alu8_sub alu_a:0 alu_b:# reg_cond:1 -> alu8_count alu_s:alu8_sub alu_a:1:R alu_b::N reg_cond:#
alu8_sub alu_a:# alu_b:# reg_cond:1 -> alu8_count alu_s:alu8_sub alu_a:1:R alu_b::N reg_cond:#

alu8_sub alu_a:0 alu_b:1 reg_cond:1 -> alu8_count alu_s:alu8_sub alu_a:0:R alu_b::R
alu8_sub alu_a:# alu_b:1 reg_cond:1 -> alu8_count alu_s:alu8_sub alu_a:0:R alu_b::R

// }

/* alu alu_s:inc {
 * Increment: alu_a += 1
 * Exits with state alu_a_revert.
 */
/*
alu alu_s:inc8 -> alu8_inc count:# reg_cond:# alu_s:alu_finished:R

alu8_inc alu_a:0 -> alu8_count alu_s:alu_a_revert alu_a:1
alu8_inc alu_a:# -> alu8_count alu_s:alu_inc_finish  alu_a:1:R
alu8_inc alu_a:1 -> alu8_count alu_s:alu_inc_carry alu_a:0:R

alu8_inc_carry alu_a:0 -> alu8_count alu_s:alu_a_revert alu_a:1
alu8_inc_carry alu_a:# -> alu8_count alu_s:alu_inc_finish alu_a:1:R
alu8_inc_carry alu_a:1 -> alu8_count alu_s:alu_inc_carry alu_a:0:R

alu_inc_finish -> alu_a_revert  alu_a:#:L
*/
// }

/* alu alu_s:dec {
 * Decrement: alu_a -= 1
 * Exits with state alu_a_revert.
 */
 /*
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
*/
// }
