/*
 * =====================================================================================
 *
 *       Filename:  tm.c
 *
 *    Description: Turing machine
 *
 *        Version:  1.0
 *        Created:  06/09/2026 09:01:10 PM
 *
 *         Author:  Abzicht (abzicht@gmail.com)
 *
 * =====================================================================================
 */

#include "tm.h"
#include "llog.h"
TuringMachine * tm_init(TuringMachine *tm) {
	tm->config.timeout_ms = -1;
	tm->config.num_steps = -1;
	return tm;
}

TuringMachine * tm_with_timeout(TuringMachine *tm, time_ms timeout_ms) {
	tm->config.timeout_ms = timeout_ms;
	return tm;
}

TuringMachine * tm_with_num_steps(TuringMachine *tm, uint64_t num_steps) {
	tm->config.num_steps = num_steps;
	return tm;
}

/**
 * Parse input and write it to the input tape.
 * Expects input to be a list of ones and zeroes.
 */
TuringMachine * tm_with_input(TuringMachine *tm, char *input) {
	tape_index head = tm->input.head;
	while('\0' != *input ) {
		Cell cell_value = CELL_EMPTY;
		switch(*input) {
			case '1':
				cell_value = CELL_ONE;
				break;
			case '0':
				cell_value = CELL_ZERO;
				break;
			default:
				llog_error("Illegal input. Cannot write '%c'\n", *input);
				return NULL;
		}
		tape_write_at(&tm->input, head++, cell_value);
		input++;
	}
	return tm;
}

TuringMachine * tm_run(TuringMachine *tm) {
	return tm;
}
