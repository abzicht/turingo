/* States:
 * cpu: main state. Nearly everything else is a sub state
 * Tapes:
 * cpu_s: Primary sub state. Tape records current CPU state
 * cpu_ins: Current instruction
 */

include alu.tm
include bus.tm
include cpu_pc.tm
include cpu_register.tm
include jmp.tm
include load.tm
include program.tm
include ram.tm
include store.tm
include str.tm
include str_hex.tm
include tapes.tm


/* instruction TODO:
 * see LC-3
 * program ins cmp compare
 * instruction load ld / set st for writing to ram
 * add "#" to include, define, and undef
 * bus_copy_n, bus_nset
 * Implement sti such that it loads address from register
 implement dec and cmp for single register without using alu. To be used by
 bus_copy_n.tm
 * Then implement ldn to load n bytes from ram.
 */
