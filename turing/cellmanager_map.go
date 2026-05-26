package turing

// FMmap: A cell manager that is based on go's map
type FMmap[F CellValue] map[CellIndex]*Cell[F]

func NewFMmap[F CellValue]() FMmap[F] {
	return make(FMmap[F], 1e2)
}

func (fMmap FMmap[F]) GetCell(index CellIndex) *Cell[F] {
	cell, ok := fMmap[index]
	if ok {
		return cell
	} else {
		cell = NewCell[F]()
		fMmap[index] = cell
		return cell
	}
}

func (fMmap FMmap[F]) SetCell(index CellIndex, cell *Cell[F]) {
	fMmap[index] = cell
}
