package turing

import "strings"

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
		panic("Cannot return cell as it is supposed to be ignored")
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
