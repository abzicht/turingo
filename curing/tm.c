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

TuringMachine * tm_create(int num_working_tapes) {
	/* malloc the struct plus the working tapes */
	TuringMachine *tm = malloc(sizeof(TuringMachine) + num_working_tapes * sizeof(Tape));
	if (NULL == tm) {
		return NULL;
	}
	tm->num_working_tapes = num_working_tapes;
	tm->config.timeout_ms = tm->config.num_steps = -1;
	tm->state = NULL;
	tm->machine_state.terminated = tm->machine_state.illegal_state = false;
	tm->machine_state.step = 0;
	if (NULL == tape_init(&tm->input)) {
		return NULL;
	}
	for(int i = 0; i < num_working_tapes; i++ ) {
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
	for(int i = 0; i < tm->num_working_tapes; i++ ) {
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
	if(tm->machine_state.terminated || tm->machine_state.illegal_state || (tm->config.num_steps >= 0 && tm->machine_state.step >= tm->config.num_steps)) {
		/* nothing to do */
		return tm;
	}
	TuringStateTransition *ts_transition = ts_find_transition(tm->state, &tm->input, tm->working);
	if (NULL == ts_transition) {
		tm->machine_state.illegal_state = true;
		goto fin;
	}
	if(tm->num_working_tapes != ts_transition->num_working_tapes) {
		llog_error("Number of tapes in Turing machine (%d) and state transition (%d) do not match\n", tm->num_working_tapes, ts_transition->num_working_tapes);
		return NULL;
	}
	if(NULL == ct_apply(&ts_transition->input, &tm->input)) {
		llog_error("Failed to apply state transition on input tape\n");
		return NULL;
	}
	for(int i = 0; i < tm->num_working_tapes; i++) {
		if(NULL == ct_apply(&ts_transition->working[i], &tm->working[i])) {
			llog_error("Failed to apply state transition on working tape %d\n", i);
			return NULL;
		}
	}
	if(NULL == ct_apply(&ts_transition->output, &tm->output)) {
		llog_error("Failed to apply state transition on output tape\n");
		return NULL;
	}
	tm->state = ts_transition->state_next;
	if (0 >= ts_transition->state_next->num_transitions) {
		tm->machine_state.terminated = true;
	}
fin:
	tm->machine_state.step++;
	return tm;
}

TuringMachine * tm_run(TuringMachine *tm) {
	while(! (tm->machine_state.terminated || tm->machine_state.illegal_state || (tm->config.num_steps >= 0 && tm->machine_state.step >= tm->config.num_steps) )) {
		if(NULL == tm_step(tm)) {
			return NULL;
		}
		llog_info("Current state: %s\n", tm->state->name);
		for(int i = 0; i < tm->num_working_tapes; i++) {
			llog_info("Working [%d]: ", i);
			tape_print(&tm->working[i]);
		}
	}
	if(tm->machine_state.terminated) {
		llog_info("Turing machine terminated\n");
	} else if(tm->machine_state.illegal_state) {
		llog_info("Turing machine reached illegal state '%s'\n", tm->state->name);
	} else if(tm->config.num_steps >= 0 && tm->machine_state.step >= tm->config.num_steps) {
		llog_info("Turing machine reached maximum number of steps");
	}
	return tm;
}
