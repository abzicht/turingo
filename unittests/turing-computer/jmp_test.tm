include cpu.tm

/* Test jmp to labels
 * Program represents a loop that increments reg_a until it matches reg_c and
 * then exits the loop.

 * Program:
 * add reg_b reg_a;
 * label LABEL_LOOP;
 * add reg_b reg_a;
 * eq reg_a reg_c;
 * brrp LABEL_FINISHED;
 * jmpl LABEL_LOOP;
 * label LABEL_FINISHED;
 */
program:;:L
program:LABEL_FINISHED:L
program:label:L
program:;:L
program:LABEL_LOOP:L
program:jmpl:L
program:;:L
program:LABEL_FINISHED:L
program:brrp:L
program:;:L
program:reg_c:L
program:reg_a:L
program:eq:L
program:;:L
program:reg_a:L
program:reg_b:L
program:add:L
program:;:L
program:LABEL_LOOP:L
program:label:L
program:;:L
program:reg_a:L
program:reg_b:L
program:add


reg_a:0
reg_b:1

reg_c:1:L
reg_c:0:L
reg_c:0:L
reg_c:0

cpu_s:return:R
cpu_s:program_read_ins

jmp_register_label(LABEL_LOOP)
jmp_register_label(LABEL_FINISHED)

main -> cpu

cpu cpu_s:return -> term
term
