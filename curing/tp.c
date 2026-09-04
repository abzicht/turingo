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
#include <stdio.h>
#include <string.h>
#include <errno.h>
#include "tp.h"
#include "io.h"
#include "llog.h"

TuringProgram* tp_create(void) {
	TuringProgram *tp = malloc(sizeof(TuringProgram));
	tp->states = NULL;
	tp->initial_state = NULL;
	tp->latest_modified_state = NULL;
	tp->num_working_tapes = -1;
	tp->num_states = 0;
	return tp;
}

void tp_free(TuringProgram *tp) {
	if(NULL != tp->states) {
		for(int i = 0; i < tp->num_states; i++) {
			ts_free(tp->states[i]);
		}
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
	if(NULL == tp->latest_modified_state || tp->num_states < 1) {
		return NULL;
	}
	if(0 == strcmp(name, tp->latest_modified_state->name)) {
		return tp->latest_modified_state;
	}
	int i = tp->num_states;
	while(--i >= 0) {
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
			llog_error("Failed to reallocate turing state array\n");
			return NULL;
		}
		tp->states = tmp;
		tp->states[tp->num_states-1] = state;
	}
	tp->latest_modified_state = state; /* register state as latest modified one */
	return state;
}

/**
 * \brief Parse a single line and add its instruction to the given program.
 *
 * \param tp Pointer to program that the line's instruction should be added to
 * \param line The line to parse (null-terminated string)
 *
 * \retval Pointer to the program, if parsing the line succeeded.
 * \retval NULL if parsing the line failed.
 */
TuringProgram* tp_parse_line(TuringProgram* tp, char *line) {

	/* 1. Parse transition and get state names. */
	char *name_state, *name_state_next;
	TuringStateTransition *ts_transition = ts_parse_line(&name_state, &name_state_next, line);
	if(NULL == ts_transition) {
		llog_error("Failed to parse line '%s'\n", line);
		return NULL;
	}
	if (-1 != tp->num_working_tapes && tp->num_working_tapes != ts_transition->num_working_tapes) {
		/* we must use the same number of working tapes across all
		 * transitions */
		goto err;
	} else {
		/* remember expected number of working tapes */
		tp->num_working_tapes = ts_transition->num_working_tapes;
	}

	/* 2. Search for state */
	TuringState *state = tp_find_or_append_state(tp, name_state);
	if(NULL == state) {
		goto err;
	}
	/* 3. Register initial state, if name matches NAME_INITIAL_STATE */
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
		llog_error("Failed to register transition for instruction '%s'\n", line);
		return NULL;
	}

	free(name_state);
	free(name_state_next);
	return tp;
err: 
	free(name_state);
	free(name_state_next);
	return NULL;
}

/**
 * \brief Parse a complete file and create a corresponding Turing Program.
 *
 * \param filename Path of the file that should be parsed.
 *
 * \retval Pointer to the program that was parsed from the given file.
 * \retval NULL if parsing the file failed.
 */
TuringProgram* tp_parse_file(char *filename) {
	TuringProgram *tp = tp_create();
	if(NULL == tp) {
		llog_error("Failed to create Turing program\n");
		return NULL;
	}
	FILE *fp = fopen(filename, "r");
	if(NULL == fp) {
		tp_free(tp);
		llog_error("Failed to open file '%s': %s\n", filename, strerror(errno));
		return NULL;
	}
	char *line = NULL;
	size_t capacity = 0;
	while(EOF != read_line(fp, &line, &capacity)) {
		if (strlen(line) == 0) {
			continue;
		}
		size_t offset = 0;
		while(' ' == line[offset] || '\t' == line[offset]) offset++; /* step over whitespace */
		if('#' == line[offset]) continue; /* skip comments */
		if(NULL == strstr(&line[offset], "->")) continue; /* skip lines that do not contain transitions */
		if(NULL == tp_parse_line(tp, &line[offset])) {
			tp_free(tp);
			llog_error("Failed to parse line '%s'\n", line);
			tp = NULL;
			break;
		}
	}
	free(line);
	fclose(fp);
	return tp;
}
