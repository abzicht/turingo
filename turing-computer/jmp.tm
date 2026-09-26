/* Jump to a given label in the program {
 * - Label to jump to must be set in jmp_label.
 * - For custom labels, a dedicated "match" transition must be added to state
 *   jmp_search.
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
