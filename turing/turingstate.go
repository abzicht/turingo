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

// Add transitions. Doesn't care, if state is terminating and, hence, won't
// utilize the transitions in its ClockCycle
func (t *TuringState[IF, OF, F]) AddTransition(transitions ...*TuringStateTransition[IF, OF, F]) {
	if t.isTerminatingState {
		// then it doesn't make sense, but that's not our problem
	}
	t.transitions = append(t.transitions, transitions...)
}

// Find an applicable transition and apply it, returning the new state.
// If the current state is terminating, then terminated is true.
// If the current state is not terminating and no applicable transition was
// found, then illegalState is true.
func (t *TuringState[IF, OF, F]) ClockCycle(input *Tape[IF], working []*Tape[F], output *Tape[OF]) (state *TuringState[IF, OF, F], terminated bool, illegalState bool) {
	if t.isTerminatingState {
		return t, true, false
	}
	for _, transition := range t.transitions {
		if transition.Matches(input, working) {
			return transition.Apply(input, working, output), false, false
		}
	}
	// Found no transition. Program should abort
	return t, false, true
}
