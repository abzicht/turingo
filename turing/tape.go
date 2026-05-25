// Author: Abzicht (https://github.com/abzicht)

package turing

import (
	"fmt"

	"github.com/abzicht/gogenericfunc/fun"
)

type TapeDirection int

const (
	TapeMoveLeft  TapeDirection = -1
	TapeMoveNone  TapeDirection = 0
	TapeMoveRight TapeDirection = 1
)

// The input/output/working tape of a Turing Machine. Holds a manager of the
// tape's fields and the current tape head.
type Tape[F FieldValue] struct {
	head         FieldIndex                // The head location of the tape writer
	fieldManager FieldManager[F]           // The "medium" that holds the tape's fields
	logger       fun.Option[TapeLogger[F]] // A logger for recording operations
	fieldMin     FieldIndex                // The non-empty field on the tape with the minimum index
	fieldMax     FieldIndex                // The non-empty field on the tape with the highest index
}

// NewTape: Create a new tape with a given head position. Assigns a field
// manager to the tape
func NewTape[F FieldValue](head FieldIndex, fieldManager FieldManager[F]) *Tape[F] {
	tape := new(Tape[F])
	tape.head = head
	tape.fieldMin = head
	tape.fieldMax = head
	tape.fieldManager = fieldManager
	tape.logger = fun.NewNone[TapeLogger[F]]()
	return tape
}

// Extend the tape with a logger that logs read/write/move events
func (tape *Tape[F]) WithLogger(tapeLogger TapeLogger[F]) *Tape[F] {
	tape.logger = fun.NewSome[TapeLogger[F]](tapeLogger)
	return tape
}

// Internal. Move the head to the given index
func (tape *Tape[F]) MoveTo(index FieldIndex) *Tape[F] {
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
		panic(fmt.Sprintf("Unknown move direction: %v", move))
	}
	return tape.MoveTo(index)
}

// Internal. Read the field at the given index
func (tape *Tape[F]) ReadAt(index FieldIndex) *Field[F] {
	field := tape.fieldManager.GetField(index)
	tape.logger.FlatMap(func(logger TapeLogger[F]) fun.Option[TapeLogger[F]] {
		logger.LogRead(tape, index, field)
		return tape.logger
	})
	return field
}

// Read the field that the head is currently located at
func (tape *Tape[F]) Read() *Field[F] {
	return tape.ReadAt(tape.head)
}

// Read the value of the field that the head is currently located at
func (tape *Tape[F]) ReadValue() (val F, isInitialized bool) {
	return tape.Read().GetValue()
}

// Internal. Write a field at the given index.
func (tape *Tape[F]) WriteTo(index FieldIndex, field *Field[F]) *Tape[F] {
	fieldPrev := tape.fieldManager.GetField(index)
	tape.logger.FlatMap(func(logger TapeLogger[F]) fun.Option[TapeLogger[F]] {
		logger.LogWrite(tape, index, fieldPrev, field)
		return tape.logger
	})
	tape.fieldManager.SetField(index, field)
	tape.updateMinMax()
	return tape
}

// Write the field that the head is currently located at
func (tape *Tape[F]) Write(field *Field[F]) *Tape[F] {
	return tape.WriteTo(tape.head, field)
}

// Write a value to the field that the head is currently located at
func (tape *Tape[F]) WriteValue(val F) *Tape[F] {
	return tape.Write(NewField[F]().WithValue(val))
}

// Clear the field that the head is currently located at
func (tape *Tape[F]) Clear() *Tape[F] {
	return tape.WriteTo(tape.head, NewField[F]())
}

// Update min/max values
func (tape *Tape[F]) updateMinMax() *Tape[F] {
	if tape.head > tape.fieldMax {
		tape.fieldMax = tape.head
	} else if tape.head < tape.fieldMin {
		tape.fieldMin = tape.head
	}
	return tape
}

// Write all values in a slice to the tape, starting at the given index.
// Does not log operations
func (tape *Tape[F]) InitializeFields(index FieldIndex, fields []*Field[F]) *Tape[F] {
	for i, field := range fields {
		tape.fieldManager.SetField(index+FieldIndex(i), field)
	}
	if index < tape.fieldMin {
		tape.fieldMin = index
	}
	indexEnd := index + FieldIndex(len(fields)) - 1
	if indexEnd > tape.fieldMax {
		tape.fieldMax = indexEnd
	}
	return tape
}

// Return the index of the "leftmost" non-empty field on the tape
// If all fields (or all but one field) are empty, then this function returns
// the same value as Max()
func (tape *Tape[F]) Min() FieldIndex {
	return tape.fieldMin
}

// Return the index of the "rightmost" non-empty field on the tape
// If all fields (or all but one field) are empty, then this function returns
// the same value as Min()
func (tape *Tape[F]) Max() FieldIndex {
	return tape.fieldMax
}

// Return the index of the field that the tape is currently positioned at.
func (tape *Tape[F]) Head() FieldIndex {
	return tape.head
}
