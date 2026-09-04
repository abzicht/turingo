/*
 * =====================================================================================
 *
 *       Filename:  tape.c
 *
 *    Description: Turing machine tape
 *
 *        Version:  1.0
 *        Created:  06/09/2026 09:59:41 PM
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
 *
 * Implemented with mild optimization in mind.
 * =====================================================================================
 */
#include <string.h>
#include <stdbool.h>
#include <stdlib.h>
#include <stdio.h>
#include "tape.h"
#include "llog.h"

/* for the sake of sanity, this should hold true as long as we use CellClusters
 * of size uint8_t and 2 bits for each cell */
static_assert(CELL_CLUSTERS_PER_TAPE_CHUNK == (TAPE_CHUNK_SIZE / 4));

/**
 * \brief Initialize tape chunk. Sets pointers to NULL. Does not initialize
 * data area with default cell state!
 */
static TapeChunk* tape_chunk_init(TapeChunk *tape_chunk) {
	tape_chunk->chunk_prev = NULL;
	tape_chunk->chunk_next = NULL;
	return tape_chunk;
}

/**
 * \brief Malloc a new tape chunk and link it with the given one.
 * \param tape_chunk Old neighbor
 * \param as_next Iff true, register new tape chunk as tape_chunk->chunk_next.
 *        Else, register as tape_chunk->chunk_prev.
 * \retval Pointer to newly created TapeChunk or NULL, if malloc failed
 */
static TapeChunk* tape_chunk_add_neighbor(TapeChunk *tape_chunk, bool as_next) {
	TapeChunk* neighbor_tape_chunk = malloc(sizeof(TapeChunk));
	if(NULL == neighbor_tape_chunk) {
		return NULL;
	}
	tape_chunk_init(neighbor_tape_chunk);
	if(as_next) {
		tape_chunk->chunk_next = neighbor_tape_chunk;
		neighbor_tape_chunk->chunk_prev = tape_chunk;
	} else {
		tape_chunk->chunk_prev = neighbor_tape_chunk;
		neighbor_tape_chunk->chunk_next = tape_chunk;
	}
	return neighbor_tape_chunk;
}

/** \brief Initialize the tape. Must be called before any other operation on
 * the tape.
 * \retval *tape On success
 * \retval NULL On failure, in particular, if malloc of the first tape chunk failed.
 */
Tape* tape_init(Tape *tape) {
	tape->current_chunk = malloc(sizeof(TapeChunk));
	if (NULL == tape->current_chunk) {
		return NULL;
	}
	tape_chunk_init(tape->current_chunk);
	tape->current_cluster = &tape->current_chunk->chunk[0];
	tape->current_cell = tape->head = tape->head_min = tape->head_max = 0;
#ifdef DEBUG
	tape->debug.cluster_min = tape->debug.cluster_max = tape->current_cluster;
	tape->debug.chunk_min = tape->debug.chunk_max = tape->current_chunk;
#endif
	memset(tape->current_cluster, CELL_EMPTY_BYTE, sizeof(CellCluster)); /* initialize current CellCluster */
	return tape;
}

/**
 * \brief Free all tape chunks associated with a given tape.
 * Tape becomes unusable until it is initialized again with tape_init.
 */
void tape_chunks_free(Tape *tape) {
	if(NULL == tape->current_chunk) {
		/* has already been freed before */
		return;
	}
	TapeChunk *tmp = tape->current_chunk->chunk_prev;
	while(NULL != tmp) {
		TapeChunk *tmp2 = tmp;
		tmp = tmp->chunk_prev;
		free(tmp2);
	}
	tmp = tape->current_chunk->chunk_next;
	while(NULL != tmp) {
		TapeChunk *tmp2 = tmp;
		tmp = tmp->chunk_next;
		free(tmp2);
	}
	free(tape->current_chunk);
	tape->current_chunk = NULL; /* forget the chunk */
}

/**
 * \brief Move tape in the given direction
 *
 * Updates heads and pointers along the way.
 *
 * If necessary, creates a new TapeChunk and links it with the current one,
 * then sets the new chunk as the current one of the given tape.
 *
 * \retval *tape On success
 * \retval NULL If creating a new tape chunk failed.
 */
