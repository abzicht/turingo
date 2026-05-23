// Author: Abzicht (https://github.com/abzicht)

package turing

import "github.com/abzicht/gogenericfunc/fun"

type BandDirection int

const (
	Left  BandDirection = -1
	None  BandDirection = 0
	Right BandDirection = 1
)

// The input/output/working band of a Turing Machine. Holds a manager of the
// band's fields and the current band head.
type Band[F FieldValue] struct {
	head         FieldIndex
	fieldManager FieldManager[F]
	logger       fun.Option[BandLogger[F]]
}

// NewBand: Create a new band with a given head position. Assigns a field
// manager to the band
func NewBand[F FieldValue](head FieldIndex, fieldManager FieldManager[F]) *Band[F] {
	band := new(Band[F])
	band.head = head
	band.fieldManager = fieldManager
	band.logger = fun.NewNone[BandLogger[F]]()
	return band
}

// Move the head on the band
func (band *Band[F]) Move(move BandDirection) *Band[F] {
	band.logger.FlatMap(func(logger BandLogger[F]) fun.Option[BandLogger[F]] {
		logger.LogMove(band, band.head, move)
		return band.logger
	})
	switch move {
	case Left:
		band.head -= 1
	case Right:
		band.head += 1
	}
	return band
}

// Read the value of the field that the head is currently located at
func (band *Band[F]) Read() (val F, isInitialized bool) {
	field := band.fieldManager.GetField(band.head)
	band.logger.FlatMap(func(logger BandLogger[F]) fun.Option[BandLogger[F]] {
		logger.LogRead(band, band.head, field)
		return band.logger
	})
	return field.GetValue()
}

// Write a value to the field that the head is currently located at
func (band *Band[F]) Write(val F) *Band[F] {
	field := band.fieldManager.GetField(band.head)
	band.logger.FlatMap(func(logger BandLogger[F]) fun.Option[BandLogger[F]] {
		logger.LogWrite(band, band.head, field, val)
		return band.logger
	})
	band.fieldManager.SetField(band.head, field.WithValue(val))
	return band
}

// Extend the band with a logger that logs read/write/move events
func (band *Band[F]) WithLogger(bandLogger BandLogger[F]) *Band[F] {
	band.logger = fun.NewSome[BandLogger[F]](bandLogger)
	return band
}
