# RAM: a big chunk of memory

# ram_goto: absolute address is present in tape ram_a and requires conversion to relative offset using current ram address.
cpu cpu_s:ram_goto -> ram_cmp_addr count:#

ram_cmp_addr -> cpu cpu_s:bus_copy bus_param:ram_a:L

# ram_goto: copy ram_addr to alu_b and ram_a to alu_a.
ram_calc_offset count:1 -> ram_calc_offset bus_param:alu_b:L cpu_s:ram_prep_calc_offset:R
ram_calc_offset count:2 -> cpu cpu_s:bus_copy
cpu cpu_s:ram_prep_calc_offset -> ram_calc_offset count:3 cpu_s:ram_subtract_offset:R bus_param:ram_a:R
ram_calc_offset count:3 -> cpu bus_param:alu_a:L cpu_s:bus_copy
# Then subtract: alu_a -= alu_b
cpu cpu_s:ram_subtract_offset -> ram_subtract_offset cpu_s:ram_finish_calc_offset:R
ram_subtract_offset -> cpu cpu_s:alu_sub

# Write result back to ram_a
cpu cpu_s:ram_finish_calc_offset -> ram_finish_calc_offset count:1 cpu_s:ram_search:R bus_param:alu_a:R
ram_finish_calc_offset count:1 -> cpu bus_param:ram_a:L cpu_s:bus_copy
cpu cpu_s:ram_search -> ram_search


TODO: alu_add / alu_sub should mark in reg_cond whether result changed sign
ram_search ram_addr:; -> TODO
ram_calc_offset ram_addr:; -> ram_calc_offset ram_addr::R
ram_calc_offset -> ram_calc_offset bus_param:ram_a:L cpu_s:alu_sub
