// Author: Abzicht (https://github.com/abzicht)

package turing

import "github.com/abzicht/gogenericfunc/fun"

// FieldIndex: Index that identifies a field in a single tape
type FieldIndex int64

type Field[F FieldValue] struct {
	value fun.Option[F]
}

// NewField: Create a new, empty field
func NewField[F FieldValue]() *Field[F] {
	field := new(Field[F])
	field.value = fun.NewNone[F]()
	return field
}

// WithValue: Extend a field with a given value
func (field *Field[F]) WithValue(value F) *Field[F] {
	field.value = fun.NewSome[F](value)
	return field
}

func (field *Field[F]) Equals(field2 *Field[F]) bool {
	val1, isInit1 := field.GetValue()
	val2, isInit2 := field2.GetValue()
	if !isInit1 && !isInit2 {
		// Both empty
		return true
	}
	return val1.Equals(val2)
}

func (field *Field[F]) GetValue() (val F, isInitialized bool) {
	switch field.value.(type) {
	case fun.Some[F]:
		return field.value.GetValue(), true
	case fun.None[F]:
		isInitialized = false
		return
	}
	panic("Unknown option type")
}

// IsEmpty: Return true, if the field has no value
func (field *Field[F]) IsEmpty() bool {
	switch field.value.(type) {
	case fun.Some[F]:
		return false
	}
	return true
}
