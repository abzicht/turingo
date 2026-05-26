package turing

type CellValue interface {
	Equals(CellValue) bool
}

type CellValueInt32 int32

func (f CellValueInt32) Equals(f2 CellValue) bool {
	switch f2.(type) {
	case CellValueInt32:
		return f == f2
	}
	return false
}
