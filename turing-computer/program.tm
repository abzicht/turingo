/* Tapes:
 * program: Instructions, separated by placeholder ";"
 * Entrypoint: cpu cpu_s:program_read_ins.
 * In case of program having an empty cell, revert to the previous state in
 * cpu_s.
 */
cpu cpu_s:program_read_ins cpu_ins:# program:# -> cpu cpu_s::L

// Skip ";" if no instruction is currently set
cpu cpu_s:program_read_ins cpu_ins:# program:; -> cpu_pc_inc cpu_s::R program::R

/* Generic helper: Store program_finish_ins in cpu_s and move tape head to the
 * right. Then run the currently set instruction of cpu_ins
 * Handler should then define a transition for cpu cpu_s:program_finish_ins cpu_ins:...
 */
cpu cpu_s:program_exec_ins -> cpu_exec_ins cpu_s:program_finish_ins:R
cpu_exec_ins cpu_ins:add  -> cpu cpu_s:alu_add
cpu_exec_ins cpu_ins:add8 -> cpu cpu_s:alu8_add
cpu_exec_ins cpu_ins:sub  -> cpu cpu_s:alu_sub
cpu_exec_ins cpu_ins:sub8 -> cpu cpu_s:alu8_sub
cpu_exec_ins cpu_ins:xor  -> cpu cpu_s:alu_xor
cpu_exec_ins cpu_ins:eq   -> cpu cpu_s:alu_eq
cpu_exec_ins cpu_ins:cmp  -> cpu cpu_s:alu_cmp
cpu_exec_ins cpu_ins:not  -> cpu cpu_s:alu_not
cpu_exec_ins cpu_ins:ldv  -> cpu cpu_s:ldv
cpu_exec_ins cpu_ins:ldi  -> cpu cpu_s:ldi
cpu_exec_ins cpu_ins:sta  -> cpu cpu_s:sta
cpu_exec_ins cpu_ins:sti  -> cpu cpu_s:sti

cpu_helper_copy -> cpu cpu_s:bus_copy

/* ALU { { { */
/* macro for instructions that write values to alu_b and alu_a and write back
 * from alu_a */
define macro_program_ins_alu_b_alu_a(instruction, tape) \
    cpu cpu_s:program_read_ins   program:instruction -> cpu cpu_ins:instruction cpu_s:program_read_alu_b program::R \
    cpu cpu_s:program_read_alu_b program:tape -> cpu_helper_copy cpu_s:program_read_alu_a:R bus_from:tape bus_to:alu_b program::R \
    cpu cpu_s:program_read_alu_a program:tape -> cpu_helper_copy cpu_s:program_exec_ins:R bus_from:tape bus_to:alu_a \
    cpu cpu_s:program_finish_ins program:tape cpu_ins:instruction -> cpu_helper_copy cpu_s:program_finish_ins_2:R bus_from:alu_a bus_to:tape \
    cpu cpu_s:program_finish_ins_2 cpu_ins:instruction -> cpu cpu_s:program_read_ins program::R cpu_ins:#

/* macro for instructions that write a to alu_a and write back from alu_a */
define macro_program_ins_alu_a(instruction, tape) \
    cpu cpu_s:program_read_ins   program:instruction -> cpu cpu_ins:instruction cpu_s:program_read_alu_a program::R \
    cpu cpu_s:program_read_alu_a program:tape -> cpu_helper_copy cpu_s:program_exec_ins:R bus_from:tape bus_to:alu_a \
    cpu cpu_s:program_finish_ins program:tape cpu_ins:instruction -> cpu_helper_copy cpu_s:program_finish_ins_2:R bus_from:alu_a bus_to:tape \
    cpu cpu_s:program_finish_ins_2 cpu_ins:instruction -> cpu cpu_s:program_read_ins program::R cpu_ins:#

// Read instruction ADD/SUB/XOR {
// Syntax: "add b a ;" = "a <- b + a"
//         "sub b a ;" = "a <- a - b"
//         "xor b a ;" = "a <- a ^ b"

define macro_program_addsubxor(tape) \
    macro_program_ins_alu_b_alu_a(add, tape) \
    macro_program_ins_alu_b_alu_a(add8, tape) \
    macro_program_ins_alu_b_alu_a(sub, tape) \
    macro_program_ins_alu_b_alu_a(sub8, tape) \
    macro_program_ins_alu_b_alu_a(xor, tape)
// }

// Read instruction NOT {
// Syntax: "not a ;" = "a <- !a "
cpu cpu_s:program_read_ins program:not -> cpu cpu_ins:not cpu_s:program_read_alu_a program::R
define macro_program_not(tape) \
    macro_program_ins_alu_a(not, tape)
// }

