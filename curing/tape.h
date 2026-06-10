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
typedef int64_t tape_index;

/* CellCluster: one cluster holds multiple cells  */
typedef uint64_t CellCluster;

/* 2 bit */
#define CELL_SIZE (2)
#define CELL_MASK (3)

/**
 * \def CELLS_PER_CLUSTER
 * \brief Number of Cells that fit in one CellCluster
 */
#define CELLS_PER_CLUSTER  ((/* num bits: */ 8 * sizeof(CellCluster)) / CELL_SIZE)

typedef enum Cell_e {
	CELL_ZERO = 0x00,
	CELL_ONE = 0x01,   /* 0b01 */
	CELL_EMPTY = 0x02, /* 0b10 */
} Cell;

#define CELL_EMPTY_BYTE 0xAA /* 0b10101010, not a real cell value */

typedef enum TapeDirection_e {
	MOVE_LEFT = -1,
	MOVE_NONE = 0,
	MOVE_RIGHT = 1
} TapeDirection;

/** \def TAPE_CHUNK_SIZE
 * \brief Number of Cells (not CellClusters) that fit into a TapeChunk */
#define TAPE_CHUNK_SIZE  (0x1000)
#define CELL_CLUSTERS_PER_TAPE_CHUNK  (TAPE_CHUNK_SIZE / CELLS_PER_CLUSTER)

typedef struct TapeChunk_s {
	CellCluster chunk[CELL_CLUSTERS_PER_TAPE_CHUNK];
	struct TapeChunk_s *chunk_prev;
	struct TapeChunk_s *chunk_next;
} TapeChunk;

extern void tape_chunk_free(TapeChunk *tape_chunk);

typedef struct Tape_s {
	/** \var head_chunk
	 * \brief The index of the TapeChunk that the head is currently located
	 * in.
	 */
	/** \var head_cluster
	 * \brief The index of the CellCluster that the head is currently located
	 * in.
	 */
	/** \var head_cell
	 * \brief The index of the Cell that the head within the active
	 * CellCluster currently points to.
	 * ((chunk[head_cluster] >> (CELL_SIZE * head_cell)) & CELL_MASK)
	 */
	tape_index head;
	uint64_t head_chunk, head_cluster;
	uint8_t head_cell;
	TapeChunk* chunk;
} Tape;

extern Tape *tape_init(Tape *tape);

extern Tape *tape_write(Tape *tape, Cell cell_value);
extern Tape *tape_write_at(Tape *tape, tape_index index, Cell cell_value);

#endif /* TAPE_H */
