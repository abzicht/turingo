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

type StdoutWriteLogger[F CellValue] struct {
}

func NewStdoutWriteLogger[F CellValue]() *StdoutWriteLogger[F] {
	return new(StdoutWriteLogger[F])
}

func (s *StdoutWriteLogger[F]) LogRead(tape *Tape[F], index CellIndex, cell *Cell[F]) {
}

func (s *StdoutWriteLogger[F]) LogMove(tape *Tape[F], indexPrev, indexNow CellIndex) {
}

func (s *StdoutWriteLogger[F]) LogWrite(tape *Tape[F], index CellIndex, cellPrev, cellCurrent *Cell[F]) {
	valCurrent, isInitialized := cellCurrent.GetValue()
	var str string
	if isInitialized {
		str = fmt.Sprintf("[%x]: %08X\n", index, valCurrent.String())
	} else {
		str = fmt.Sprintf("[%x]: ########\n", index)
	}
	n, err := os.Stdout.WriteString(str)
	if err != nil {
		panic(err)
	}
	if n != len(str) {
		panic(fmt.Sprintf("Failed to write all contents of \"%s\"", str))
	}
}
