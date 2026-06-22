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
	tp->num_working_tapes = 0;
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

	/* 1. Parse transition and get state names. */
	char *name_state, *name_state_next;
	TuringStateTransition *ts_transition = ts_parse_line(&name_state, &name_state_next, line);
	if(NULL == ts_transition) {
		return NULL;
	}
	if (-1 != tp->num_working_tapes && tp->num_working_tapes != ts_transition->num_working_tapes) {
		/* we must use the same number of working tapes across all
		 * transitions */
		goto err;
	}

	/* 2. Search for state */
	TuringState *state = tp_find_or_append_state(tp, name_state);
	if(NULL == state) {
		goto err;
	}
	/* 3. Register initial state, if name matches NAM_INITIAL_STATE */
	if(0 == strcmp(NAME_INITIAL_STATE, name_state)) {
		tp->initial_state = state;
	}

	/* 4. Register or find transition result state */
	TuringState *state_next = tp_find_or_append_state(tp, name_state_next);
	if(NULL == state_next) {
		goto err;
	}
	/* 5. Tell the transition about the next state and add transition to
	 * current state */
	ts_transition->state_next = state_next;
	if(NULL == ts_add_transition(state, ts_transition)) {
		return NULL;
	}

	tp->latest_modified_state = state; /* register state as latest modified one */
	free(name_state);
	free(name_state_next);
	return tp;
err: 
	free(name_state);
	free(name_state_next);
	return NULL;
}
