/*
 * Programs may use macro calls rather than a separate host-side assembler. Each
 * macro writes one instruction, in reverse, to the program tape; after all
 * expansion the program head is positioned on its first opcode.  Numbers are
 * little-endian bit lists: LDI4(R0, 1, 0, 0, 0) loads decimal 1.
 */

/*
 * Perform finalizing steps on program tape and register transition for
 * running the program
 */
define asm_start \
    program:#:R \
    main -> cpu cpu_s:program_read_ins

/* Arithmetic and comparison.
 * asm_add(src, dst) implements dst = dst + src;
 * asm_sub(src, dst) implements dst = dst - src;
 * asm_eq sets the condition code.
 */
define asm_add(source, destination) \
    program:;:L \
    program:destination:L \
    program:source:L \
    program:add:L
define asm_add8(source, destination) \
    program:;:L \
    program:destination:L \
    program:source:L \
    program:add8:L

define asm_sub(source, destination) \
    program:;:L \
    program:destination:L \
    program:source:L \
    program:sub:L

define asm_sub8(source, destination) \
    program:;:L \
    program:destination:L \
    program:source:L \
    program:sub8:L

define asm_xor(source, destination) \
    program:;:L \
    program:destination:L \
    program:source:L \
    program:xor:L

define asm_not(source) \
    program:;:L \
    program:source:L \
    program:not:L

define asm_eq(left, right) \
    program:;:L \
    program:right:L \
    program:left:L \
    program:eq:L

define asm_cmp(left, right) \
    program:;:L \
    program:right:L \
    program:left:L \
    program:cmp:L

// Immediate loads. Bits are listed least significant first.
define asm_ldv1(destination, b0) \
    program:;:L \
    program:b0:L \
    program:destination:L \
    program:ldv:L

define asm_ldv2(destination, b0, b1) \
    program:;:L \
    program:b1:L \
    program:b0:L \
    program:destination:L \
    program:ldv:L

define asm_ldv3(destination, b0, b1, b2) \
    program:;:L \
    program:b2:L \
    program:b1:L \
    program:b0:L \
    program:destination:L \
    program:ldv:L

define asm_ldv4(destination, b0, b1, b2, b3) \
    program:;:L \
    program:b3:L \
    program:b2:L \
    program:b1:L \
    program:b0:L \
    program:destination:L \
    program:ldv:L

define asm_ldv8(destination, b0, b1, b2, b3, b4, b5, b6, b7) \
    program:;:L \
    program:b7:L \
    program:b6:L \
    program:b5:L \
    program:b4:L \
    program:b3:L \
    program:b2:L \
    program:b1:L \
    program:b0:L \
    program:destination:L \
    program:ldv:L

// Indirect load of a given number of bits from a RAM address.
define asm_ldi(ram_addr, length, destination) \
    program:;:L \
    program:destination:L \
    program:length:L \
    program:ram_addr:L \
    program:ldi:L

/* asm_sta stores a register at a literal binary address.
 * asm_sti stores it at the address held in another register.
 * Address bits are least significant first.
 */
define asm_sta2(source, a0, a1) \
    program:;:L \
    program:a1:L \
    program:a0:L \
    program:source:L \
    program:sta:L

define asm_sta4(source, a0, a1, a2, a3) \
    program:;:L \
    program:a3:L \
    program:a2:L \
    program:a1:L \
    program:a0:L \
    program:source:L \
    program:sta:L

define asm_sti(source, address) \
    program:;:L \
    program:address:L \
    program:source:L \
    program:sti:L

/* Labels and conditional branches.
 * asm_label also registers the matcher required by the tape-level jump
 * implementation.
*/
define asm_label(name) \
    jmp_register_label(name) \
    program:;:L \
    program:name:L \
    program:label:L

define asm_jmp(reg) \
    program:;:L \
    program:reg:L \
    program:jmp:L
define asm_jmpl(name) \
    program:;:L \
    program:name:L \
    program:jmpl:L
define asm_jmpr(name) \
    program:;:L \
    program:name:L \
    program:jmpr:L

define asm_brlp(name) \
    program:;:L \
    program:name:L \
    program:brlp:L

define asm_brrp(name) \
    program:;:L \
    program:name:L \
    program:brrp:L

define asm_brlz(name) \
    program:;:L \
    program:name:L \
    program:brlz:L

define asm_brrz(name) \
    program:;:L \
    program:name:L \
    program:brrz:L

define asm_jsrr(name) \
    program:;:L \
    program:name:L \
    program:jsrr:L

define asm_ret \
    program:;:L \
    program:ret:L

