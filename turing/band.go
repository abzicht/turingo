// Author: Abzicht (https://github.com/abzicht)

package turing

import "github.com/abzicht/gogenericfunc/fun"

type BandDirection int

const (
	Left  BandDirection = -1
	None  BandDirection = 0
	Right BandDirection = 1
)

// The input/output/working band of a turing machine. Holds a manager of the
// band's fields and the current band head.
type Band[F FieldValue] struct {
	head         FieldIndex
	fieldManager FieldManager[F]
	logger       fun.Option[BandLogger]
}

func NewBand[F FieldValue](head FieldIndex, fieldManager FieldManager[F]) *Band[F] {
	band := new(Band[F])
	band.head = head
	band.fieldManager = fieldManager
	band.logger = fun.NewNone[BandLogger]()
	return band
}

func (band *Band[F]) Move(move BandDirection) *Band[F] {
	switch move {
	case Left:
		band.head -= 1
	case Right:
		band.head += 1
	}
	return band
}

func (band *Band[F]) Read() (val F, isInitialized bool) {
	return band.fieldManager.GetField(band.head).GetValue()
}

func (band *Band[F]) Write(val F) *Band[F] {
	band.fieldManager.SetField(band.head, NewField[F]().WithValue(val))
	return band
}

func (band *Band[F]) WithLogger(bandLogger BandLogger) *Band[F] {
	band.logger = fun.NewSome[BandLogger](bandLogger)
	return band
}
