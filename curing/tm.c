/*
 * =====================================================================================
 *
 *       Filename:  tm.c
 *
 *    Description: Turing machine
 *
 *        Version:  1.0
 *        Created:  06/09/2026 09:01:10 PM
 *
 *         Author:  Abzicht (abzicht@gmail.com)
 *
 * =====================================================================================
 */

#include <stdlib.h>
#include "tm.h"
#include "llog.h"

TuringMachine * tm_create(size_t num_working_tapes) {
	/* malloc the struct plus the working tapes */
	TuringMachine *tm = malloc(sizeof(TuringMachine) + num_working_tapes * sizeof(Tape));
	if (NULL == tm) {
		return NULL;
	}
	tm->num_working_tapes = num_working_tapes;
	tm->config.timeout_ms = tm->config.num_steps = -1;
	tm->state = NULL;
	tm->machine_state.terminated = tm->machine_state.illegal_state = false;
	if (NULL == tape_init(&tm->input)) {
		return NULL;
	}
	for(size_t i = 0; i < num_working_tapes; i++ ) {
		if (NULL == tape_init(&tm->working[i])) {
			return NULL;
		}
	}
	if (NULL == tape_init(&tm->output)) {
		return NULL;
	}
	return tm;
}

void tm_free(TuringMachine *tm) {
	tape_chunks_free(&tm->input);
	for(size_t i = 0; i < tm->num_working_tapes; i++ ) {
		tape_chunks_free(&tm->working[i]);
	}
	tape_chunks_free(&tm->output);
	free(tm);
}

TuringMachine * tm_with_timeout(TuringMachine *tm, time_ms timeout_ms) {
	tm->config.timeout_ms = timeout_ms;
	return tm;
}

TuringMachine * tm_with_num_steps(TuringMachine *tm, uint64_t num_steps) {
	tm->config.num_steps = num_steps;
	return tm;
}

TuringMachine * tm_with_state(TuringMachine *tm, TuringState *state) {
	tm->state = state;
	return tm;
}

/**
 * Parse input and write it to the input tape while preserving tape head
 * position on return.
 * Expects input to be a list of characters from CellSym. Whitespace is being
 * ignored.
 * Aborts and returns NULL, if an illegal character is passed.
 */
TuringMachine * tm_with_input(TuringMachine *tm, char *input) {
	tape_index const head_orig = tm->input.head;
	/* 1. After each write, move to the right. */
	while('\0' != *input ) {
		Cell cell_value;
		switch(*input) {
			case CELL_SYM_ONE:
				cell_value = CELL_ONE;
				break;
			case CELL_SYM_ZERO:
				cell_value = CELL_ZERO;
				break;
			case CELL_SYM_EMPTY:
				cell_value = CELL_EMPTY;
				break;
			case ' ':
				continue;
			default:
				llog_error("Illegal input. Cannot write '%c'\n", *input);
				return NULL;
		}
		tape_write(&tm->input, cell_value);
		tape_move(&tm->input, MOVE_RIGHT);
		input++;
	}
	/* 2. Move back to the original head position, allowing the Turing machine
	 * to read the input. */
	while(tm->input.head > head_orig) {
		tape_move(&tm->input, MOVE_LEFT);
	}
	return tm;
}

TuringMachine * tm_step(TuringMachine *tm) {
	// TODO
#if 0
	tm->state;
	tm->num_working_tapes;
tm->machine_state.terminated = true;
tm->machine_state.illegal_state = true;

TODO
#endif
	return tm;
}

TuringMachine * tm_run(TuringMachine *tm) {
	while(! (tm->machine_state.terminated || tm->machine_state.illegal_state)) {
		if(NULL == tm_step(tm)) {
			return NULL;
		}
	}
	return tm;
}
