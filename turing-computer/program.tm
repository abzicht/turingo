# Tapes:
# program: Instructions, separated by placeholder ";"

# Cleanup cpu_ins_param tape {
cpu cpu_s:prepare_ins cpu_ins_param:reg_a -> cpu cpu_ins_param::L
cpu cpu_s:prepare_ins cpu_ins_param:reg_b -> cpu cpu_ins_param::L
cpu cpu_s:prepare_ins cpu_ins_param:#     -> cpu cpu_ins_param::R cpu_s:execute_ins
# }

# Execute CPU instruction ADD {
cpu cpu_s:execute_ins cpu_ins:add -> cpu cpu_s:execute_add
# }

# Read instruction ADD {
cpu cpu_s:program_read_ins program:add               -> cpu cpu_ins:add           program::R
cpu cpu_s:program_read_ins cpu_ins:add program:reg_a -> cpu cpu_ins_param:reg_a:R program::R
cpu cpu_s:program_read_ins cpu_ins:add program:reg_b -> cpu cpu_ins_param:reg_b:R program::R
cpu cpu_s:program_read_ins cpu_ins:add program:;     -> cpu cpu_ins_param:L cpu_s:prepare_ins program::R
# }
