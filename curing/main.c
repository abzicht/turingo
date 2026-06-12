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
 *
 * =====================================================================================
 */


#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include "tm.h"
#include "llog.h"

#define assert(x) do {if(!(x)) { llog_error("Assertion failed.\n"); exit(0); }} while(0)

const char *curing_help = "curing [ARGUMENTS...]\n\
ARGUMENTS:\n\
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
	FLAG_INPUT, /* Set values in the input tape --input */
	FLAG_LEVEL, /* Set debug level */
	FLAG_HELP, /* Get help with --help or -h */
};

/**
 * Parse command line flags in a very simple way and apply those on the
 * configuration of a given Turing machine.
 */
void parse_args_tm(TuringMachine *tm, int argc, char* argv[]) {
	enum flags_e expecting = FLAG_NONE;
	for(int i = 0; i < argc; i++) {
		switch(expecting) {
			case FLAG_NONE:
			{
				/* find out, if a flag is provided */
				if(0 == strcmp("--timeout-ms", argv[i])) expecting = FLAG_TIMEOUT;
				if(0 == strcmp("--max-steps", argv[i])) expecting = FLAG_NUM_STEPS;
				if(0 == strcmp("--input", argv[i])) expecting = FLAG_INPUT;
				if(0 == strcmp("--log-level", argv[i])) expecting = FLAG_LEVEL;
				if(0 == strcmp("--help", argv[i])) expecting = FLAG_HELP;
				if(0 == strcmp("-h", argv[i])) expecting = FLAG_HELP;
				continue; /* skip this iteration, thereby skipping the flag reset below */
			}
			case FLAG_TIMEOUT:
			{
				/* handle value of flag */
				time_ms timeout_ms = atoi(argv[i]);
				tm_with_timeout(tm, timeout_ms);
				break;
			}
			case FLAG_NUM_STEPS:
			{
				uint64_t num_steps = atoi(argv[i]);
				tm_with_num_steps(tm, num_steps);
				break;
			}
			case FLAG_INPUT:
			{
				assert(tm_with_input(tm, argv[i]));
				break;
			}
			case FLAG_LEVEL:
			{
				llog_level_set(atoi(argv[i]));
				break;
			}
			case FLAG_HELP:
			{
				llog_info("%s", curing_help);
				break;
			}
		}
		expecting = FLAG_NONE; /* reset flag */
	}
}

int main(int argc, char* argv[]) {
	TuringMachine *tm = tm_create(1);
	parse_args_tm(tm, argc, argv);
	tm_run(tm);
	tm_free(tm);
	return 0;
}
