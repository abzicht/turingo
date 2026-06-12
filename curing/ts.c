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
#include "tape.h"
#include "ts.h"

TuringState* ts_create(char* name) {
	TuringState* ts = malloc(sizeof(TuringState) + strlen(name)+1);
	ts->num_transitions = 0;
	ts->transitions = NULL;
	return ts;
}

void ts_free(TuringState *ts) {
	free(ts->transitions);
	free(ts);
}

TuringState* ts_with_transition(TuringState *ts, TuringStateTransition *ts_transition) {
	TuringStateTransition **tmp = reallocarray(ts->transitions, ++ts->num_transitions, sizeof(TuringStateTransition*));
	if (NULL == tmp) {
		return NULL;
	}
	ts->transitions = tmp;
	ts->transitions[ts->num_transitions-1] = ts_transition;
	return ts;
}

TuringState ts_parse_program(size_t num_lines, char ** lines) {

}

TuringStateTransition* ts_parse_transition(TuringStateTransition* ts, char line) {

	return ts;
}
