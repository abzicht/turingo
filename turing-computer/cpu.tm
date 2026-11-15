/* States:
 * cpu: main state. Nearly everything else is a sub state
 * Tapes:
 * cpu_s: Primary sub state. Tape records current CPU state
 * cpu_ins: Current instruction
 */

include alu.tm
include alu8.tm
include bus.tm
include bus_copy_n.tm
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
 * add "#" to include, define, and undef
 *
 * add ins JSR (store PC in reg) and RET (load PC from reg).
 *
 * To fix sub: remove it for n-bit.
 * Add add/sub for 16 / 32 bit.
 * Add ldv8/16/32 for loading corresponding number of bits?
 * - nah, write 8/16/32 to reg and use ldi.
 *
 *
 * Add web-based graph visualizer?
 * - should tie together strong / weak states based on their transitions.
 * Add hierarchical graph (based on prefix):
 * - should show transitions on a high level (from cpu to alu, from ram to alu, etc.)
 */
