package turing

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func testTape(t *testing.T, tape *Tape[CellValueInt32]) {
	// --.-- < head
	// ----- < values
	{
		_, init := tape.ReadValue()
		assert.False(t, init)
	}
	// --.--
	// --5--
	tape.WriteValue(5)
	{
		val, init := tape.ReadValue()
		assert.True(t, init)
		assert.Equal(t, CellValueInt32(5), val)
	}
	// -.---
	// --5--
	tape.Move(TapeMoveLeft)
	{
		_, init := tape.ReadValue()
		assert.False(t, init)
	}
	// -.---
	// -05--
	tape.WriteValue(0)
	{
		val, init := tape.ReadValue()
		assert.True(t, init)
		assert.Equal(t, CellValueInt32(0), val)
	}
	// --.--
	// -05--
	tape.Move(TapeMoveRight)
	{
		val, init := tape.ReadValue()
		assert.True(t, init)
		assert.Equal(t, CellValueInt32(5), val)
	}
	// ---.-
	// -05--
	tape.Move(TapeMoveRight)
	{
		_, init := tape.ReadValue()
		assert.False(t, init)
	}
	// --.--
	// -05--
	tape.Move(TapeMoveLeft)
	{
		val, init := tape.ReadValue()
		assert.True(t, init)
		assert.Equal(t, CellValueInt32(5), val)
	}
	// --.--
	// -01--
	tape.WriteValue(1)
	{
		val, init := tape.ReadValue()
		assert.True(t, init)
		assert.Equal(t, CellValueInt32(1), val)
	}
	// ---.-
	// -01--
	tape.Move(TapeMoveRight)
	{
		_, init := tape.ReadValue()
		assert.False(t, init)
	}
	// ---.-
	// -012-
	tape.WriteValue(2)
	{
		val, init := tape.ReadValue()
		assert.True(t, init)
		assert.Equal(t, CellValueInt32(2), val)
	}
	// ----.
	// -012-
	tape.Move(TapeMoveRight)
	// ----.
	// -0123
	tape.WriteValue(3)
	{
		val, init := tape.ReadValue()
		assert.True(t, init)
		assert.Equal(t, CellValueInt32(3), val)
	}
}

func TestTape(t *testing.T) {
	{
		fmLlist := NewFMllist[CellValueInt32]()
		tape1 := NewTape[CellValueInt32](0, fmLlist)
		testTape(t, tape1)
	}

	{
		fmMap := NewFMmap[CellValueInt32]()
		tape2 := NewTape[CellValueInt32](0, fmMap)
		testTape(t, tape2)
	}
}
