/*
 * =====================================================================================
 *
 *       Filename:  tm.h
 *
 *    Description:  Header for Turing Machine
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
#include "ts.h"

typedef uint64_t time_ms;

typedef struct TuringMachine_s {
	struct {
		time_ms timeout_ms;
		uint64_t num_steps;
	} config;

	struct {
		bool terminated;
		bool illegal_state;
		uint64_t step;
	} machine_state;
	TuringState *state;

	int num_working_tapes;
	Tape input;
	Tape output;
	Tape working[];
} TuringMachine;

extern TuringMachine * tm_create(int num_working_tapes);
extern void tm_free(TuringMachine *tm);

extern TuringMachine * tm_with_timeout(TuringMachine *tm, time_ms timeout_ms);
extern TuringMachine * tm_with_num_steps(TuringMachine *tm, uint64_t num_steps);
extern TuringMachine * tm_with_input(TuringMachine *tm, char *input);
extern TuringMachine * tm_with_state(TuringMachine *tm, TuringState *state);

extern TuringMachine * tm_run(TuringMachine *tm);

#endif /* TM_H */
