// Author: Abzicht (https://github.com/abzicht)

package turing

import "github.com/abzicht/gogenericfunc/fun"

type TapeDirection int

const (
	Left  TapeDirection = -1
	None  TapeDirection = 0
	Right TapeDirection = 1
)

// The input/output/working tape of a Turing Machine. Holds a manager of the
// tape's fields and the current tape head.
type Tape[F FieldValue] struct {
	head         FieldIndex
	fieldManager FieldManager[F]
	logger       fun.Option[TapeLogger[F]]
}

// NewTape: Create a new tape with a given head position. Assigns a field
// manager to the tape
func NewTape[F FieldValue](head FieldIndex, fieldManager FieldManager[F]) *Tape[F] {
	tape := new(Tape[F])
	tape.head = head
	tape.fieldManager = fieldManager
	tape.logger = fun.NewNone[TapeLogger[F]]()
	return tape
}

// Move the head on the tape
func (tape *Tape[F]) Move(move TapeDirection) *Tape[F] {
	tape.logger.FlatMap(func(logger TapeLogger[F]) fun.Option[TapeLogger[F]] {
		logger.LogMove(tape, tape.head, move)
		return tape.logger
	})
	switch move {
	case Left:
		tape.head -= 1
	case Right:
		tape.head += 1
	}
	return tape
}

// Read the value of the field that the head is currently located at
func (tape *Tape[F]) Read() (val F, isInitialized bool) {
	field := tape.fieldManager.GetField(tape.head)
	tape.logger.FlatMap(func(logger TapeLogger[F]) fun.Option[TapeLogger[F]] {
		logger.LogRead(tape, tape.head, field)
		return tape.logger
	})
	return field.GetValue()
}

// Write a value to the field that the head is currently located at
func (tape *Tape[F]) Write(val F) *Tape[F] {
	field := tape.fieldManager.GetField(tape.head)
	tape.logger.FlatMap(func(logger TapeLogger[F]) fun.Option[TapeLogger[F]] {
		logger.LogWrite(tape, tape.head, field, val)
		return tape.logger
	})
	tape.fieldManager.SetField(tape.head, field.WithValue(val))
	return tape
}

// Extend the tape with a logger that logs read/write/move events
func (tape *Tape[F]) WithLogger(tapeLogger TapeLogger[F]) *Tape[F] {
	tape.logger = fun.NewSome[TapeLogger[F]](tapeLogger)
	return tape
}
