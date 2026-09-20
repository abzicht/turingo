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

import "maps"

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

func (fMmap FMmap[F]) Prune() {
	for index := range maps.Keys(fMmap) {
		cell, ok := fMmap[index]
		if !ok {
			continue
		}
		if cell.IsEmpty() {
			// preserve memory: if the cell is unset, we can remove its entry from the map.
			delete(fMmap, index)
		}
	}
}
