package turing

import (
	"fmt"
	"os"
)

// TapeLogger: Logger for tape updates
type TapeLogger[F CellValue] interface {
	LogRead(*Tape[F], CellIndex, *Cell[F])
	LogWrite(*Tape[F], CellIndex, *Cell[F], *Cell[F])
	LogMove(*Tape[F], CellIndex, CellIndex)
}

type FileWriteLogger[F CellValue] struct {
	file *os.File
}

func NewFileWriteLogger[F CellValue](file *os.File) *FileWriteLogger[F] {
	s := new(FileWriteLogger[F])
	s.file = file
	return s
}

func (s *FileWriteLogger[F]) LogRead(tape *Tape[F], index CellIndex, cell *Cell[F]) {
}

func (s *FileWriteLogger[F]) LogMove(tape *Tape[F], indexPrev, indexNow CellIndex) {
}

func (s *FileWriteLogger[F]) LogWrite(tape *Tape[F], index CellIndex, cellPrev, cellCurrent *Cell[F]) {
	valCurrent, isInitialized := cellCurrent.GetValue()
	var str string
	if isInitialized {
		str = fmt.Sprintf("[%x]: %s\n", index, valCurrent.String())
	} else {
		str = fmt.Sprintf("[%x]: #\n", index)
	}
	n, err := s.file.WriteString(str)
	if err != nil {
		panic(err)
	}
	if n != len(str) {
		panic(fmt.Sprintf("Failed to write all contents of \"%s\"", str))
	}
}