// Read instruction XOR {
// Syntax: "xor b a ;" = "a <- (a ^ b)"
cpu cpu_s:program_read_ins program:xor -> cpu cpu_ins:xor cpu_s:program_read_alu_b program::R
// }

// Read instruction EQ {
// Syntax: "eq b a ;" = "reg_cond <- (a == b) ? 1 : 0"
cpu cpu_s:program_read_ins program:eq -> cpu cpu_ins:eq cpu_s:program_read_alu_b program::R
cpu cpu_s:program_finish_ins cpu_ins:eq -> cpu cpu_s:program_read_ins program::R cpu_ins:#
// }

// Read instruction CMP {
// Syntax: "cmp b a ;" = "reg_cond <- (a == b) ? 0 : (a > b) ? 1 : -1"
cpu cpu_s:program_read_ins program:cmp -> cpu cpu_ins:cmp cpu_s:program_read_alu_b program::R
cpu cpu_s:program_finish_ins cpu_ins:cmp -> cpu cpu_s:program_read_ins program::R cpu_ins:#
// }

/* } } } ALU */

/* Branch { { { */

/* Address-based jumps { */

// Read instruction BRz/BRp {
// Branch to address (similar to jmp) depending on current value of reg_cond
// Syntax: "brz reg_b ;"
// Jumps to program counter value stored in reg_b, if reg_cond is zero.
// (z: zero(=#), p: positive(=1)).
define macro_cpu_branch_entry(branch_ins, cond_val, cpu_ins_val) \
    cpu cpu_s:program_read_ins program:branch_ins reg_cond:cond_val -> cpu_jmp_read_reg cpu_ins:jmp cpu_s::R program::R \
    cpu cpu_s:program_read_ins program:branch_ins                   -> cpu reg_cond:# cpu_ins:skip_label program::R
