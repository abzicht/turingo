// Author: Abzicht (https://github.com/abzicht)

package turing

import (
	"fmt"
	"strings"

	"github.com/abzicht/gogenericfunc/fun"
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
	panic("Unknown option type")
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
	panic("Unknown option type")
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
