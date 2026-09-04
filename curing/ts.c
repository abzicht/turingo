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

#include <stdint.h>
#include <stddef.h>
#include <stdbool.h>
#include <string.h>
#include "ts.h"
#include "tape.h"
#include "llog.h"

static void ct_print_debug(CellTransition *ct);
CellTransition * ts_transition_parse_output_cell(CellTransition * ct, char value);

/**
 * \brief Create a new Turing state with a given name.
 * \param name Name of the Turing state.
 * \retval Pointer to new Turing state.
 */
TuringState* ts_create(char* name) {
	TuringState* ts = malloc(sizeof(TuringState) + strlen(name)+1);
	memcpy(ts->name, name, strlen(name)+1);
	ts->num_transitions = 0;
	ts->transitions = NULL;
	return ts;
}

/**
 * \brief Free a given Turing state's memory.
 * \param ts Pointer to Turing state that should be freed.
 */
void ts_free(TuringState *ts) {
	for(int i = 0; i < ts->num_transitions; i++) {
		free(ts->transitions[i]);
	}
	free(ts->transitions);
	free(ts);
}

/**
 * \brief Add a transition to a given state
 * \param ts Pointer to Turing state that the transition should be added to.
 * \param ts_transition The transition to add.
 *
 * Appends to (reallocates) Turing state's transition array.
 *
 * \retval Pointer to Turing state on success.
 * \retval NULL on failure.
 */
TuringState * ts_add_transition(TuringState *ts, TuringStateTransition *ts_transition) {
	TuringStateTransition **tmp = reallocarray((ts)->transitions, ++(ts)->num_transitions, sizeof(TuringStateTransition*));
	if (NULL == tmp) {
		return NULL;
	}
	(ts)->transitions = tmp;
	(ts)->transitions[(ts)->num_transitions-1] = ts_transition;
	return ts;
}

typedef enum ts_parser_state_e {
	TS_PARSER_PRECOND_STATE_NAME = 0,
	TS_PARSER_PRECOND_VALUE,
	TS_PARSER_RESULT_STATE_NAME,
	TS_PARSER_RESULT_VALUE,
	TS_PARSER_RESULT_DIRECTION,
	TS_PARSER_RESULT_OUTPUT_VALUE,
	TS_PARSER_FINISHED,
} ts_parser_state;

/**
 * \brief Parse a line
 *
 * Expected line format:
 * "{state name (precondition)} {tape states (precondition)} -> {tape states
 * (result)} {tape moves (result)} {state name (result)}"
 *
 * "tape moves" must be characters of type TapeDirectionSym.
 * Entries of the same type can be separates by
 * whitespace.
 *
 * Example:
 * "state1 0 1 1 -> state2 0 0 R N N 1"
 * Explanation: "In state1, if input tape is in state 0 and working tapes 1 and 2
 * are in state 1, then set working tapes 1 and 2 to state 0, write state 1 to
 * output tape, move input tape to the right and keep location of working
 * tapes."
 *
 * \param name_state Will be set to the name of the state
 * that must be active for the given transition.
 * \param name_state_next Will be set to the name of the state that is reached by the given transition.
 * \param line Line to parse. Must be in the format described above.
 *
 * \retval New TuringStateTransition, if parsing succeeded.
 * \retval NULL if parsing failed.
 */
