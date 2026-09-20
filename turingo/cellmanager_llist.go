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

func (fMllist FMllist[F]) Prune() {
	for index, cell := range fMllist.list.Enumerate() {
		if cell.IsEmpty() {
			// preserve memory: if the cell is unset, we can remove its entry from the map.
			fMllist.list.Unset(index)
		}
	}
}
