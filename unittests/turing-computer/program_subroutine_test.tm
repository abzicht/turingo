/*
 * Unittest for instructions JSRR and RET.
 * "main_routine" guesses a secret 8-bit value known and verified by subroutine
 * "unlock".
 */
include cpu.tm
include asm.tm

cpu_s:term:R

asm_label(finish)

    asm_ret
    asm_label(unlock_finish)
    asm_ldv1(reg_a, 1)
    asm_brrz(unlock_finish)
    asm_eq(reg_b, reg_d)
    asm_ldv8(reg_d, 0, 0, 0, 0, 0, 0, 0, 0)
    asm_xor(reg_a, reg_b)
    asm_ldv8(reg_b, 1, 0, 0, 1, 1, 0, 0, 0)
asm_label(unlock)

    asm_jmp(reg_b)
    asm_ldv2(reg_b, 0, 1)
    asm_add8(reg_b, reg_a)
    asm_ldv1(reg_b, 1)
    asm_brrp(finish)
    asm_eq(reg_a, reg_b)
    asm_ldv1(reg_b, 1)
    asm_jsrr(reg_c)
    asm_ldv4(reg_c, 1, 1, 0, 1)
    asm_ldv8(reg_a, 0, 0, 0, 0, 0, 0, 0, 0)
asm_label(main_routine)

asm_start
term

cpu cpu_s:term -> assert_reg_a count:#
assert_reg_a count:# reg_a:1 -> assert_reg_a count:1 reg_a::R
assert_reg_a count:1 reg_a:# -> assert_reg_a count:2 reg_a::R
assert_reg_a count:2 reg_a:0 -> assert_reg_a count:3 reg_a::R
assert_reg_a count:3 reg_a:1 -> assert_reg_a count:4 reg_a::R
assert_reg_a count:4 reg_a:1 -> assert_reg_a count:5 reg_a::R
assert_reg_a count:5 reg_a:0 -> assert_reg_a count:6 reg_a::R
assert_reg_a count:6 reg_a:0 -> assert_reg_a count:7 reg_a::R
assert_reg_a count:7 reg_a:0 -> term
