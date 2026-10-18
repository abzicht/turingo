/* Jump to a given label in the program {
 * - Label to jump to must be set in jmp_label.
 * - For custom labels, a dedicated "match" transition must be added to state
 *   jmp_search (cf. macro jmp_register_label).
 * - cpu_ins must be either jmpl or jmpr. The former jumps to any matching label that is
 *   to the left in tape "program". The latter does the same for all labels to
 *   the right in tape "program".
 * Entrypoint
 */
cpu cpu_s:jmp_search_label -> jmp_search jmp_s:#

jmp_search cpu_ins:jmpl -> jmp_search program::L
jmp_search cpu_ins:jmpr -> jmp_search program::R

jmp_search cpu_ins:jmpl program:; -> cpu_pc_dec cpu_s:jmp_pc_return:R program::L
jmp_search cpu_ins:jmpr program:; -> cpu_pc_inc cpu_s:jmp_pc_return:R program::R
cpu cpu_s:jmp_pc_return -> jmp_search

// jmp_s:skip: Skips whatever value is in program. Useful for skipping matches
// that turn out as not being a valid label instruction.
jmp_search cpu_ins:jmpl jmp_s:skip -> jmp_search program::L jmp_s:#
jmp_search cpu_ins:jmpr jmp_s:skip -> jmp_search program::R jmp_s:#

// Value matches. Test, if it is preceded by "label"
jmp_found program:label -> jmp_assert_ins program::L
// Not preceded by "label", so ignore this.
jmp_found -> jmp_search jmp_s:skip program::R
// Value matches. Test, if "label" is indeed the instruction (";" must precede it)
jmp_assert_ins cpu_ins:jmpl program:; -> jmp_is_ins program::R
jmp_assert_ins cpu_ins:jmpr program:; -> jmp_is_ins program::R
// "label" is not a valid instruction. Ignore it
jmp_assert_ins -> jmp_is_not_ins program::R
jmp_is_not_ins -> jmp_search jmp_s:skip program::R

jmp_is_ins jmp_s:#         program:label -> jmp_is_ins program::R jmp_s:skip_label
jmp_is_ins jmp_s:skip_label -> jmp_finish program::R jmp_s:#

// Return
jmp_finish program:;     -> cpu_pc_inc cpu_s:program_read_ins:R cpu_ins:# jmp_label:# jmp_s:# reg_cond:# program::R
// }

/* Preproc {
 * All programs that specify custom labels must register them as additional
 * transitions. This enables jmp.tm to be able to search for them.
 * For every instruction "label LABEL_X ;" in the program tape, call the macro
 * jmp_register_label(LABEL_X).
 */
define jmp_register_label(label_name) \
    cpu cpu_s:jmp_read_label program:label_name -> cpu cpu_s:jmp_search_label jmp_label:label_name \
    jmp_search jmp_s:# jmp_label:label_name program:label_name -> jmp_found program::L
// }

/* Jump to a given address in the program {
 * - Address to jump to must be set in jmp_address.
 * - Modifies location in tape program, until reg_pc matches jmp_address
 * Entrypoint:
 */
cpu cpu_s:jmp_to_address -> jmp_pc jmp_s:#

// dir = cmp jmp_address, reg_pc ? R : L
jmp_pc -> jmp_pc_cmp count:# cpu_s:jmp_copy_pc_finished:R

// copy reg_pc to alu_a and jmp_address to alu_a
jmp_pc_cmp count:# -> cpu cpu_s:bus_copy bus_from:reg_pc bus_to:alu_a
cpu cpu_s:jmp_copy_pc_finished -> jmp_pc_cmp count:1 cpu_s:jmp_copy_addr_finished:R
jmp_pc_cmp count:1 -> cpu cpu_s:bus_copy bus_from:jmp_address bus_to:alu_b
cpu cpu_s:jmp_copy_addr_finished -> jmp_pc_cmp count:2

// cmp alu_a, alu_b
jmp_pc_cmp count:2 -> jmp_pc_cmp count:3 cpu_s:jmp_cmp_finished:R
jmp_pc_cmp count:3 -> cpu cpu_s:alu_cmp
cpu cpu_s:jmp_cmp_finished -> jmp_pc_cmp count:4
// if equal, we are at the correct address
jmp_pc_cmp count:4 reg_cond:#  -> jmp_pc_apply count:# reg_cond:# cpu_s:jmp_copy_pc_back_finished:R
jmp_pc_apply -> cpu cpu_s:bus_copy bus_from:alu_a bus_to:reg_pc
// return to program
cpu cpu_s:jmp_copy_pc_back_finished -> jmp_pc_finished
// else, we must move to a given direction based on the cmp result
jmp_pc_cmp count:4 reg_cond:1  -> jmp_pc_walk jmp_dir:left  count:# reg_cond:#
jmp_pc_cmp count:4 reg_cond:-1 -> jmp_pc_walk jmp_dir:right count:# reg_cond:#

jmp_pc_walk count:# -> jmp_pc_walk count:1 cpu_s:jmp_pc_incdec_finished:R
// move left and increment alu_a
jmp_pc_walk count:1 jmp_dir:right program:; -> cpu cpu_s:alu_inc program::R
jmp_pc_walk count:1 jmp_dir:right -> jmp_pc_walk program::R
// move right and decrement alu_a
jmp_pc_walk count:1 jmp_dir:left program:; -> cpu cpu_s:alu_dec program::L
jmp_pc_walk count:1 jmp_dir:left -> jmp_pc_walk program::L
// afterwards, compare ram_a and ram_addr again
cpu cpu_s:jmp_pc_incdec_finished -> jmp_pc_cmp count:2

/* We found the instruction that matches the program counter. Go to start of instruction */
jmp_pc_finished -> jmp_pc_finished program::L
jmp_pc_finished program:; -> cpu cpu_s:program_read_ins program::R cpu_ins:#
// }
