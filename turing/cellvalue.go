package turing

import (
	"fmt"
	"strconv"
)

// CellValue: A CellValue type describes the set of values that a tape can
// hold in its cells
type CellValue interface {
	Equals(CellValue) bool
	String() string
}

// CellValueInt32: For tapes that hold int32 values
type CellValueInt32 int32

func (f CellValueInt32) String() string {
	return fmt.Sprintf("0x%08X", int32(f))
}

func (f CellValueInt32) Equals(f2 CellValue) bool {
	switch f2.(type) {
	case CellValueInt32:
		return f == f2
	}
	return false
}

func ParseCellValueInt32(input string) CellValueInt32 {
	val, err := strconv.ParseInt(input, 0, 32)
	if err != nil {
		panic(fmt.Sprintf("Failed to parse '%s' as int32. Error: %s", input, err))
	}
	return CellValueInt32(val)
}
