// Author: Abzicht (https://github.com/abzicht)

package turing

// FieldManager: Interface for accessing fields in a tape. Can use various
// approaches under its hood (simple array, linked list, buckets, etc.) for
// desired optimization.
type FieldManager[F FieldValue] interface {
	GetField(FieldIndex) *Field[F]
	SetField(FieldIndex, *Field[F])
}

// FMmap: A field manager that is based on go's map
type FMmap[F FieldValue] map[FieldIndex]*Field[F]

func NewFMmap[F FieldValue]() FMmap[F] {
	return make(FMmap[F], 1e2)
}

func (fMmap FMmap[F]) GetField(index FieldIndex) *Field[F] {
	field, ok := fMmap[index]
	if ok {
		return field
	} else {
		field = NewField[F]()
		fMmap[index] = field
		return field
	}
}

func (fMmap FMmap[F]) SetField(index FieldIndex, field *Field[F]) {
	fMmap[index] = field
}
