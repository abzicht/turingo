/*
 * =====================================================================================
 *
 *       Filename:  io.h
 *
 *    Description:  Helpers for I/O
 *
 *        Version:  1.0
 *        Created:  06/25/2026 08:40:57 AM
 *
 *         Author:  abzicht (abzicht@gmail.com)
 *
 * =====================================================================================
 */

#include <stdio.h>
#include <stdint.h>
extern int read_line(FILE *f, char **out, size_t *cap);

extern uint64_t now_ns(void);

#define BREAK_ON_TIMEOUT(timeout, time_start_ns) if ((timeout) <= (now_ns() - (time_start_ns))) { break; }
