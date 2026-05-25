package turing

// FMlist: A field manager that is based on a linked list
type FMllist[F FieldValue] struct {
	list *Linkedlist[*Field[F]]
}

func NewFMllist[F FieldValue]() *FMllist[F] {
	l := new(FMllist[F])
	l.list = NewLinkedlist[*Field[F]]()
	return l
}

func (fMllist FMllist[F]) GetField(index FieldIndex) *Field[F] {
	field, ok := fMllist.list.Get(int64(index))
	if ok {
		return field
	} else {
		field = NewField[F]()
		fMllist.list.Set(int64(index), field)
		return field
	}
}

func (fMllist FMllist[F]) SetField(index FieldIndex, field *Field[F]) {
	fMllist.list.Set(int64(index), field)
}
