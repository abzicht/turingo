// Author: Abzicht (https://github.com/abzicht)

package turing

// FieldManager: Interface for accessing fields in a tape. Can use various
// approaches under its hood (simple array, linked list, buckets, etc.) for
// desired optimization.
type FieldManager[F FieldValue] interface {
	GetField(FieldIndex) *Field[F]
	SetField(FieldIndex, *Field[F])
}
