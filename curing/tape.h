/*
 * =====================================================================================
 *
 *       Filename:  tape.h
 *
 *    Description: Turing machine tape
 *
 *        Version:  1.0
 *        Created:  06/09/2026 09:54:02 PM
 *
 *         Author:  abzicht (abzicht@gmail.com)
 *
 * =====================================================================================
 */

#ifndef TAPE_H
#define TAPE_H
#include <stdint.h>
typedef uint64_t tape_index;

typedef enum cell_e {
	CELL_ZERO = 0x00,
	CELL_ONE = 0x01,
	CELL_EMPTY = 0x02,
} Cell;

typedef struct tape_s {
	tape_index head;
} Tape;

extern Tape *tape_write_at(Tape *tape, tape_index index, Cell cell_value);

#endif /* TAPE_H */
