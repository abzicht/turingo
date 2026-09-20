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

// CellManager: Interface for accessing cells in a tape. Can use various
// approaches under its hood (simple array, linked list, buckets, etc.) for
// desired optimization.
type CellManager[F CellValue] interface {
	GetCell(CellIndex) *Cell[F]
	SetCell(CellIndex, *Cell[F])
	// If applicable for the implementation, prune removes all empty cells from the underlying data structure.
	Prune()
}
