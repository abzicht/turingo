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

import "strings"

type TuringStateID string

func (t TuringStateID) Equals(t2 TuringStateID) bool {
	return strings.EqualFold(string(t), string(t2))
}

type TuringStateI[IF, OF, F CellValue] interface {
	ID() TuringStateID
	ClockCycle(input *Tape[IF], working []*Tape[F], output *Tape[OF]) (state *TuringState[IF, OF, F], terminated bool, illegalState bool)
	IsTerminating() bool
}

// TuringState is a single state in the StateMachine
type TuringState[IF, OF, F CellValue] struct {
	id                 TuringStateID
	transitions        []*TuringStateTransition[IF, OF, F] // Next state to be entered
	isTerminatingState bool                                // If true, then reaching this state ends the program
}

// Create a new state with transitions
func NewTuringState[IF, OF, F CellValue](id TuringStateID, transitions ...*TuringStateTransition[IF, OF, F]) *TuringState[IF, OF, F] {
	t := new(TuringState[IF, OF, F])
	t.transitions = transitions
	t.id = id
	t.isTerminatingState = false
	return t
}

// Create a new state that terminates the program
func NewTuringTerminatingState[IF, OF, F CellValue](id TuringStateID) *TuringState[IF, OF, F] {
	t := new(TuringState[IF, OF, F])
	t.id = id
	t.isTerminatingState = true
	return t
}

func (t *TuringState[IF, OF, F]) ID() TuringStateID {
	return t.id
}

func (t *TuringState[IF, OF, F]) IsTerminating() bool {
	return t.isTerminatingState
}

// Add transitions. Doesn't care, if state is terminating and, hence, won't
// utilize the transitions in its ClockCycle
func (t *TuringState[IF, OF, F]) AddTransition(transitions ...*TuringStateTransition[IF, OF, F]) {
	if t.isTerminatingState {
		// then it doesn't make sense, but that's not our problem
	}
	t.transitions = append(t.transitions, transitions...)
}

// Return a transition that matches the given input on all tapes
// If the current state is terminating, then terminated is true and no
// transition is returned.
// If the current state is not terminating and no applicable transition was
// found, then illegalState is true.
func (t *TuringState[IF, OF, F]) MatchTransition(input *Tape[IF], working []*Tape[F]) (transition *TuringStateTransition[IF, OF, F], terminated bool, illegalState bool) {
	if t.isTerminatingState {
		return nil, true, false
	}
	for _, transition = range t.transitions {
		if transition.Matches(input, working) {
			return transition, false, false
		}
	}
	// Found no transition. Program should abort
	return nil, false, true
}
