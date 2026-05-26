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