Tape *tape_move(Tape *tape, TapeDirection direction) {
	bool leaving_cell_cluster = false;
	bool leaving_tape_chunk = false;
	llog_debug("Tape: Moving in direction %c (current head position: %ld)\n", tape_direction_sym(direction), tape->head);
	switch(direction) {
		case MOVE_NONE:
			return tape;
		case MOVE_LEFT:
			if (tape->current_cell <= 0) {
				/* Leaving current CellCluster to the left. Set current_cell to the
				 * right end of the left next cluster. */
				leaving_cell_cluster = true;
				tape->current_cell = CELLS_PER_CLUSTER-1;
				if (tape->current_cluster <= &tape->current_chunk->chunk[0]) {
					/* Leaving current TapeChunk to the left. If needed, add new
					 * chunk on the left side and update chunk and cluster pointer.
					 * Cluster pointer is set to the right end of the left next
					 * chunk.
					 */
					leaving_tape_chunk = true;
					if (NULL == tape->current_chunk->chunk_prev) {
						llog_debug("Creating new tape chunk to the left\n");
						TapeChunk *neighbor = tape_chunk_add_neighbor(tape->current_chunk, false);
						if(NULL == tape->current_chunk) {
							llog_error("Failed to add neighbor to current chunk\n");
							return NULL;
						}
						tape->current_chunk = neighbor;
#ifdef DEBUG
						tape->debug.chunk_min = tape->current_chunk;
						tape->debug.cluster_min = &tape->current_chunk->chunk[CELL_CLUSTERS_PER_TAPE_CHUNK - 1];
#endif
					} else {
						tape->current_chunk = tape->current_chunk->chunk_prev;
					}
					tape->current_cluster = &tape->current_chunk->chunk[CELL_CLUSTERS_PER_TAPE_CHUNK - 1];
				}
			}
			break;
		case MOVE_RIGHT:
			if ((tape->current_cell + 1) >= CELLS_PER_CLUSTER) {
				/* Leaving CellCluster to the right. Set current_cell to the
				 * start of the right next cluster. */
				leaving_cell_cluster = true;
				tape->current_cell = 0;
				if (tape->current_cluster >= &tape->current_chunk->chunk[CELL_CLUSTERS_PER_TAPE_CHUNK-1]) {
					/* Leaving current TapeChunk to the right. If needed, add new
					 * chunk on the right side and update chunk and cluster pointer.
					 * Cluster pointer is set to the start of the right next
					 * chunk.
					 */
					leaving_tape_chunk = true;
					if (NULL == tape->current_chunk->chunk_next) {
						llog_debug("Creating new tape chunk to the right\n");
						TapeChunk *neighbor = tape_chunk_add_neighbor(tape->current_chunk, true);
						if(NULL == tape->current_chunk) {
							llog_error("Failed to add neighbor to current chunk\n");
							return NULL;
						}
						tape->current_chunk = neighbor;
#ifdef DEBUG
						tape->debug.chunk_max = tape->current_chunk;
						tape->debug.cluster_max = &tape->current_chunk->chunk[0];
#endif
					} else {
						tape->current_chunk = tape->current_chunk->chunk_next;
					}
					tape->current_cluster = &tape->current_chunk->chunk[0];
				}
			}
			break;
	}

	tape->head += direction;

	if(!leaving_cell_cluster) {
		/* not leaving cell cluster -> only update cell offset within the cluster */
		tape->current_cell += direction;
	}
	if(leaving_cell_cluster && !leaving_tape_chunk) {
		/* only leaving cell cluster, but not an entire chunk -> only update
		 * pointer to current cell cluster */
#ifdef DEBUG
		switch(direction) {
		case MOVE_LEFT:
			if(tape->debug.chunk_min == tape->current_chunk && tape->debug.cluster_min == tape->current_cluster) tape->debug.cluster_min--;
			break;
		case MOVE_RIGHT:
			if(tape->debug.chunk_max == tape->current_chunk && tape->debug.cluster_max == tape->current_cluster) tape->debug.cluster_max++;
			break;
		case MOVE_NONE:
			break;
		}
#endif
		tape->current_cluster += direction;
	}
	if (
		leaving_cell_cluster &&
		(tape->head < tape->head_min || tape->head_max < tape->head)
	) {
		/* moved to an unseen CellCluster. Initialize it! */
		memset(tape->current_cluster, CELL_EMPTY_BYTE, sizeof(CellCluster));
	}
	return tape;
}

/**
 * \brief Write to the tape at the current position
 *
 * If needed, updates tape's head_min and head_max.
 */
Tape *tape_write(Tape *tape, Cell cell_value) {
	CellCluster cluster_mask = ~(CELL_MASK << (tape->current_cell * CELL_SIZE));
	llog_debug("Tape: Writing '%c' to head position %ld (cell offset %d, current cluster 0x%x using mask 0x%02x)", cell_sym(cell_value), tape->head, tape->current_cell, *tape->current_cluster, cluster_mask);
	*tape->current_cluster =
		(*tape->current_cluster & cluster_mask) |
		(cell_value << (tape->current_cell * CELL_SIZE));
	llog_debug(". New cluster value: 0x%x\n", *tape->current_cluster);
	if (CELL_EMPTY != cell_value) {
		if (tape->head < tape->head_min) {
			tape->head_min = tape->head;
		}
		if (tape->head > tape->head_max) {
			tape->head_max = tape->head;
		}
	}
	return tape;
}

