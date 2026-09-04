/*
 * =====================================================================================
 *
 *       Filename:  main.c
 *
 *    Description: Turing machine Main Function
 *
 *        Version:  1.0
 *        Created:  06/09/2026 09:00:00 PM
 *
 *         Author:  Abzicht (abzicht@gmail.com)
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


#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include "tm.h"
#include "tp.h"
#include "llog.h"

#define assert(x) do {if(!(x)) { llog_error("Assertion failed (%s).\n", #x); exit(0); }} while(0)

const char *curing_help = "curing FILE [OPTIONS...]\n\
             FILE   : Load program from the given file.\n\
OPTIONS:\n\
--timeout-ms INT    : Stop Turing machine after the given number of milliseconds.\n\
--max-steps  INT    : Stop Turing machine after the given number of steps.\n\
--input      STRING : Parse input and write it to the input tape before starting the Turing machine.\n\
--log-level  INT    : Set log level (1: debug, 2: info (default), 3: warn, 4: error).\n\
--help -h           : Print this help.\n\
";

enum flags_e {
	FLAG_NONE = 0, /* internal state */
	FLAG_TIMEOUT, /* Set a timeout (milliseconds) with --timeout-ms */
	FLAG_NUM_STEPS, /* Set a maximum number of clock cycles with --max-steps  */
	FLAG_PROGRAM, /* Load program from FILE */
	FLAG_INPUT, /* Set values in the input tape --input */
	FLAG_LEVEL, /* Set debug level */
};

/**
 * Parse command line flags in a very simple way and apply those on the
 * configuration of a given Turing machine.
 * \retval Error code >= 0: If non-negative, program should exit with the given
 * value.
 * \retval Error code < 0: Success
 */
int parse_args_tm(time_ms *timeout_ms, uint64_t *num_steps, char** input, char** program_file, int argc, char* argv[]) {
	*timeout_ms = -1;
	*num_steps = -1;
	*input = NULL;
	*program_file = NULL;
	enum flags_e expecting = FLAG_NONE;
	for(int i = 1 /* 1: skip program name */; i < argc; i++) {
		switch(expecting) {
			case FLAG_NONE:
			{
				/* find out, if a flag is provided */
				if(0 == strcmp("--program", argv[i])) expecting = FLAG_PROGRAM;
				if(0 == strcmp("--timeout-ms", argv[i])) expecting = FLAG_TIMEOUT;
				if(0 == strcmp("--max-steps", argv[i])) expecting = FLAG_NUM_STEPS;
				if(0 == strcmp("--input", argv[i])) expecting = FLAG_INPUT;
				if(0 == strcmp("--log-level", argv[i])) expecting = FLAG_LEVEL;
				if(
					0 == strcmp("--help", argv[i]) ||
					0 == strcmp("-h", argv[i])
				) {
					llog_info("%s", curing_help);
					return 0;
				}
				continue; /* skip this iteration, thereby skipping the flag reset below */
			}
			case FLAG_TIMEOUT:
			{
				/* handle value of flag */
				*timeout_ms = atoi(argv[i]);
				break;
			}
			case FLAG_NUM_STEPS:
			{
				*num_steps = atoi(argv[i]);
				break;
			}
			case FLAG_INPUT:
			{
				*input = argv[i];
				break;
			}
			case FLAG_PROGRAM:
			{
				*program_file = argv[i];
				break;
			}
			case FLAG_LEVEL:
			{
				llog_level_set(atoi(argv[i]));
				break;
			}
		}
		expecting = FLAG_NONE; /* reset flag */
	}
	if (NULL == *program_file) {
		llog_error("No program defined. See %s --help\n", argv[0]);
		return 1;
	}
	return -1;
}

int main(int argc, char* argv[]) {
	if(getenv("DEBUG")) {
		llog_level_set(1);
	}
	time_ms timeout_ms = -1;
	uint64_t num_steps = -1;
	char *input = NULL;
	char *program_file = NULL;
	int ret_val = parse_args_tm(&timeout_ms, &num_steps, &input, &program_file, argc, argv);
	if(ret_val >= 0) exit(ret_val);

	assert(program_file);

	TuringProgram *tp = tp_parse_file(program_file);
	assert(tp); /* must not be NULL */

	TuringMachine *tm = tm_create(tp->num_working_tapes);
	assert(tm); /* must not be NULL */

	assert(tm_with_state(tm, tp->initial_state));
	assert(tm_with_timeout(tm, timeout_ms));
	assert(tm_with_num_steps(tm, num_steps));
	if(input) {
		assert(tm_with_input(tm, input));
	}
	llog_info("Input tape: ");
	tape_print(&tm->input);

	tm_run(tm);
	for(int i = 0; i < tm->num_working_tapes; i++) {
		llog_info("Working tape #%d: ", i);
		tape_print(&tm->working[i]);
	}
	llog_info("Output tape: ");
	tape_print(&tm->output);
	tm_free(tm);
	tp_free(tp);
	return 0;
}
