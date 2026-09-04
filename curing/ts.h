/*
 * =====================================================================================
 *
 *       Filename:  ts.h
 *
 *    Description:  Header for Turing states
 *
 *        Version:  1.0
 *        Created:  06/12/2026 09:05:58 PM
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

#ifndef TS_H
#define TS_H
#include <stdint.h>
#include <stddef.h>
#include <stdbool.h>
#include "tape.h"

typedef int64_t time_ms;

struct TuringState_s;


typedef enum CellTransitionParse_e {
	CELL_TRANSITION_PARSE_PRECONDITION = 0,
	CELL_TRANSITION_PARSE_RESULT_CELL,
	CELL_TRANSITION_PARSE_RESULT_DIRECTION,
} CellTransitionParse;

typedef struct CellTransition_s {
	struct {
		bool cell_is_ignored;
		Cell value;
	} precondition;
	struct {
		bool cell_is_ignored;
		Cell value;
		TapeDirection direction;
	} postcondition;
} CellTransition;

typedef struct TuringStateTransition_s {
	struct TuringState_s *state_next;
	int num_working_tapes;
	/* Note for input: postcondition cell value is always being ignored */
	CellTransition input;
	/* Note for output: precondition cell value and postcondition tape move
	 * direction is always being ignored
	 */
	CellTransition output;
	CellTransition working[];
} TuringStateTransition;

typedef struct TuringState_s {
	int num_transitions;
	TuringStateTransition **transitions;
	/* pointer to an array of pointers.. Yeah, that's necessary. We want
	 * pointers to TuringState objects to be constants, so we cannot realloc
	 * them, should transitions be added. */
	char name[];
} TuringState;

extern TuringState* ts_create(char* name);
extern CellTransition * ts_transition_parse_cell(CellTransition * ct, CellTransitionParse type, char value);
extern TuringStateTransition* ts_parse_line(char **name_state, char **name_state_next, char *line);
extern TuringState* ts_add_transition(TuringState *ts, TuringStateTransition *ts_transition);
extern void ts_free(TuringState *ts);
extern char *ts_parse_name(char * line);

extern TuringStateTransition *ts_find_transition(TuringState *ts, Tape *input, Tape *working);

extern Tape * ct_apply(CellTransition *cs, Tape *tape);
/**
 * \def ts_is_terminating
 * \brief Determine, if a state is terminating. This is equivalent to the state
 * having no further transitions.
 * \param ts Pointer to TuringState
 *
 * \retval TRUE. State has no transitions and, hence, is terminating.
 * \retval FALSE. State has transitions and, hence, is not terminating.
 */
#define ts_is_terminating(ts) (0 == (ts)->num_transitions)
#endif /* TS_H */
