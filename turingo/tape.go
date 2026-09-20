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

package turingo

import (
	"fmt"

	"github.com/abzicht/gogenericfunc/fun"
	"github.com/abzicht/llog"
)

const (
	SYM_TAPE_HEAD   = "head"
	SYM_INPUT_TAPE  = TapeID("in")
	SYM_OUTPUT_TAPE = TapeID("out")
)

type TapeID string

// The input/output/working tape of a Turing Machine. Holds a manager of the
// tape's cells and the current tape head.
type Tape[F CellValue] struct {
	head        CellIndex                 // The head location of the tape writer
	cellManager CellManager[F]            // The "medium" that holds the tape's cells
	logger      fun.Option[TapeLogger[F]] // A logger for recording operations
	cellMin     CellIndex                 // The non-empty cell on the tape with the minimum index
	cellMax     CellIndex                 // The non-empty cell on the tape with the highest index
}

// NewTape: Create a new tape with a given head position. Assigns a cell
// manager to the tape
func NewTape[F CellValue](head CellIndex, cellManager CellManager[F]) *Tape[F] {
	tape := new(Tape[F])
	tape.head = head
	tape.cellMin = head
	tape.cellMax = head
	tape.cellManager = cellManager
	tape.logger = fun.NewNone[TapeLogger[F]]()
	return tape
}

// Extend the tape with a logger that logs read/write/move events
func (tape *Tape[F]) WithLogger(tapeLogger TapeLogger[F]) *Tape[F] {
	tape.logger = fun.NewSome[TapeLogger[F]](tapeLogger)
	return tape
}

// Internal. Move the head to the given index
func (tape *Tape[F]) MoveTo(index CellIndex) *Tape[F] {
	tape.logger.FlatMap(func(logger TapeLogger[F]) fun.Option[TapeLogger[F]] {
		logger.LogMove(tape, tape.head, index)
		return tape.logger
	})
	tape.head = index
	return tape
}

// Move the head on the tape
func (tape *Tape[F]) Move(move TapeDirection) *Tape[F] {
	index := tape.head
	switch move {
	case TapeMoveLeft:
		index = tape.head - 1
	case TapeMoveRight:
		index = tape.head + 1
	case TapeMoveNone:
		// nothing
	default:
		llog.Panic(fmt.Sprintf("Unknown move direction: %v", move))
	}
	return tape.MoveTo(index)
}

// Internal. Read the cell at the given index
func (tape *Tape[F]) ReadAt(index CellIndex) *Cell[F] {
	cell := tape.cellManager.GetCell(index)
	tape.logger.FlatMap(func(logger TapeLogger[F]) fun.Option[TapeLogger[F]] {
		logger.LogRead(tape, index, cell)
		return tape.logger
	})
	return cell
}

// Read the cell that the head is currently located at
func (tape *Tape[F]) Read() *Cell[F] {
	return tape.ReadAt(tape.head)
}

// Read the value of the cell that the head is currently located at
func (tape *Tape[F]) ReadValue() (val F, isInitialized bool) {
	return tape.Read().GetValue()
}

// Internal. Write a cell at the given index.
func (tape *Tape[F]) WriteTo(index CellIndex, cell *Cell[F]) *Tape[F] {
	cellPrev := tape.cellManager.GetCell(index)
	tape.logger.FlatMap(func(logger TapeLogger[F]) fun.Option[TapeLogger[F]] {
		logger.LogWrite(tape, index, cellPrev, cell)
		return tape.logger
	})
	tape.cellManager.SetCell(index, cell)
	tape.updateMinMax(index)
	return tape
}

// Write the cell that the head is currently located at
func (tape *Tape[F]) Write(cell *Cell[F]) *Tape[F] {
	return tape.WriteTo(tape.head, cell)
}

// Write a value to the cell that the head is currently located at
func (tape *Tape[F]) WriteValue(val F) *Tape[F] {
	return tape.Write(NewCell[F]().WithValue(val))
}

// Clear the cell that the head is currently located at
func (tape *Tape[F]) Clear() *Tape[F] {
	return tape.WriteTo(tape.head, NewCell[F]())
}

// Update min/max values
func (tape *Tape[F]) updateMinMax(index CellIndex) *Tape[F] {
	if index > tape.cellMax {
		tape.cellMax = index
	}
	if index < tape.cellMin {
		tape.cellMin = index
	}
	return tape
}

// Write all values in a slice to the tape, starting at the given index.
// Does not log operations
func (tape *Tape[F]) InitializeCells(index CellIndex, cells []*Cell[F]) *Tape[F] {
	for i, cell := range cells {
		tape.cellManager.SetCell(index+CellIndex(i), cell)
	}
	if index < tape.cellMin {
		tape.cellMin = index
	}
	indexEnd := index + CellIndex(len(cells)) - 1
	if indexEnd > tape.cellMax {
		tape.cellMax = indexEnd
	}
	return tape
}

// Return the index of the "leftmost" non-empty cell on the tape
// If all cells (or all but one cell) are empty, then this function returns
// the same value as Max()
func (tape *Tape[F]) Min() CellIndex {
	return tape.cellMin
}

// Return the index of the "rightmost" non-empty cell on the tape
// If all cells (or all but one cell) are empty, then this function returns
// the same value as Min()
func (tape *Tape[F]) Max() CellIndex {
	return tape.cellMax
}

// Return the index of the cell that the tape is currently positioned at.
func (tape *Tape[F]) Head() CellIndex {
	return tape.head
}

// Reduce tape storage space by removing empty entries.
func (tape *Tape[F]) Prune() {
	tape.cellManager.Prune()
}

// Return a string representation of the tape
func (tape *Tape[F]) String() string {
	s := fmt.Sprintf("[0x%X] ", tape.cellMin)
	for index := tape.cellMin; index <= tape.cellMax; index++ {
		s += tape.cellManager.GetCell(index).String()
		if index == tape.head {
			s += " (" + SYM_TAPE_HEAD + ")"
		}
		if index != tape.cellMax {
			s += ", "
		}
	}
	s += fmt.Sprintf(" [0x%X]", tape.cellMax)
	return s
}
