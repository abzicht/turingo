package turing

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func testBand(t *testing.T, band *Band[FieldValueInt32]) {
	// --.-- < head
	// ----- < values
	{
		_, init := band.Read()
		assert.False(t, init)
	}
	// --.--
	// --5--
	band.Write(5)
	{
		val, init := band.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(5), val)
	}
	// -.---
	// --5--
	band.Move(Left)
	{
		_, init := band.Read()
		assert.False(t, init)
	}
	// -.---
	// -05--
	band.Write(0)
	{
		val, init := band.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(0), val)
	}
	// --.--
	// -05--
	band.Move(Right)
	{
		val, init := band.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(5), val)
	}
	// ---.-
	// -05--
	band.Move(Right)
	{
		_, init := band.Read()
		assert.False(t, init)
	}
	// --.--
	// -05--
	band.Move(Left)
	{
		val, init := band.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(5), val)
	}
	// --.--
	// -01--
	band.Write(1)
	{
		val, init := band.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(1), val)
	}
	// ---.-
	// -01--
	band.Move(Right)
	{
		_, init := band.Read()
		assert.False(t, init)
	}
	// ---.-
	// -012-
	band.Write(2)
	{
		val, init := band.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(2), val)
	}
	// ----.
	// -012-
	band.Move(Right)
	// ----.
	// -0123
	band.Write(3)
	{
		val, init := band.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(3), val)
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
