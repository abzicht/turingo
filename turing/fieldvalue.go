package turing

type FieldValue interface {
	Equals(FieldValue) bool
}

type FieldValueInt32 int32

func (f FieldValueInt32) Equals(f2 FieldValue) bool {
	switch f2.(type) {
	case FieldValueInt32:
		return f == f2
	}
	return false
}
