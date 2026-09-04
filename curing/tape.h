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
 *  Copyright (C):  2026 Abzicht (https://github.com/abzicht)
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 *
 * =====================================================================================
 */

#ifndef TAPE_H
#define TAPE_H
#include <stdint.h>
typedef int64_t tape_index;

/* CellCluster: one cluster holds multiple cells */
typedef uint8_t CellCluster;

/* 2 bit */
#define CELL_SIZE (2)
#define CELL_MASK (0x03)  /* 0b11 */

/**
 * \def CELLS_PER_CLUSTER
 * \brief Number of Cells that fit in one CellCluster
 */
#define CELLS_PER_CLUSTER  ((/* num bits: */ 8 * sizeof(CellCluster)) / CELL_SIZE)

/**
 * \enum Cell
 * \brief Representation of cell values within tapes
 *
 * Each cell consists of two bits.
 */
typedef enum Cell_e {
	CELL_ZERO = 0x00,
	CELL_ONE = 0x01,   /* 0b01 */
	CELL_EMPTY = 0x02, /* 0b10 */
} Cell;

/**
 * \enum CellSym
 * \brief Representation of cell values as printable characters
 *
 * These characters should be used for printing a tape's values.
 */
typedef enum CellSym_e {
	CELL_SYM_ZERO = '0',
	CELL_SYM_ONE = '1',
	CELL_SYM_EMPTY = '#',
	CELL_SYM_IGNORE = '_', /*<! Not a real cell value */
} CellSym;

#define CELL_EMPTY_BYTE 0xAA /* 0b10101010, not a real cell value */


typedef enum TapeDirectionSym_e {
	MOVE_SYM_LEFT = 'L',
	MOVE_SYM_NONE = 'N',
	MOVE_SYM_RIGHT = 'R'
} TapeDirectionSym;

typedef enum TapeDirection_e {
	MOVE_LEFT = -1,
	MOVE_NONE = 0,
	MOVE_RIGHT = 1
} TapeDirection;

/** \def TAPE_CHUNK_SIZE
 * \brief Number of Cells (not CellClusters) that fit into a TapeChunk */
#define TAPE_CHUNK_SIZE  (0x100)
#define CELL_CLUSTERS_PER_TAPE_CHUNK  (TAPE_CHUNK_SIZE / CELLS_PER_CLUSTER)

typedef struct TapeChunk_s {
	struct TapeChunk_s *chunk_prev;
	struct TapeChunk_s *chunk_next;
	CellCluster chunk[CELL_CLUSTERS_PER_TAPE_CHUNK];
} TapeChunk;

typedef struct Tape_s {
	TapeChunk *current_chunk; /* point to current chunk */
	CellCluster *current_cluster; /* point to current cluster within current chunk */
	uint8_t current_cell; /* Cell offset in current CellCluster */
	tape_index head; /* Index of the current cell. Modification has no impact on current read/write location. */
	tape_index head_min; /* Minimum index that has been modified */
	tape_index head_max; /* Maximum index that has been modified */
#ifdef DEBUG
	struct {
		TapeChunk *chunk_min;
		TapeChunk *chunk_max;
		CellCluster *cluster_min;
		CellCluster *cluster_max;
	} debug;
#endif
} Tape;

extern Tape *tape_init(Tape *tape);
extern void tape_chunks_free(Tape *tape);

extern Tape *tape_move(Tape *tape, TapeDirection direction);
extern Tape *tape_write(Tape *tape, Cell cell_value);
extern Cell tape_read(Tape *tape);
/** \def tape_read
 * \brief Return the cell value that the tape's head currently points to.
 */
#define tape_read_MACRO(tape) (CELL_MASK & (*(tape)->current_cluster >> ((tape)->current_cell * CELL_SIZE)))

#ifndef DEBUG
#define tape_read(tape) tape_read_MACRO(tape)
#else
extern Cell tape_read(Tape *tape);
#endif
extern Tape *tape_write_at(Tape *tape, tape_index index, Cell cell_value);

extern void tape_print(Tape *tape);

extern Cell cell_from_sym(char value);
extern CellSym cell_sym(Cell value);
extern TapeDirection tape_direction_from_sym(TapeDirectionSym dir);
extern TapeDirectionSym tape_direction_sym(TapeDirection dir);

#endif /* TAPE_H */
