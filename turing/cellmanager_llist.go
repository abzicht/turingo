package turing

// FMlist: A cell manager that is based on a linked list
type FMllist[F CellValue] struct {
	list *Linkedlist[*Cell[F]]
}

func NewFMllist[F CellValue]() *FMllist[F] {
	l := new(FMllist[F])
	l.list = NewLinkedlist[*Cell[F]]()
	return l
}

func (fMllist FMllist[F]) GetCell(index CellIndex) *Cell[F] {
	cell, ok := fMllist.list.Get(int64(index))
	if ok {
		return cell
	} else {
		cell = NewCell[F]()
		fMllist.list.Set(int64(index), cell)
		return cell
	}
}

func (fMllist FMllist[F]) SetCell(index CellIndex, cell *Cell[F]) {
	fMllist.list.Set(int64(index), cell)
}
