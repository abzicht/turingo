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
package turingo_plugins

import "github.com/abzicht/turingo/turingo"

// NamespaceLogger keeps track of utilized states and tapes at runtime and
// sorts them into namespaces.
type NamespaceLogger[F turingo.CellValue] struct {
}

func NewNamespaceLogger[F turingo.CellValue]() *NamespaceLogger[F] {
	n := new(NamespaceLogger[F])
	return n
}

func (n *NamespaceLogger[F]) LogStateChange(state *turingo.TuringState[F], transition *turingo.TuringStateTransition[F]) {
}

func (n *NamespaceLogger[F]) LogRead(tape *turingo.Tape[F], index turingo.CellIndex, cell *turingo.Cell[F]) {
}

func (n *NamespaceLogger[F]) LogMove(tape *turingo.Tape[F], indexPrev, indexNow turingo.CellIndex) {
}

func (n *NamespaceLogger[F]) LogWrite(tape *turingo.Tape[F], index turingo.CellIndex, cellPrev, cellCurrent *turingo.Cell[F]) {
}
