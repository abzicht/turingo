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
	"strings"

	"github.com/abzicht/llog"
)

const (
	SYM_IGNORE = "_"
)

// CellTransition: Either holds a new cell or indicates that this cell should be
// ignored / not updated
type CellTransition[F CellValue] struct {
	cell   *Cell[F]
	ignore bool
}

func NewCellTransition[F CellValue](cell *Cell[F]) *CellTransition[F] {
	f := new(CellTransition[F])
	f.cell = cell
	f.ignore = false
	return f
}

func NewCellTransitionIgnore[F CellValue]() *CellTransition[F] {
	f := new(CellTransition[F])
	f.cell = nil
	f.ignore = true
	return f
}
func (f *CellTransition[F]) IsIgnored() bool {
	return f.ignore
}

func (f *CellTransition[F]) Cell() *Cell[F] {
	if f.ignore {
		llog.Panic("Cannot return cell as it is supposed to be ignored")
	}
	return f.cell
}

func (f *CellTransition[F]) String() string {
	if f.ignore {
		return SYM_IGNORE
	}
	return f.cell.String()
}

// Parse a value. If value matches SYM_IGNORE, a NOOP cell transition is
// returned. Else, the provided parsing function is used for returning a cell
// transition that is initialized with a cell that is parsed using the provided
// function.
func CellTransitionParse[F CellValue](value string, parseValFn func(string) F) *CellTransition[F] {
	if strings.EqualFold(value, SYM_IGNORE) {
		return NewCellTransitionIgnore[F]()
	}
	return NewCellTransition(CellParse[F](value, parseValFn))
}
