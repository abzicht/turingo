package turing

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
