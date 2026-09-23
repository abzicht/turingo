include cpu.tm


ram_addr:1:L
ram_addr:0:L
ram_addr:0:L
ram_addr:0:L
ram_addr:0

ram_a:1:L
ram_a:0

cpu_s:term:R

main -> cpu cpu_s:ram_goto

cpu cpu_s:term -> term

term
