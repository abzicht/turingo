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
