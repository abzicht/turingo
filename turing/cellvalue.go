/**
 * Copyright (C) 2026 Abzicht (https://github.com/abzicht)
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
 */
package turing

import (
	"fmt"
	"strconv"
)

// CellValue: A CellValue type describes the set of values that a tape can
// hold in its cells
type CellValue interface {
	Equals(CellValue) bool
	String() string
}

// CellValueInt32: For tapes that hold int32 values
type CellValueInt32 int32

func (f CellValueInt32) String() string {
	return fmt.Sprintf("%d", int32(f))
}

func (f CellValueInt32) Equals(f2 CellValue) bool {
	switch f2.(type) {
	case CellValueInt32:
		return f == f2
	}
	return false
}

func ParseCellValueInt32(input string) CellValueInt32 {
	val, err := strconv.ParseInt(input, 0, 32)
	if err != nil {
		panic(fmt.Sprintf("Failed to parse '%s' as int32. Error: %s", input, err))
	}
	return CellValueInt32(val)
}
