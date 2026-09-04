/*
 * =====================================================================================
 *
 *       Filename:  io.c
 *
 *    Description:  Helpers for I/O, i.e., everything with side effects
 *
 *        Version:  1.0
 *        Created:  06/25/2026 08:41:28 AM
 *
 *         Author:  abzicht (abzicht@gmail.com)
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
#include <stdlib.h>
#include <stdio.h>
#include <stdint.h>
#include <time.h>
#include "io.h"

/**
 * \brief Read a line from a file and return a pointer to the line
 *
 * Size of line is not limited.
 *
 * When reading multiple lines, keep calling this function with the same line buffer
 * and capacity pointers, do not free them in-between. This enables reuse of
 * the already allocated memory space.
 * After reading the last line, free the line buffer.
 *
 * \param f Pointer to file
 * \param out Pointer to line buffer. Must be NULL on initial call. Does not contain newline character '\n', string terminates with '\0'.
 * \param cap Capacity of line buffer. Must be 0 on initial call.
 *
 * \retval EOF If EOF is reached, then EOF is returned and no valid line is in the line buffer.
 * \retval -1: Error occurred, line could not be read.
 * \retval String length >= 0. This corresponds to the string length in the line buffer.
 */
int read_line(FILE *f, char **out, size_t *cap) {
    if (*out == NULL || *cap == 0) {
        *cap = 256;
        *out = malloc(*cap);
        if (!*out) return -1;
    }

    size_t len = 0;
    int c;

    while ((c = fgetc(f)) != EOF) {
        if (len + 1 >= *cap) {
            size_t newcap = *cap * 2;
            char *p = realloc(*out, newcap);
            if (!p) return -1;
            *out = p;
            *cap = newcap;
        }
        if (c == '\n') break;
        (*out)[len++] = (char)c;
    }

    if (c == EOF && len == 0) return EOF; // no more lines
    (*out)[len] = '\0';
    return len;
}

/**
 * \brief Return current time in nanoseconds
 */
uint64_t now_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (uint64_t)ts.tv_sec * 1000000000ull + (uint64_t)ts.tv_nsec;
}