TuringStateTransition* ts_parse_line(char **name_state, char **name_state_next, char *line) {
	TuringStateTransition *ts_transition = malloc(sizeof(TuringStateTransition));
	ts_transition->num_working_tapes = 0;

	ts_parser_state parser_state = TS_PARSER_PRECOND_STATE_NAME;
	size_t const line_length = strlen(line)+1;
	size_t i_prev = 0; /* index of first character in currently processed token */
	size_t current_tape = 0;
	llog_debug("Parsing line '%s'\n", line);
	for(size_t i = 0; i < line_length; i++) {
		switch(line[i]) {
		case ' ':
			if(i_prev == i) {
				/* Last char was whitespace, this char is whitespace/zero-byte. Skip
				 * it! */
				i_prev = i + 1;
				continue;
			}
			break;
		default:
			break;
		}
		switch(parser_state) {
		case TS_PARSER_PRECOND_STATE_NAME:
			switch(line[i]) {
			case ' ':
				parser_state = TS_PARSER_PRECOND_VALUE;
				*name_state = strndup(&line[0], i);
				i_prev = i + 1;
				break;
			default:
				break;
			}
			break;
		case TS_PARSER_PRECOND_VALUE:
			switch(line[i]) {
			case CELL_SYM_ZERO:
			case CELL_SYM_ONE:
			case CELL_SYM_EMPTY:
			case CELL_SYM_IGNORE:
			{
				if (0 == current_tape) {
					if(NULL == ts_transition_parse_cell(&ts_transition->input, CELL_TRANSITION_PARSE_PRECONDITION, line[i])) {
						goto err;
					}
				} else {
					ts_transition->num_working_tapes++;
					ts_transition = realloc(ts_transition, sizeof(TuringStateTransition) + ts_transition->num_working_tapes * sizeof(CellTransition));
					if(NULL == ts_transition) {
						llog_error("Failed to reallocate transition\n");
						return NULL;
					}
					if(NULL == ts_transition_parse_cell(&ts_transition->working[current_tape-1], CELL_TRANSITION_PARSE_PRECONDITION, line[i])) {
						goto err;
					}
				}
				current_tape++;
				break;
			}
			case '-':
				if (i+1 <= line_length && '>' == line[i+1]) {
					/* we found the '->' token */
					i++; /* skip '>' */
					i_prev = i + 1;
					current_tape=0;
					parser_state = TS_PARSER_RESULT_STATE_NAME;
				}
				break;
			case ' ':
			default:
				/* ignore */
				break;
			}
			break;
		case TS_PARSER_RESULT_STATE_NAME:
			switch(line[i]) {
			case ' ':
				parser_state = TS_PARSER_RESULT_VALUE;
				*name_state_next = strndup(&line[i_prev], i - i_prev);
				i_prev = i + 1;
				break;
			default:
				break;
			}
			break;
		case TS_PARSER_RESULT_VALUE:
			switch(line[i]) {
			case CELL_SYM_ZERO:
			case CELL_SYM_ONE:
			case CELL_SYM_EMPTY:
			case CELL_SYM_IGNORE:
				if(current_tape >= ts_transition->num_working_tapes) {
					goto err;
				} else if(NULL == ts_transition_parse_cell(&ts_transition->working[current_tape++], CELL_TRANSITION_PARSE_RESULT_CELL, line[i])) {
					goto err;
				}
				break;
			case ' ':
			default:
				if(current_tape >= ts_transition->num_working_tapes) {
					parser_state = TS_PARSER_RESULT_DIRECTION;
					current_tape = 0;
				}
				/* ignore */
				break;
			}
			break;
		case TS_PARSER_RESULT_DIRECTION:
			switch(line[i]) {
			case MOVE_SYM_LEFT:
			case MOVE_SYM_NONE:
			case MOVE_SYM_RIGHT:
				if (0 == current_tape) {
					if(NULL == ts_transition_parse_cell(&ts_transition->input, CELL_TRANSITION_PARSE_RESULT_DIRECTION, line[i])) {
						goto err;
					}
					ts_transition->input.postcondition.cell_is_ignored = true; /* we don't write to input */
				} else if (ts_transition->num_working_tapes > current_tape - 1) {
					if(NULL == ts_transition_parse_cell(&ts_transition->working[current_tape -1], CELL_TRANSITION_PARSE_RESULT_DIRECTION, line[i])) {
						goto err;
					}
				}
				if (ts_transition->num_working_tapes <= current_tape) {
					parser_state = TS_PARSER_RESULT_OUTPUT_VALUE;
				}
				current_tape++;
				break;
			case ' ':
			default:
				/* ignore */
				break;
			}
			break;
		case TS_PARSER_RESULT_OUTPUT_VALUE:
			switch(line[i]) {
			case CELL_SYM_ZERO:
			case CELL_SYM_ONE:
			case CELL_SYM_EMPTY:
			case CELL_SYM_IGNORE:
				if(NULL == ts_transition_parse_output_cell(&ts_transition->output, line[i])) {
					goto err;
				}
				parser_state = TS_PARSER_FINISHED;
				break;
			case ' ':
			default:
				/* ignore */
				break;
			}
			break;
			case TS_PARSER_FINISHED:
				break;
		}
	}
	if(TS_PARSER_FINISHED != parser_state) {
		/* failed to fully parse line */
err:
		free(ts_transition);
		return NULL;
	}
	llog_debug("Finished parsing transition. Input: ");
	ct_print_debug(&ts_transition->input);
	for(int i = 0; i < ts_transition->num_working_tapes; i++) {
	llog_debug("; Working %d: ", i);
		ct_print_debug(&ts_transition->working[i]);
	}
	llog_debug("; Output: ");
	ct_print_debug(&ts_transition->output);
	llog_debug("\n");
	return ts_transition;
}

