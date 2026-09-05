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
package turing

import (
	"github.com/abzicht/gogenericfunc/fun"
)

type TuringMachine[IF, OF, F CellValue] struct {
	Input        *Tape[IF]
	Working      []*Tape[F]
	Output       *Tape[OF]
	initialState *TuringState[IF, OF, F] // State at program start
	currentState *TuringState[IF, OF, F] // Current state
	stateLogger  fun.Option[StateLogger[IF, OF, F]]
}

// Create a new k-tape Turing Machine that uses a linked-list cell manager.
// Make sure that a state is set (SetState) before starting the clock
// IF: CellValue of     input tape
// OF: CellValue of    output tape
// F: CellValue of k working tapes
func NewTuringMachineLList[IF, OF, F CellValue](k uint) *TuringMachine[IF, OF, F] {
	m := new(TuringMachine[IF, OF, F])
	m.Input = NewTape[IF](0, NewFMllist[IF]())
	m.Output = NewTape[OF](0, NewFMllist[OF]())
	m.Working = make([]*Tape[F], k)
	for i, _ := range m.Working {
		m.Working[i] = NewTape[F](0, NewFMllist[F]())
	}
	m.stateLogger = fun.NewNone[StateLogger[IF, OF, F]]()
	return m
}

// Create a new k-tape Turing Machine that uses a map-based cell manager.
// Make sure that a state is set (SetState) before starting the clock
// IF: CellValue of     input tape
// OF: CellValue of    output tape
// F: CellValue of k working tapes
func NewTuringMachineMap[IF, OF, F CellValue](k uint) *TuringMachine[IF, OF, F] {
	m := new(TuringMachine[IF, OF, F])
	m.Input = NewTape[IF](0, NewFMmap[IF]())
	m.Output = NewTape[OF](0, NewFMmap[OF]())
	m.Working = make([]*Tape[F], k)
	for i, _ := range m.Working {
		m.Working[i] = NewTape[F](0, NewFMmap[F]())
	}
	m.stateLogger = fun.NewNone[StateLogger[IF, OF, F]]()
	return m
}

// Set the current (and initial) state. Must be called at least once before
// starting the machine
func (m *TuringMachine[IF, OF, F]) SetState(state *TuringState[IF, OF, F]) *TuringMachine[IF, OF, F] {
	if nil == state {
		panic("Provided state is nil")
	}
	if nil == m.initialState {
		m.initialState = state
	}
	m.currentState = state
	return m
}

func (m *TuringMachine[IF, OF, F]) GetState() (state *TuringState[IF, OF, F]) {
	if nil == m.currentState {
		panic("Turing machine state is nil")
	}
	return m.currentState
}

// Add a logger for state transitions
func (m *TuringMachine[IF, OF, F]) WithStateLogger(stateLogger StateLogger[IF, OF, F]) *TuringMachine[IF, OF, F] {
	m.stateLogger = fun.NewSome[StateLogger[IF, OF, F]](stateLogger)
	return m
}

// Write a value to the end of the input tape
func (m *TuringMachine[IF, OF, F]) WriteInput(val IF) *TuringMachine[IF, OF, F] {
	index := m.Input.Max()
	cell := m.Input.ReadAt(index)
	if !cell.IsEmpty() {
		// Max cell is not empty. We need to step one cell further right
		index++
	}
	m.Input = m.Input.WriteTo(index, NewCell[IF]().WithValue(val))
	return m
}

// Perform one clock cycle of the Turing machine
func (m *TuringMachine[IF, OF, F]) ClockCycle() (state *TuringState[IF, OF, F], terminated, illegalState bool) {
	if nil == m.currentState {
		panic("Cannot perform clock cycle. Turing machine state is nil. Set a state via SetState.")
	}
	var transition *TuringStateTransition[IF, OF, F]
	transition, terminated, illegalState = m.currentState.MatchTransition(m.Input, m.Working)
	if terminated || illegalState {
		return
	}
	switch m.stateLogger.(type) {
	case fun.Some[StateLogger[IF, OF, F]]:
		m.stateLogger.GetValue().LogStateChange(m.currentState, transition)
	case fun.None[StateLogger[IF, OF, F]]:
		// Nothing to log
	default:
		panic("Unknown type of state logger")
	}
	state = transition.Apply(m.Input, m.Working, m.Output)
	m.currentState = state
	return
}

func (m *TuringMachine[IF, OF, F]) Run() (state *TuringState[IF, OF, F], terminated, illegalState bool) {
	for !terminated && !illegalState {
		state, terminated, illegalState = m.ClockCycle()
	}
	return
}
