package turing

/*
* State Machine defines a list of states
* Each state is either program terminating or holds rules for transitioning to
* other states.
* Transitioning states hold a list of transitions. Each transition defines its
* preconditions and its result.
* Transition preconditions are values expected to be found present at the input
* and working tapes.
* Transition results consist of new values in the working and output tapes, of
* move commands for the working tapes, and of the next state to be entered.
 */

// StateMachine encodes the program of a Turing Machine
type StateMachine[IF, OF, F CellValue] struct {
	initialState *TuringState[IF, OF, F] // State at program start
	currentState *TuringState[IF, OF, F] // Current state
	//states       []*TuringState[IF, OF, F] // All states of the machine
}

func NewStateMachine[IF, OF, F CellValue](initialState *TuringState[IF, OF, F]) *StateMachine[IF, OF, F] {
	// states []*TuringState[IF, OF, F]
	s := new(StateMachine[IF, OF, F])
	s.initialState = initialState
	//s.states = states
	return s
}
