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

import "maps"

const (
	SYM_TRANSITION string = "->"
)

// TuringStateTransition defines precondition and result of a transition from
// one state to another.
type TuringStateTransition[F CellValue] struct {
	precondition *TuringTransitionPrecondition[F] // Precondition for this transition
	result       *TuringTransitionResult[F]       // Next state to be entered
}

// TuringTransitionPrecondition holds all preconditions of a state transition.
type TuringTransitionPrecondition[F CellValue] struct {
	tapeValues map[TapeID]*CellTransition[F]
}

// TuringTransitionResult holds all tape operations and a subsequent state.
type TuringTransitionResult[F CellValue] struct {
	tapeValues     map[TapeID]*CellTransition[F]
	tapeDirections map[TapeID]TapeDirection // tapeDirections must hold the directions for both all working tapes and the input tape! len(tapeDirections) = 1 +len(working)
	state          *TuringState[F]
}

func NewTuringStateTransition[F CellValue](precondition *TuringTransitionPrecondition[F], result *TuringTransitionResult[F]) *TuringStateTransition[F] {
	t := new(TuringStateTransition[F])
	t.precondition = precondition
	t.result = result
	return t
}

func NewTuringTransitionPrecondition[F CellValue](tapeValues map[TapeID]*CellTransition[F]) *TuringTransitionPrecondition[F] {
	t := new(TuringTransitionPrecondition[F])
	t.tapeValues = tapeValues
	return t
}

func NewTuringTransitionResult[F CellValue](tapeValues map[TapeID]*CellTransition[F], tapeDirections map[TapeID]TapeDirection, state *TuringState[F]) *TuringTransitionResult[F] {
	t := new(TuringTransitionResult[F])
	t.tapeValues = tapeValues
	t.tapeDirections = tapeDirections
	t.state = state
	return t
}

func (t *TuringTransitionPrecondition[F]) Matches(tm TapeManager[F]) bool {
	for tapeID := range maps.Keys(t.tapeValues) {
		tapeValue := t.tapeValues[tapeID]
		if !tapeValue.IsIgnored() {
			if !tm.GetTape(tapeID).Read().Equals(tapeValue.Cell()) {
				return false
			}
		}
	}
	return true
}

func (t *TuringTransitionPrecondition[F]) String() string {
	str := ""
	for tapeID := range maps.Keys(t.tapeValues) {
		str += string(tapeID) + ":" + t.tapeValues[tapeID].String() + " "
	}
	return str
}

func (t *TuringTransitionResult[F]) Apply(tm TapeManager[F]) (state *TuringState[F]) {
	// Write/Clear tapes
	for tapeID := range maps.Keys(t.tapeValues) {
		tapeValue := t.tapeValues[tapeID]
		if !tapeValue.IsIgnored() {
			if SYM_INPUT_TAPE == tapeID {
				panic("illegal attempt to write to input tape")
			}
			tm.GetTape(tapeID).Write(tapeValue.Cell())
		}
	}
	// Move tapes
	for tapeID := range maps.Keys(t.tapeDirections) {
		tapeDirection := t.tapeDirections[tapeID]
		if SYM_OUTPUT_TAPE == tapeID {
			panic("illegal attempt to move head of output tape")
		}
		// Move tape
		tm.GetTape(tapeID).Move(tapeDirection)
	}
	// Move output tape
	if tapeValue, ok := t.tapeValues[SYM_OUTPUT_TAPE]; ok {
		if !tapeValue.IsIgnored() {
			tm.GetOutputTape().Move(TapeMoveRight)
		}
	}
	// Report the resulting state.
	state = t.state
	return
}

func (t *TuringTransitionResult[F]) String() string {
	str := string(t.state.ID())
	for tapeID := range maps.Keys(t.tapeValues) {
		str += " " + string(tapeID) + ":" + t.tapeValues[tapeID].String()
	}
	str += ","
	for tapeID := range maps.Keys(t.tapeDirections) {
		str += " " + string(tapeID) + ":" + t.tapeDirections[tapeID].String()
	}
	return str
}

func (t *TuringStateTransition[F]) Matches(tm TapeManager[F]) bool {
	return t.precondition.Matches(tm)
}

func (t *TuringStateTransition[F]) Apply(tm TapeManager[F]) (state *TuringState[F]) {
	return t.result.Apply(tm)
}

func (t *TuringStateTransition[F]) String() string {
	return t.precondition.String() + " " + SYM_TRANSITION + " " + t.result.String()
}
