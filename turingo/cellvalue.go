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
package turingo

import (
	"fmt"
	"strconv"

	"github.com/abzicht/llog"
)

// CellValue: A CellValue type describes the set of values that a tape can
// hold in its cells
type CellValue interface {
	Equals(CellValue) bool
	String() string
}

// CellValueInt32: For tapes that hold int32 values
type CellValueInt32 int32

func (c CellValueInt32) String() string {
	return fmt.Sprintf("%d", int32(c))
}

func (c CellValueInt32) Equals(c2 CellValue) bool {
	switch c2.(type) {
	case CellValueInt32:
		return c == c2
	}
	return false
}

func ParseCellValueInt32(input string) CellValueInt32 {
	val, err := strconv.ParseInt(input, 0, 32)
	if err != nil {
		llog.Panicf("Failed to parse '%s' as int32. Error: %s", input, err)
	}
	return CellValueInt32(val)
}

// CellValueString: For tapes that hold string values
type CellValueString string

func (c CellValueString) String() string {
	return string(c)
}

func (c CellValueString) Equals(c2 CellValue) bool {
	switch c2.(type) {
	case CellValueString:
		return c == c2
	}
	return false
}

func ParseCellValueString(val string) CellValueString {
	return CellValueString(val)
}