macro_cpu_branch_entry(brp, 1, jmp)
macro_cpu_branch_entry(brz, #, jmp)
undef macro_cpu_branch_entry
// }

/* Read instruction JMP {
 * Syntax: "jmp reg_a ;"
 * Jump to address (program counter) given in register.
 */
cpu cpu_s:program_read_ins program:jmp -> cpu_jmp_read_reg cpu_ins:jmp cpu_s::R program::R

define macro_program_jmp(tape) \
    cpu_jmp_read_reg program:tape -> cpu_helper_copy cpu_s:jmp_to_address:R bus_from:tape bus_to:jmp_address
// }

/* Read instruction JSRR {
 * Syntax: "jsrr reg_a ;"
 * Store current program counter (reg_pc) internally in tape pc_stack and jump to address given
 * in register.
 * Use RET to retrieve previously stored program counter and jump "back" to it.
 * May be used recursively as reg_pc is treated as a stack.
 */
cpu cpu_s:program_read_ins program:jsrr -> cpu_pc_stack_cleanup cpu_ins:jsrr program::R
cpu_pc_stack_cleanup pc_stack:0 -> cpu_pc_stack_cleanup pc_stack::R
cpu_pc_stack_cleanup pc_stack:1 -> cpu_pc_stack_cleanup pc_stack::R
cpu_pc_stack_cleanup pc_stack:# -> cpu_helper_copy pc_stack::R cpu_s:jsrr_pc_stored:R bus_from:reg_pc bus_to:pc_stack
/* reuse transitions from JMP  */
cpu cpu_s:jsrr_pc_stored cpu_ins:jsrr -> cpu_jmp_read_reg cpu_s:program_read_ins:R
/* } */

/* Read instruction RET {
 * Syntax: "RET ;"
 * Restore current program counter (reg_pc) from tape pc_stack.
 * Code execution is continued with the instruction that immediately follows the given
 * program counter.
 */
/* copy value in pc_stack */
cpu cpu_s:program_read_ins program:ret -> cpu_helper_copy cpu_ins:ret cpu_s:ret_jmp_addr_stored:R bus_from:pc_stack bus_to:jmp_address
/* go to previous value in pc_stack */
cpu cpu_ins:ret cpu_s:ret_jmp_addr_stored -> cpu_pc_stack_revert_pre cpu_s:ret_finish:R pc_stack::L
/* going left once means pc_stack cell MUST be empty. HALT, if this is not the
 * case */
cpu_pc_stack_revert_pre pc_stack:# -> cpu_pc_stack_revert pc_stack::L
/* go left, until another empty cell is reached. Then, we are done and can
 * perform the jump */
cpu_pc_stack_revert pc_stack:0 -> cpu_pc_stack_revert pc_stack::L
cpu_pc_stack_revert pc_stack:1 -> cpu_pc_stack_revert pc_stack::L
cpu_pc_stack_revert pc_stack:# -> cpu cpu_s:jmp_to_address

/* jmp is finished. go to instruction AFTER program counter*/
cpu cpu_s:ret_finish -> cpu program::R
cpu cpu_s:ret_finish program:; -> cpu cpu_s:program_read_ins cpu_ins:#
/* } */

/* } Address-based jumps */

/* Label-based jumps { */

// Read instruction BRlz/BRrz/BRlp/BRrp {
// Syntax: "brlz label ;"
// Branch left or right (similar to jmp) depending on current value of reg_cond
// (z: zero(=#), p: positive(=1)).
define macro_cpu_branch_lr_entry(branch_ins, cond_val, cpu_ins_val) \
    cpu cpu_s:program_read_ins program:branch_ins reg_cond:cond_val -> cpu cpu_ins:cpu_ins_val cpu_s:jmp_read_label program::R \
    cpu cpu_s:program_read_ins program:branch_ins                   -> cpu reg_cond:# cpu_ins:skip_label program::R
macro_cpu_branch_lr_entry(brlp, 1, jmpl)
macro_cpu_branch_lr_entry(brrp, 1, jmpr)
macro_cpu_branch_lr_entry(brlz, #, jmpl)
macro_cpu_branch_lr_entry(brrz, #, jmpr)
undef macro_cpu_branch_lr_entry
// }

// jmpl: jump to label, searching label in left direction {
cpu cpu_s:program_read_ins program:jmpl -> cpu cpu_ins:jmpl cpu_s:jmp_read_label program::R
// }
// jmpr: jump to label, searching label in right direction {
cpu cpu_s:program_read_ins program:jmpr -> cpu cpu_ins:jmpr cpu_s:jmp_read_label program::R
// }

/* Read label {
 * Syntax: label LABEL ;
 * LABEL may be any string.
 * Labels are actually being ignored within this state. They are only relevant
 * when reading e.g. Call / Jmp instructions.
 * For Call / Jmp to work, dedicated transitions must be defined for all labels.
 */
cpu cpu_s:program_read_ins program:label -> cpu cpu_ins:skip_label program::R
// skip the label value
cpu cpu_s:program_read_ins cpu_ins:skip_label -> cpu cpu_ins:# program::R
// Expect ";" thereafter
// }

/* } Label-based jumps */

/* } } } Branch */

/* RAM { { { */
// Read instruction LDV {
// Syntax: LDV tape_x [01]+ ;
// Loads binary number into tape "tape_x"
cpu cpu_s:program_read_ins program:ldv -> cpu cpu_ins:ldv cpu_s:program_read_ldv_reg program::R

define macro_program_ldv(register) \
    macro_load_ldv_reg(register) \
    cpu cpu_s:program_read_ldv_reg program:register -> cpu cpu_s:program_exec_ins load_to:register program::R

cpu cpu_s:program_finish_ins cpu_ins:ldv -> cpu cpu_s:program_read_ins program::R cpu_ins:# reg_cond:#
// }

// Read instruction LDI {
// Syntax: LDI reg_ram_addr reg_length reg_dst;
// Loads binary "reg_length" bits from RAM to reg_dst.
cpu cpu_s:program_read_ins program:ldi -> cpu cpu_ins:ldi cpu_s:program_exec_ins program::R
define macro_program_ldi(register) \
    macro_load_ldi_reg(register)

cpu cpu_s:program_finish_ins cpu_ins:ldi -> cpu cpu_s:program_read_ins program::R cpu_ins:# reg_cond:#
// }

// Read instruction STA {
// Syntax: STA tape_x [01]+ ;
// Writes binary number from tape "tape_x" to given binary address in RAM.
cpu cpu_s:program_read_ins program:sta -> cpu cpu_ins:sta cpu_s:program_read_sta_reg program::R

define macro_program_sta(register) \
    cpu cpu_s:program_read_sta_reg program:register -> cpu cpu_s:program_exec_ins store_from:register program::R

cpu cpu_s:program_finish_ins cpu_ins:sta -> cpu cpu_s:program_read_ins program::R cpu_ins:# reg_cond:#
// }

// Read instruction STI {
// Syntax: STI tape_x tape_y ;
// Writes binary number from tape "tape_x" to RAM at a binary address stored in
// "tape_y" (store indirect).
cpu cpu_s:program_read_ins program:sti -> cpu cpu_ins:sti cpu_s:program_read_sti_reg program::R

define macro_program_sti(register) \
    cpu cpu_s:program_read_sti_reg program:register -> cpu cpu_s:program_read_sti_addr store_from:register program::R \
    cpu cpu_s:program_read_sti_addr program:register -> cpu cpu_s:program_exec_ins store_addr:register

cpu cpu_s:program_finish_ins cpu_ins:sti -> cpu cpu_s:program_read_ins program::R cpu_ins:# reg_cond:#
// }

/* } } } RAM */
