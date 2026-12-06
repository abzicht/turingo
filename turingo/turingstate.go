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

import "strings"

type TuringStateID string

func (t TuringStateID) Equals(t2 TuringStateID) bool {
	return strings.EqualFold(string(t), string(t2))
}

type TuringStateI[F CellValue] interface {
	ID() TuringStateID
	ClockCycle(tm TapeManager[F]) (state *TuringState[F], terminated bool, illegalState bool)
	IsTerminating() bool
}

// TuringState is a single state in the StateMachine
type TuringState[F CellValue] struct {
	id                 TuringStateID
	transitions        []*TuringStateTransition[F] // Next state to be entered
	isTerminatingState bool                        // If true, then reaching this state ends the program
}

// Create a new state with transitions
func NewTuringState[F CellValue](id TuringStateID, transitions ...*TuringStateTransition[F]) *TuringState[F] {
	t := new(TuringState[F])
	t.transitions = transitions
	t.id = id
	t.isTerminatingState = false
	return t
}

// Create a new state that terminates the program
func NewTuringTerminatingState[F CellValue](id TuringStateID) *TuringState[F] {
	t := new(TuringState[F])
	t.id = id
	t.isTerminatingState = true
	return t
}

func (t *TuringState[F]) ID() TuringStateID {
	return t.id
}

func (t *TuringState[F]) IsTerminating() bool {
	return t.isTerminatingState
}

// GetTransitions returns all transitions originating at this state.
func (t *TuringState[F]) GetTransitions() []*TuringStateTransition[F] {
	return append([]*TuringStateTransition[F](nil), t.transitions...)
}

// Add transitions. Doesn't care, if state is terminating and, hence, won't
// utilize the transitions in its ClockCycle
func (t *TuringState[F]) AddTransition(transitions ...*TuringStateTransition[F]) {
	if t.isTerminatingState {
		// then it doesn't make sense, but that's not our problem
	}
	t.transitions = append(t.transitions, transitions...)
}

// Return a transition that best matches the given input on all tapes
// If the current state is terminating, then terminated is true and no
// transition is returned.
// If the current state is not terminating and no applicable transition was
// found, then illegalState is true.
func (t *TuringState[F]) MatchTransition(tm TapeManager[F]) (transition *TuringStateTransition[F], terminated bool, illegalState bool) {
	if t.isTerminatingState {
		return nil, true, false
	}
	transitionMatchMax := NewTransitionMismatch()
	for _, transitionCandidate := range t.transitions {
		transitionMatch := transitionCandidate.Match(tm)
		if !transitionMatch.Matches {
			continue
		}
		if transitionMatch.BetterThan(transitionMatchMax) {
			transitionMatchMax = transitionMatch
			transition = transitionCandidate
		}
	}
	// illegalState <-> found no matching transition (!transitionMatchMax.Matches)
	return transition, false, !transitionMatchMax.Matches
}
