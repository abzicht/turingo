package turing

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func testTape(t *testing.T, tape *Tape[FieldValueInt32]) {
	// --.-- < head
	// ----- < values
	{
		_, init := tape.Read()
		assert.False(t, init)
	}
	// --.--
	// --5--
	tape.Write(5)
	{
		val, init := tape.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(5), val)
	}
	// -.---
	// --5--
	tape.Move(Left)
	{
		_, init := tape.Read()
		assert.False(t, init)
	}
	// -.---
	// -05--
	tape.Write(0)
	{
		val, init := tape.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(0), val)
	}
	// --.--
	// -05--
	tape.Move(Right)
	{
		val, init := tape.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(5), val)
	}
	// ---.-
	// -05--
	tape.Move(Right)
	{
		_, init := tape.Read()
		assert.False(t, init)
	}
	// --.--
	// -05--
	tape.Move(Left)
	{
		val, init := tape.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(5), val)
	}
	// --.--
	// -01--
	tape.Write(1)
	{
		val, init := tape.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(1), val)
	}
	// ---.-
	// -01--
	tape.Move(Right)
	{
		_, init := tape.Read()
		assert.False(t, init)
	}
	// ---.-
	// -012-
	tape.Write(2)
	{
		val, init := tape.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(2), val)
	}
	// ----.
	// -012-
	tape.Move(Right)
	// ----.
	// -0123
	tape.Write(3)
	{
		val, init := tape.Read()
		assert.True(t, init)
		assert.Equal(t, FieldValueInt32(3), val)
	}
}

func TestTape(t *testing.T) {
	{
		fmLlist := NewFMllist[FieldValueInt32]()
		tape1 := NewTape[FieldValueInt32](0, fmLlist)
		testTape(t, tape1)
	}

	{
		fmMap := NewFMmap[FieldValueInt32]()
		tape2 := NewTape[FieldValueInt32](0, fmMap)
		testTape(t, tape2)
	}
}
