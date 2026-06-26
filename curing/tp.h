/*
 * =====================================================================================
 *
 *       Filename:  tp.h
 *
 *    Description: Header for tp.c.
 *
 *        Version:  1.0
 *        Created:  06/16/2026 09:28:05 PM
 *
 *         Author:  abzicht (abzicht@gmail.com)
 *
 * =====================================================================================
 */


#ifndef TP_H
#define TP_H
#include <stdint.h>
#include <stddef.h>
#include <stdbool.h>
#include "ts.h"

#define NAME_INITIAL_STATE "main"
typedef struct TuringProgram_s {
	TuringState *initial_state;
	TuringState *latest_modified_state; /* modified as in added/extended during line parsing */
	int num_working_tapes;
	int num_states;
	TuringState **states;
} TuringProgram;

extern TuringProgram* tp_create();
extern TuringProgram* tp_parse_file(char *filename);
extern TuringProgram* tp_parse_line(TuringProgram* tp, char *line);
extern void tp_free(TuringProgram *tp);
#endif /* TP_H */
