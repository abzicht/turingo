/*
 * =====================================================================================
 *
 *       Filename:  tm.h
 *
 *    Description: Header for Turing Machine
 *
 *        Version:  1.0
 *        Created:  06/09/2026 09:02:13 PM
 *
 *         Author:  abzicht (abzicht@gmail.com)
 *
 * =====================================================================================
 */

#ifndef TM_H
#define TM_H
#include <stdint.h>
#include <stddef.h>
#include <stdbool.h>
#include "tape.h"

typedef uint64_t time_ms;

struct TuringState_s;

typedef struct CellTransition_s {
	bool cell_is_ignored;
	Cell value;
	TapeDirection direction;
} CellTransition;

typedef struct TuringStatePrecondition_s {
	CellTransition input;
	CellTransition working[];
} TuringStatePrecondition;

typedef struct TuringStateTransition_s {
	TuringStatePrecondition *precondition;
	struct {
		struct TuringState_s *state_next;
		CellTransition output;
		CellTransition working[];
	} next;
} TuringStateTransition;

typedef struct TuringState_s {
	TuringStateTransition *transition[];
} TuringState;

typedef struct TuringMachine_s {
	struct {
		time_ms timeout_ms;
		uint64_t num_steps;
	} config;

	struct {
		bool terminated;
		bool illegal_state;
	} machine_state;
	TuringState *state;

	size_t num_working_tapes;
	Tape input;
	Tape output;
	Tape working[];
} TuringMachine;

extern TuringMachine * tm_create(size_t num_working_tapes);
extern void tm_free(TuringMachine *tm);

extern TuringMachine * tm_with_timeout(TuringMachine *tm, time_ms timeout_ms);
extern TuringMachine * tm_with_num_steps(TuringMachine *tm, uint64_t num_steps);
extern TuringMachine * tm_with_input(TuringMachine *tm, char *input);
extern TuringMachine * tm_with_state(TuringMachine *tm, TuringState *state);

extern TuringMachine * tm_run(TuringMachine *tm);

#endif /* TM_H */
