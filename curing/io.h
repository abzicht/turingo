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

#include <stdio.h>
#include <stdint.h>
extern int read_line(FILE *f, char **out, size_t *cap);

extern uint64_t now_ns(void);

#define BREAK_ON_TIMEOUT(timeout, time_start_ns) if ((timeout) <= (now_ns() - (time_start_ns))) { break; }
