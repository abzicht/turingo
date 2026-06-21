/*
 * =====================================================================================
 *
 *       Filename:  tp.c
 *
 *    Description:  Turing Program. A collection of TuringStates
 *
 *        Version:  1.0
 *        Created:  06/16/2026 09:27:26 PM
 *
 *         Author:  abzicht (abzicht@gmail.com)
 *
 * =====================================================================================
 */
#include <stdlib.h>
#include <string.h>
#include "tp.h"

TuringProgram* tp_create(size_t num_lines, char ** lines) {
	TuringProgram *tp = malloc(sizeof(TuringProgram));
	tp->initial_state = NULL;
	tp->latest_modified_state = NULL;
	tp->num_states = 0;
	return tp;
}

void tp_free(TuringProgram *tp) {
	for(size_t i = 0; i < tp->num_states; i++) {
		ts_free(tp->states[i]);
	}
	free(tp);
}

/**
 * \brief Find state referred to by its name in the given program
 *
 * Uses weak optimization:
 * Assumes:
 * 1. to be used during program parsing,
 * 2. that programs specify multiple transitions of the same state
 *    consecutively, and
 * 3. that states, when referred to by a program, were recently added.
 *
 * For this reason, the latest modified state is being matched first.
 * Thereafter, the most recent states are being matched.
 *
 * \retval State if a match was found.
 * \retval NULL if no match was found.
 */
static TuringState *tp_find_state(TuringProgram* tp, char* name) {
	if(0 == strcmp(name, tp->latest_modified_state->name)) {
		return tp->latest_modified_state;
	}
	for(size_t i = tp->num_states-1; i >= 0; i--) {
		if (0 == strcmp(name, tp->states[i]->name)) {
			return tp->states[i];
		}
	}
	return NULL;
}

/**
 * \brief Find state or create it, if it doesn't exit
 *
 * \param tp Pointer to program that the state is searched in / created in
 * \param name Name of state
 *
 * \retval State if a state was found or created.
 * \retval NULL if creating a new state failed.
 */
static TuringState *tp_find_or_append_state(TuringProgram* tp, char* name) {
	TuringState *state = tp_find_state(tp, name);
	if(NULL == state) {
		state = ts_create(name);
		TuringState **tmp = reallocarray((tp)->states, ++(tp)->num_states, sizeof(TuringState*));
		if(NULL == tmp) {
			return NULL;
		}
		tp->states = tmp;
		tp->states[tp->num_states-1] = state;
	}
	return state;
}

TuringProgram* tp_parse_line(TuringProgram* tp, char *line) {

	/* 1. get state name */
	char *name = ts_parse_name(line);
	if(NULL == name) {
		return NULL;
	}
	bool is_initial_state = (0 == strcmp(NAME_INITIAL_STATE, name));

	/* 2. search for state */
	TuringState *state = tp_find_or_append_state(tp, name);
	free(name);
	if(NULL == state) {
		return NULL;
	}

	if(is_initial_state) {
		tp->initial_state = state;
	}

	/* 3. parse transition and get state name of transition result */
	char *name_state_next;
	if(NULL == ts_parse_line(state, line, &name_state_next)) {
		return NULL;
	}
	/* 4. Register transition result state, if needed */
	TuringState *state_next = tp_find_or_append_state(tp, name_state_next);
	free(name_state_next);
	if(NULL == state_next) {
		return NULL;
	}

	tp->latest_modified_state = state; /* register state as latest modified one */
	return tp;
}
