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

#include <stdlib.h>
#include "tm.h"
#include "io.h"
#include "llog.h"

/**
 * \brief Create a new Turing machine with a given number of working tapes.
 * \param num_working_tapes The number of working tapes.
 * \retval Pointer to new Turing machine.
 */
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

/**
 * \brief Free the memory of a Turing machine and its tapes.
 * \param tm Pointer to Turing machine.
 */
void tm_free(TuringMachine *tm) {
	tape_chunks_free(&tm->input);
	for(int i = 0; i < tm->num_working_tapes; i++ ) {
		tape_chunks_free(&tm->working[i]);
	}
	tape_chunks_free(&tm->output);
	free(tm);
}

/**
 * \brief Set a timeout after that the Turing machine stops execution.
 * \param tm Pointer to Turing machine.
 * \param timeout_ms Timeout in milliseconds.
 * \retval Pointer to Turing machine.
 */
TuringMachine * tm_with_timeout(TuringMachine *tm, time_ms timeout_ms) {
	tm->config.timeout_ms = timeout_ms;
	return tm;
}


/**
 * \brief Set a maximum number of steps after that the Turing machine stops execution.
 * \param tm Pointer to Turing machine.
 * \param num_steps Step limit.
 * \retval Pointer to Turing machine.
 */
TuringMachine * tm_with_num_steps(TuringMachine *tm, uint64_t num_steps) {
	tm->config.num_steps = num_steps;
	return tm;
}

/**
 * \brief Set the current state of a Turing machine.
 *
 * \param tm Pointer to Turing machine.
 * \param state Pointer to state.
 * \retval Pointer to Turing machine.
 */
TuringMachine * tm_with_state(TuringMachine *tm, TuringState *state) {
	tm->state = state;
	return tm;
}

/**
 * \brief Parse input and write it to the input tape while preserving tape head position on return.
 * \param tm Pointer to Turing machine.
 * \param input_str The input string.
 *
 * Expects input string to be a list of characters from CellSym. Whitespace is being
 * ignored.
 * \retval Pointer to Turing machine on success.
 * \retval NULL An illegal character is passed or a failure occured.
 */
TuringMachine * tm_with_input(TuringMachine *tm, char *input_str) {
	char *input = input_str;
	tape_index const head_orig = tm->input.head;
	llog_debug("Parsing input tape: %s\n", input_str);
	/* 1. After each write, move to the right. */
	while('\0' != *input ) {
		Cell cell_value = cell_from_sym(*input);
		if(cell_value < 0) {
			llog_error("Unknown cell value in input '%s'. Cannot parse character '%c' (0x%02x)\n", input_str, *input, *input);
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

/**
 * \brief Let the Turing machine run a single step.
 * \param tm Pointer to Turing machine.
 *
 * Applies a single state transition.
 * Does nothing, if the machine terminated or if an illegal state was reached.
 *
 * \retval Pointer to Turing machine on success.
 * \retval NULL Failure.
 */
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

/**
 * \brief Let the Turing machine run until it exits/aborts.
 * \param tm Pointer to Turing machine.
 *
 * Runs the turing machine until
 * * a terminating state is reached,
 * * an illegal state is reached,
 * * the maximum number of steps is reached (if defined), or
 * * a timeout has been reached (if defined).
 *
 * \retval Pointer to Turing machine on success.
 * \retval NULL Failure.
 */
TuringMachine * tm_run(TuringMachine *tm) {
	uint64_t time_start = now_ns();
	while(! (tm->machine_state.terminated || tm->machine_state.illegal_state || (tm->config.num_steps >= 0 && tm->machine_state.step >= tm->config.num_steps) )) {
		if(NULL == tm_step(tm)) {
			return NULL;
		}
		llog_info("Current state: %s\n", tm->state->name);
		for(int i = 0; i < tm->num_working_tapes; i++) {
			llog_info("Working [%d]: ", i);
#ifdef DEBUG
			tape_print(&tm->working[i]);
#endif
		}
		if(-1 != tm->config.timeout_ms) {
			BREAK_ON_TIMEOUT(tm->config.timeout_ms*1000000, time_start);
		}
	}
	if(tm->machine_state.terminated) {
		llog_info("Turing machine terminated\n");
	} else if(tm->machine_state.illegal_state) {
		llog_info("Turing machine reached illegal state '%s'\n", tm->state->name);
	} else if(tm->config.num_steps >= 0 && tm->machine_state.step >= tm->config.num_steps) {
		llog_info("Turing machine reached maximum number of steps\n");
	} else if(-1 != tm->config.timeout_ms) {
		llog_info("Reached timeout (%ldms)\n", tm->config.timeout_ms);
	}
	return tm;
}
