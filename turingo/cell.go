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
	"strings"

	"github.com/abzicht/gogenericfunc/fun"
	"github.com/abzicht/llog"
)

const (
	SYM_EMPTY_CELL = "#"
)

// CellIndex: Index that identifies a cell in a single tape
type CellIndex int64

func (c CellIndex) String() string {
	return fmt.Sprintf("%d", int64(c))
}

type Cell[F CellValue] struct {
	value fun.Option[F]
}

// NewCell: Create a new, empty cell
func NewCell[F CellValue]() *Cell[F] {
	cell := new(Cell[F])
	cell.value = fun.NewNone[F]()
	return cell
}

// WithValue: Extend a cell with a given value
func (cell *Cell[F]) WithValue(value F) *Cell[F] {
	cell.value = fun.NewSome[F](value)
	return cell
}

func (cell *Cell[F]) Equals(cell2 *Cell[F]) bool {
	val1, isInit1 := cell.GetValue()
	val2, isInit2 := cell2.GetValue()
	if (!isInit1) && (!isInit2) {
		// Both empty
		return true
	}
	if (isInit1) && (isInit2) {
		// Both filled
		return val1.Equals(val2)
	}
	// One is filled, one is not
	return false
}

func (cell *Cell[F]) GetValue() (val F, isInitialized bool) {
	switch cell.value.(type) {
	case fun.Some[F]:
		return cell.value.GetValue(), true
	case fun.None[F]:
		isInitialized = false
		return
	}
	llog.Panic("Unknown option type")
	panic("Should not be reached")
}

// IsEmpty: Return true, if the cell has no value
func (cell *Cell[F]) IsEmpty() bool {
	switch cell.value.(type) {
	case fun.Some[F]:
		return false
	}
	return true
}

func (cell *Cell[F]) String() string {
	switch cell.value.(type) {
	case fun.Some[F]:
		return cell.value.GetValue().String()
	case fun.None[F]:
		return SYM_EMPTY_CELL
	}
	llog.Panic("Unknown option type")
	panic("Should not be reached")
}

// Parse a value. If value matches SYM_EMPTY_CELL, an empty cell is returned.
// Else, the provided parsing function is used for returning a cell that is
// initialized with the parsed value
func CellParse[F CellValue](value string, parseValFn func(string) F) *Cell[F] {
	if strings.EqualFold(value, SYM_EMPTY_CELL) {
		return NewCell[F]()
	}
	return NewCell[F]().WithValue(parseValFn(value))
}
