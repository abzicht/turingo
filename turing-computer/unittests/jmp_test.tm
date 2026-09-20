include cpu.tm
program:;:L
program:LABEL_FINISHED:L
program:label:L
program:;:L
program:LABEL_X:L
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
program:LABEL_X:L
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

jmp_register_label(LABEL_X)
jmp_register_label(LABEL_FINISHED)

main -> cpu

cpu cpu_s:return -> term
term
