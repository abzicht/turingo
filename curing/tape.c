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
 *
 * =====================================================================================
 */
#include <string.h>
#include <stdbool.h>
#include <stdlib.h>
#include "tape.h"

/* for the sake of sanity, this should hold true as long as we use uint64_t and
 * 2 bits for each cell */
static_assert(CELL_CLUSTERS_PER_TAPE_CHUNK == (TAPE_CHUNK_SIZE / 32));

/**
 * \brief Initialize tape chunk. Sets pointers to NULL and sets all cells to
 * state empty.
 */
static TapeChunk* tape_chunk_init(TapeChunk *tape_chunk) {
	tape_chunk->chunk_prev = NULL;
	tape_chunk->chunk_next = NULL;
	/* initialize as empty cells */
	memset(tape_chunk->chunk, CELL_EMPTY_BYTE, sizeof(tape_chunk->chunk));
	return tape_chunk;
}

/**
 * \brief Malloc a new tape chunk and link it with the given one.
 * \param tape_chunk Old neighbor
 * \param as_next Iff true, register new tape chunk as tape_chunk->chunk_next.
 *        Else, register as tape_chunk->chunk_prev.
 * \retval Pointer to newly created TapeChunk
 */
static TapeChunk* tape_chunk_add_neighbor(TapeChunk *tape_chunk, bool as_next) {
	TapeChunk* neighbor_tape_chunk = malloc(sizeof(TapeChunk));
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

/**
 * \brief Free the given tape chunk and all chunks it is linked with (in both
 * directions)
 */
void tape_chunk_free(TapeChunk *tape_chunk) {
	TapeChunk *tmp = tape_chunk->chunk_prev;
	while(NULL != tmp) {
		TapeChunk *tmp2 = tmp;
		tmp = tmp->chunk_prev;
		free(tmp2);
	}
	tmp = tape_chunk->chunk_next;
	while(NULL != tmp) {
		TapeChunk *tmp2 = tmp;
		tmp = tmp->chunk_next;
		free(tmp2);
	}
	free(tape_chunk);
}

Tape* tape_init(Tape *tape) {
	tape->head = 0;
	tape->head_chunk = 0;
	tape->head_cluster = 0;
	tape->head_cell = 0;
	tape->chunk = malloc(sizeof(TapeChunk));
	tape_chunk_init(tape->chunk);
	return tape;
}

/**
 * \brief Move tape in the given direction
 *
 * Updates all heads along the way.
 *
 * If necessary, creates a new TapeChunk and links it with the current one,
 * then sets the new chunk as the current one of the given tape.
 *
 */
Tape *tape_move(Tape *tape, TapeDirection direction) {
	bool leaving_cell_cluster = false;
	bool leaving_tape_chunk = false;
	switch(direction) {
		case MOVE_NONE:
			return tape;
		case MOVE_LEFT:
			if (tape->head_cell <= 0) {
				leaving_cell_cluster = true;
				tape->head_cell = (sizeof(CellCluster) - CELL_SIZE) / CELL_SIZE;
			}
			if (tape->head_cluster <= 0) {
				leaving_tape_chunk = true;
				tape->head_cluster = CELL_CLUSTERS_PER_TAPE_CHUNK - 1;
				tape->chunk = tape_chunk_add_neighbor(tape->chunk, false);
			}
			break;
		case MOVE_RIGHT:
			if ((tape->head_cell + 1 ) * CELL_SIZE >= sizeof(CellCluster)) {
				leaving_cell_cluster = true;
				tape->head_cell = 0;
			}
			if (tape->head_cluster + 1 >= CELL_CLUSTERS_PER_TAPE_CHUNK) {
				leaving_tape_chunk = true;
				tape->head_cluster = 0;
				tape->chunk = tape_chunk_add_neighbor(tape->chunk, true);
			}
			break;
	}

	tape->head += direction;

	if(!leaving_cell_cluster) {
		tape->head_cell += direction;
	}
	if(leaving_cell_cluster && !leaving_tape_chunk) {
		tape->head_cluster += direction;
	}
	if(leaving_tape_chunk) {
		tape->head_chunk += direction;
	}
	return tape;
}

Tape *tape_write(Tape *tape, Cell cell_value) {
	CellCluster * cluster = &tape->chunk->chunk[tape->head_cluster];
	CellCluster cluster_mask = ~(CELL_MASK << (tape->head_cell * CELL_SIZE));
	*cluster = (*cluster & cluster_mask) | (cell_value << (tape->head_cell * CELL_SIZE));
	return tape;
}

Tape *tape_write_at(Tape *tape, tape_index head, Cell cell_value) {
	return NULL;

}
