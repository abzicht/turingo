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

#endif /* TS_H */
