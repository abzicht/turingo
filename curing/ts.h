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
 *
 * =====================================================================================
 */

#ifndef TS_H
#define TS_H
#include <stdint.h>
#include <stddef.h>
#include <stdbool.h>
#include "tape.h"

typedef uint64_t time_ms;

struct TuringState_s;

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
	/* Note for input: postcondition cell value is always being ignored */
	CellTransition input;
	/* Note for output: precondition cell value and postcondition tape move
	 * direction is always being ignored
	 */
	CellTransition output;
	CellTransition working[];
} TuringStateTransition;

typedef struct TuringState_s {
	size_t num_transitions;
	TuringStateTransition **transitions;
	/* pointer to an array of pointers.. Yeah, that's necessary. We want
	 * pointers to TuringState objects to be constants, so we cannot realloc
	 * them, should transitions be added. */
	char name[];
} TuringState;

extern TuringState* ts_create(char* name);
extern TuringState* ts_parse_line(TuringState *ts, char *line, char **name_state_next);
extern TuringState* ts_add_transition(TuringState *ts, TuringStateTransition *ts_transition);
extern void ts_free(TuringState *ts);
extern char *ts_parse_name(char * line);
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
