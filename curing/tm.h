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
#include "tape.h"

typedef uint64_t time_ms;

typedef struct tm_s {

	Tape input;
	Tape working;
	Tape output;
	struct {
		time_ms timeout_ms;
		uint64_t num_steps;
	} config;

} TuringMachine;

extern TuringMachine * tm_init(TuringMachine *tm);

extern TuringMachine * tm_with_timeout(TuringMachine *tm, time_ms timeout_ms);
extern TuringMachine * tm_with_num_steps(TuringMachine *tm, uint64_t num_steps);
extern TuringMachine * tm_with_input(TuringMachine *tm, char *input);

extern TuringMachine * tm_run(TuringMachine *tm);

#endif /* TM_H */
