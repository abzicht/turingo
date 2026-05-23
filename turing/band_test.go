package turing

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func testBand(t *testing.T, band *Band[FieldValueInt32]) {
	{
		_, init := band.Read()
		assert.False(t, init)
	}
	band.Write(1)
	{
		val, init := band.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(1), val)
	}
	band.Move(Left)
	{
		_, init := band.Read()
		assert.False(t, init)
	}
	band.Write(2)
	{
		val, init := band.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(2), val)
	}
	band.Move(Right)
	{
		val, init := band.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(1), val)
	}
	band.Move(Right)
	{
		_, init := band.Read()
		assert.False(t, init)
	}
	band.Move(Left)
	{
		val, init := band.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(1), val)
	}
}

func TestBand(t *testing.T) {
	{
		fmLlist := NewFMllist[FieldValueInt32]()
		band1 := NewBand[FieldValueInt32](0, fmLlist)
		testBand(t, band1)
	}

	{
		fmMap := NewFMmap[FieldValueInt32]()
		band2 := NewBand[FieldValueInt32](0, fmMap)
		testBand(t, band2)
	}
}
