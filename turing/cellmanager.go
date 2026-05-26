// Author: Abzicht (https://github.com/abzicht)

package turing

// CellManager: Interface for accessing cells in a tape. Can use various
// approaches under its hood (simple array, linked list, buckets, etc.) for
// desired optimization.
type CellManager[F CellValue] interface {
	GetCell(CellIndex) *Cell[F]
	SetCell(CellIndex, *Cell[F])
}
