/*
 * =====================================================================================
 *
 *       Filename:  ts.c
 *
 *    Description:  Turing state machine
 *
 *        Version:  1.0
 *        Created:  06/12/2026 09:07:23 PM
 *
 *         Author:  abzicht (abzicht@gmail.com)
 *
 * =====================================================================================
 */
#include <stdlib.h>

#include <stdint.h>
#include <stddef.h>
#include <stdbool.h>
#include <string.h>
#include "ts.h"

TuringState* ts_create(char* name) {
	TuringState* ts = malloc(sizeof(TuringState) + strlen(name)+1);
	memcpy(ts->name, name, strlen(name)+1);
	ts->num_transitions = 0;
	ts->transitions = NULL;
	return ts;
}

void ts_free(TuringState *ts) {
	for(size_t i = 0; i < ts->num_transitions; i++) {
		free(ts->transitions[i]);
	}
	free(ts->transitions);
	free(ts);
}

TuringState * ts_add_transition(TuringState *ts, TuringStateTransition *ts_transition) {
	TuringStateTransition **tmp = reallocarray((ts)->transitions, ++(ts)->num_transitions, sizeof(TuringStateTransition*));
	if (NULL == tmp) {
		return ts;
	}
	(ts)->transitions = tmp;
	(ts)->transitions[(ts)->num_transitions-1] = ts_transition;
	return ts;
}

TuringState* ts_parse_line(TuringState *ts, char *line, char **name_state_next) {

	// TODO: splitting at whitespace, parse the celltransition preconditions
	// and result. Given the ts, write the result into a new
	// turingstatetransition of ts.
	// TuringStateTransition: must specify state_next.

	//*name_state_next = ...
	ts->num_transitions++;
	return ts;
}


/**
 * \brief Parse the name of a state from a given line
 * 
 * Searches for first occurrence of whitespace (' ') and returns the string
 * before that.
 *
 * Ensure that the returned pointer is freed as soon as it is no longer
 * required
 */
char *ts_parse_name(char * line) {
	size_t name_length = strchr(line, ' ') - line;
	return strndup(line, name_length);
}