#ifdef DEBUG
Cell tape_read(Tape *tape) {
	Cell cell_value = tape_read_MACRO(tape);
	llog_debug("Tape: Reading '%c' from head position %ld (cell offset %d, current cluster 0x%x)\n", cell_sym(cell_value), tape->head, tape->current_cell, *tape->current_cluster);
	return cell_value;
}
#endif

#ifdef DEBUG
void tape_print_debug(Tape *tape) {
	TapeChunk *chunk = tape->debug.chunk_min;
	do {
		int min = 0;
		int max = CELL_CLUSTERS_PER_TAPE_CHUNK;
#if 1
		if(chunk == tape->debug.chunk_min) {
			min = tape->debug.cluster_min - &chunk->chunk[0];
		}
		if(chunk == tape->debug.chunk_max) {
			max = tape->debug.cluster_max - &chunk->chunk[0] + 1;
		}
#endif
		llog_debug("Min: %d, Max: %d\n",min, max);
		for(int i = min; i < max; i++) {
			CellCluster cluster = chunk->chunk[i];
			for(int j = 0; j < CELLS_PER_CLUSTER; j++) {
				char sym = cell_sym(CELL_MASK & (cluster >> (j * CELL_SIZE)));
				printf("%c", sym >= 0 ? sym : '?');
			}
		}
		if(chunk == tape->debug.chunk_max) {
			break;
		}
		chunk = chunk->chunk_next;
	} while (chunk);
	printf("\n");
}
#endif

void tape_print(Tape *tape) {
#ifdef DEBUG
	tape_print_debug(tape);
#else
	TapeChunk *chunk = tape->current_chunk;
	while (chunk->chunk_prev) chunk = chunk->chunk_prev;
	while (chunk) {
		for(int i = 0; i< CELL_CLUSTERS_PER_TAPE_CHUNK; i++) {
			CellCluster cluster = chunk->chunk[i];
			for(int j = 0; j < CELLS_PER_CLUSTER; j++) {
				char sym = cell_sym(CELL_MASK & (cluster >> (j * CELL_SIZE)));
				printf("%c", sym >= 0 ? sym : '?');
			}
		}
		printf(" ");
		chunk = chunk->chunk_next;
	}
	printf("\n");
#endif
}


/**
 * \brief Convert Cell to its corresponding CellSym
 *
 * Returns -1, if provided value is not a valid cell.
 */
CellSym cell_sym(Cell value) {
	switch(value) {
	case CELL_ZERO:
		return CELL_SYM_ZERO;
	case CELL_ONE:
		return CELL_SYM_ONE;
	case CELL_EMPTY:
		return CELL_SYM_EMPTY;
	}
	return -1;
}

/**
 * \brief Convert a cell symbol to its corresponding Cell value
 *
 *
 * Returns -1, if provided value is not a valid cell symbol (including CELL_SYM_IGNORE).
 */
Cell cell_from_sym(char value) {
	switch(value) {
	case CELL_SYM_ZERO:
		return CELL_ZERO;
	case CELL_SYM_ONE:
		return CELL_ONE;
	case CELL_SYM_EMPTY:
		return CELL_EMPTY;
	}
	return -1;

}

/**
 * \brief Convert TapeDirection to its corresponding TapeDirectionSym
 *
 * Returns -1, if provided value is not a valid tape direction.
 */
TapeDirectionSym tape_direction_sym(TapeDirection dir) {
	switch(dir) {
		case MOVE_NONE:
			return MOVE_SYM_NONE;
		case MOVE_LEFT:
			return MOVE_SYM_LEFT;
		case MOVE_RIGHT:
			return MOVE_SYM_RIGHT;
	}
	return -1;
}

/**
 * \brief Convert TapeDirectionSym to its corresponding TapeDirection
 *
 * Returns -2!, if provided value is not a valid tape direction symbol.
 */
TapeDirection tape_direction_from_sym(TapeDirectionSym dir) {
	switch(dir) {
		case MOVE_SYM_NONE:
			return MOVE_NONE;
		case MOVE_SYM_LEFT:
			return MOVE_LEFT;
		case MOVE_SYM_RIGHT:
			return MOVE_RIGHT;
	}
	return -2;
}