/**
 * \brief Apply a given character and parse type on a CellTranstion
 * \param ct The CellTransition to update
 * \param type The type that must be updated
 * \param value The symbol that should be applied on the given CellTransition
 *
 * Example
 * ts_transition_parse_cell(ct, CELL_TRANSITION_PARSE_RESULT_CELL, CELL_SYM_EMPTY);
 *
 * \retval NULL: Updating the CellTransition failed due to an invalid type or symbol.
 * \retval Pointer to ct: Success
 */
CellTransition * ts_transition_parse_cell(CellTransition * ct, CellTransitionParse type, char value) {
	switch(type) {
	case CELL_TRANSITION_PARSE_PRECONDITION:
		if (CELL_SYM_IGNORE == value) {
			ct->precondition.cell_is_ignored = true;
		} else {
			Cell cell = cell_from_sym(value);
			if(cell < 0) {
				llog_error("Failed to parse %c (0x%x) as cell\n", value, value);
				return NULL;
			}
			ct->precondition.value = cell;
			ct->precondition.cell_is_ignored = false;
			break;
		}
		break;
	case CELL_TRANSITION_PARSE_RESULT_CELL:
		if (CELL_SYM_IGNORE == value) {
			ct->postcondition.cell_is_ignored = true;
		} else {
			Cell cell = cell_from_sym(value);
			if(cell < 0) {
				llog_error("Failed to parse %c (0x%x) as cell\n", value, value);
				return NULL;
			}
			ct->postcondition.value = cell;
			ct->postcondition.cell_is_ignored = false;
			break;
		}
		break;
	case CELL_TRANSITION_PARSE_RESULT_DIRECTION:
	{
		TapeDirection dir = tape_direction_from_sym(value);
		if(dir < -1) {
				llog_error("Failed to parse '%c' (0x%x) as move direction\n", value, value);
				return NULL;
		}
		ct->postcondition.direction = dir;
		break;
	}
	default:
		llog_error("Failed to parse cell: unknown type 0x%x\n", type);
		return NULL;
	}
	return ct;
}

/**
 * \brief Parse a CellTransition for the output tape
 * Sets the direction of the output tape to MOVE_RIGHT, if a value was written
 * \retval NULL: Parse failure
 * \retval Pointer to ct: Success
 */
CellTransition * ts_transition_parse_output_cell(CellTransition * ct, char value) {
	ct = ts_transition_parse_cell(ct, CELL_TRANSITION_PARSE_RESULT_CELL, value);
	if(NULL == ct) return NULL;
	ct->postcondition.direction = ct->postcondition.cell_is_ignored ? MOVE_NONE : MOVE_RIGHT;
	return ct;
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

/**
 * \brief Find a transition of the current state that matches the given input
 * and working tapes.
 * \param working Array with as many working tapes as expected by the
 * transitions of the given Turing state.
 *
 * \retval NULL If no transition is found
 * \retval Pointer to transition, if a matching transition is found
 */
TuringStateTransition *ts_find_transition(TuringState *ts, Tape *input, Tape *working) {
	Cell input_val = tape_read(input);
	for(int i = 0; i < ts->num_transitions; i++) {
		bool match = true;
		CellTransition *input_precond = &ts->transitions[i]->input;
		if(!input_precond->precondition.cell_is_ignored) {
			if(input_precond->precondition.value != input_val) {
				match = false;
			}
		}
		if(!match) continue;
		for(int j = 0; j < ts->transitions[i]->num_working_tapes; j++) {
			CellTransition *working_precond = &ts->transitions[i]->working[j];
			if(!working_precond->precondition.cell_is_ignored) {
				if(working_precond->precondition.value != tape_read(&working[j])) {
					match = false;
					break;
				}
			}
		}
		if (match) return ts->transitions[i];
	}
	return NULL;
}

/**
 * \brief Apply a cell transition on a given tape
 */
Tape * ct_apply(CellTransition *ct, Tape *tape) {
	if(!ct->postcondition.cell_is_ignored) {
		tape_write(tape, ct->postcondition.value);
	}
	tape_move(tape, ct->postcondition.direction);
	return tape;
}

/**
 * \brief Print debug information for the given cell transition.
 */
static void ct_print_debug(CellTransition *ct) {
	if (ct->precondition.cell_is_ignored) {
		llog_debug("Precondition (Value ignored) ");
	} else {
		llog_debug("Precondition (Value '%c') ", cell_sym(ct->precondition.value));
	}
	if (ct->postcondition.cell_is_ignored) {
		llog_debug("Postcondition (Value ignored, direction '%c')", tape_direction_sym(ct->postcondition.direction));
	} else {
		llog_debug("Postcondition (Value '%c', direction '%c')", cell_sym(ct->postcondition.value), tape_direction_sym(ct->postcondition.direction));
	}
}
