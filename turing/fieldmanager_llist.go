package turing

// FMmap: A field manager that is based on linked lists
type FMllist[F FieldValue] struct {
	list *Linkedlist[*Field[F]]
}

func NewFMllist[F FieldValue]() *FMllist[F] {
	l := new(FMllist[F])
	l.list = NewLinkedlist[*Field[F]]()
	return l
}

func (fMllist FMllist[F]) GetField(index FieldIndex) *Field[F] {
	field, ok := fMllist.list.Get(index)
	if ok {
		return field
	} else {
		field = NewField[F]()
		fMllist.list.Set(index, field)
		return field
	}
}

func (fMllist FMllist[F]) SetField(index FieldIndex, field *Field[F]) {
	fMllist.list.Set(index, field)
}
