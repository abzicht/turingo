/**
 * Copyright (C) 2026 Abzicht (https://github.com/abzicht)
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */
package turing

import (
	"fmt"
	"os"
)

// FileWriteLogger is a TapeLogger that logs tape write operations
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

// FileStateLogger is a StateLogger that logs state transitions to a given file
type FileStateLogger[IF, OF, F CellValue] struct {
	file *os.File
}

func NewFileStateLogger[IF, OF, F CellValue](file *os.File) *FileStateLogger[IF, OF, F] {
	s := new(FileStateLogger[IF, OF, F])
	s.file = file
	return s
}

func (s *FileStateLogger[IF, OF, F]) LogStateChange(currentState *TuringState[IF, OF, F], transition *TuringStateTransition[IF, OF, F]) {
	str := fmt.Sprintf("%s %s\n", currentState.ID(), transition.String())
	n, err := s.file.WriteString(str)
	if err != nil {
		panic(err)
	}
	if n != len(str) {
		panic(fmt.Sprintf("Failed to write all contents of \"%s\"", str))
	}
}
