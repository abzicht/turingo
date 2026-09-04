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

import "fmt"

const (
	SYM_TRANSITION string = "->"
)

// TuringStateTransition defines precondition and result of a transition from
// one state to another.
type TuringStateTransition[IF, OF, F CellValue] struct {
	precondition *TuringTransitionPrecondition[IF, F] // Precondition for this transition
	result       *TuringTransitionResult[IF, OF, F]   // Next state to be entered
}

// TuringTransitionPrecondition holds all preconditions of a state transition.
type TuringTransitionPrecondition[IF, F CellValue] struct {
	input   *CellTransition[IF]
	working []*CellTransition[F]
}

// TuringTransitionResult holds all tape operations and a subsequent state.
type TuringTransitionResult[IF, OF, F CellValue] struct {
	working        []*CellTransition[F]
	tapeDirections []TapeDirection // tapeDirections must hold the directions for both all working tapes and the input tape! len(tapeDirections) = 1 +len(working)
	output         *CellTransition[OF]
	state          *TuringState[IF, OF, F]
}

func NewTuringStateTransition[IF, OF, F CellValue](precondition *TuringTransitionPrecondition[IF, F], result *TuringTransitionResult[IF, OF, F]) *TuringStateTransition[IF, OF, F] {
	t := new(TuringStateTransition[IF, OF, F])
	t.precondition = precondition
	t.result = result
	return t
}

func NewTuringTransitionPrecondition[IF, F CellValue](input *CellTransition[IF], working []*CellTransition[F]) *TuringTransitionPrecondition[IF, F] {
	t := new(TuringTransitionPrecondition[IF, F])
	t.input = input
	t.working = working
	return t
}

func NewTuringTransitionResult[IF, OF, F CellValue](working []*CellTransition[F], tapeDirections []TapeDirection, output *CellTransition[OF], state *TuringState[IF, OF, F]) *TuringTransitionResult[IF, OF, F] {
	t := new(TuringTransitionResult[IF, OF, F])
	t.working = working
	t.tapeDirections = tapeDirections
	t.output = output
	t.state = state
	return t
}

func (t *TuringTransitionPrecondition[IF, F]) Matches(input *Tape[IF], working []*Tape[F]) bool {
	if !t.input.IsIgnored() {
		if !input.Read().Equals(t.input.Cell()) {
			return false
		}
	}
	for i, tape := range working {
		if !t.working[i].IsIgnored() {
			if !tape.Read().Equals(t.working[i].Cell()) {
				return false
			}
		}
	}
	return true
}

func (t *TuringTransitionPrecondition[IF, F]) String() string {
	str := t.input.String()
	for _, w := range t.working {
		str += " " + w.String()
	}
	return str
}

func (t *TuringTransitionResult[IF, OF, F]) Apply(input *Tape[IF], working []*Tape[F], output *Tape[OF]) (state *TuringState[IF, OF, F]) {
	if len(working) != len(t.working) {
		panic(fmt.Sprintf("Mismatch between number of tapes (%d) and number of transition values (%d)", len(working), len(t.working)))
	}
	if len(working) != len(t.tapeDirections)-1 {
		panic(fmt.Sprintf("Mismatch between number of tapes (%d) and number of transition move instructions (%d)", len(working), len(t.tapeDirections)-1))
	}
	// Move input tape (first in tapeDirections slice)
	input.Move(t.tapeDirections[0])
	// Write/Clear and move all working tapes
	for i, tape := range working {
		if !t.working[i].IsIgnored() {
			tape.Write(t.working[i].Cell())
		}
		// Move working tape (+1 for the input tape)
		tape.Move(t.tapeDirections[i+1])
	}
	// Write to output
	if !t.output.IsIgnored() {
		output.Write(t.output.Cell()).Move(TapeMoveRight)
	}
	// Report the resulting state.
	state = t.state
	return
}

func (t *TuringTransitionResult[IF, OF, F]) String() string {
	str := string(t.state.ID()) + " "
	for _, w := range t.working {
		str += w.String() + " "
	}
	for _, d := range t.tapeDirections {
		str += d.String() + " "
	}
	str += t.output.String()
	return str
}

func (t *TuringStateTransition[IF, OF, F]) Matches(input *Tape[IF], working []*Tape[F]) bool {
	return t.precondition.Matches(input, working)
}

func (t *TuringStateTransition[IF, OF, F]) Apply(input *Tape[IF], working []*Tape[F], output *Tape[OF]) (state *TuringState[IF, OF, F]) {
	return t.result.Apply(input, working, output)
}

func (t *TuringStateTransition[IF, OF, F]) String() string {
	return t.precondition.String() + " " + SYM_TRANSITION + " " + t.result.String()
}
