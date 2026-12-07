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
	"maps"

	"github.com/abzicht/gogenericfunc/fun"
	"github.com/abzicht/llog"
)

type TapeManager[F CellValue] interface {
	GetInputTape() *Tape[F]
	GetOutputTape() *Tape[F]
	GetTape(id TapeID) *Tape[F]
	GetTapes() map[TapeID]*Tape[F]
	PruneTapes()
}

type TuringMachine[F CellValue] struct {
	/* Implements TapeManager */
	tapes        map[TapeID]*Tape[F]
	initialState *TuringState[F] // State at program start
	currentState *TuringState[F] // Current state
	stateLogger  fun.Option[StateLogger[F]]
	StepCounter  uint64
}

// Create a new Turing Machine that uses a linked-list cell manager.
// Make sure that a state is set (SetState) before starting the clock
// F: CellValue of tapes
func NewTuringMachineLList[F CellValue]() *TuringMachine[F] {
	m := new(TuringMachine[F])
	m.tapes = make(map[TapeID]*Tape[F])
	m.stateLogger = fun.NewNone[StateLogger[F]]()
	m.StepCounter = 0
	return m
}

/*
 * // Create a new k-tape Turing Machine that uses a map-based cell manager.
 * // Make sure that a state is set (SetState) before starting the clock
 * // F: CellValue of tapes
 * func NewTuringMachineMap[F CellValue]() *TuringMachine[F] {
 * 	m := new(TuringMachine[F])
 * 	m.tapes = make(map[TapeID]*Tape[F], k)
 * 	m.stateLogger = fun.NewNone[StateLogger[F]]()
 * 	return m
 * }
 */

func (m *TuringMachine[F]) GetInputTape() *Tape[F] {
	return m.GetTape(SYM_INPUT_TAPE)
}

func (m *TuringMachine[F]) GetOutputTape() *Tape[F] {
	return m.GetTape(SYM_OUTPUT_TAPE)
}

func (m *TuringMachine[F]) GetTapes() map[TapeID]*Tape[F] {
	return m.tapes
}
func (m *TuringMachine[F]) GetTape(id TapeID) *Tape[F] {
	tape, ok := m.tapes[id]
	if !ok {
		tape = NewTape[F](0, NewFMllist[F]())
		m.tapes[id] = tape
	}
	return tape
}

// Reduce tape storage space by removing empty entries.
func (m *TuringMachine[F]) PruneTapes() {
	for tape := range maps.Values(m.tapes) {
		tape.Prune()
	}
}

// Set the current (and initial) state. Must be called at least once before
// starting the machine
func (m *TuringMachine[F]) SetState(state *TuringState[F]) *TuringMachine[F] {
	if nil == state {
		llog.Panic("Provided state is nil")
	}
	if nil == m.initialState {
		m.initialState = state
	}
	m.currentState = state
	return m
}

func (m *TuringMachine[F]) GetState() (state *TuringState[F]) {
	if nil == m.currentState {
		llog.Panic("Turing machine state is nil")
	}
	return m.currentState
}

// Add a logger for state transitions
func (m *TuringMachine[F]) WithStateLogger(stateLogger StateLogger[F]) *TuringMachine[F] {
	m.stateLogger = fun.NewSome[StateLogger[F]](stateLogger)
	return m
}

// Write a value to the end of the input tape
func (m *TuringMachine[F]) WriteInput(val F) *TuringMachine[F] {
	tape := m.GetInputTape()
	index := tape.Max()
	cell := tape.ReadAt(index)
	if !cell.IsEmpty() {
		// Max cell is not empty. We need to step one cell further right
		index++
	}
	tape = tape.WriteTo(index, NewCell[F]().WithValue(val))
	return m
}

func (m *TuringMachine[F]) LoadProgram(tProg *TuringProgram[F]) *TuringMachine[F] {
	initialState, ok := tProg.GetInitialState()
	if ok {
		m.initialState = initialState
		m.currentState = initialState
	}
	tProg.GetTapeInit().Apply(m)
	return m
}

// Perform one clock cycle of the Turing machine
func (m *TuringMachine[F]) ClockCycle() (state *TuringState[F], terminated, illegalState bool) {
	if nil == m.currentState {
		llog.Panic("Cannot perform clock cycle. Turing machine state is nil. Set a state via SetState.")
	}
	var transition *TuringStateTransition[F]
	transition, terminated, illegalState = m.currentState.MatchTransition(m)
	if terminated || illegalState {
		return
	}
	switch m.stateLogger.(type) {
	case fun.Some[StateLogger[F]]:
		m.stateLogger.GetValue().LogStateChange(m.currentState, transition)
	case fun.None[StateLogger[F]]:
		// Nothing to log
	default:
		llog.Panic("Unknown type of state logger")
	}
	state = transition.Apply(m)
	m.currentState = state
	terminated = state.IsTerminating()
	m.StepCounter++
	if m.StepCounter%1e6 == 0 {
		m.PruneTapes()
	}
	return
}

func (m *TuringMachine[F]) Run() (state *TuringState[F], terminated, illegalState bool) {
	for !terminated && !illegalState {
		state, terminated, illegalState = m.ClockCycle()
	}
	return
}
