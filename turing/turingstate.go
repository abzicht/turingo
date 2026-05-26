package turing

// TuringState is a single state in the StateMachine
type TuringState[IF, OF, F CellValue] struct {
	transitions        []*TuringStateTransition[IF, OF, F] // Next state to be entered
	isTerminatingState bool                                // If true, then reaching this state ends the program
}

// Create a new state with transitions
func NewTuringState[IF, OF, F CellValue](transitions []*TuringStateTransition[IF, OF, F]) *TuringState[IF, OF, F] {
	t := new(TuringState[IF, OF, F])
	t.transitions = transitions
	t.isTerminatingState = false
	return t
}

// Create a new state that terminates the program
func NewTuringTerminatingState[IF, OF, F CellValue]() *TuringState[IF, OF, F] {
	t := new(TuringState[IF, OF, F])
	t.isTerminatingState = true
	return t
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
