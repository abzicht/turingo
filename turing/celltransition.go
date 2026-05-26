package turing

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
