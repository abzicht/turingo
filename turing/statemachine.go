package turing

import "fmt"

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
type StateMachine[IF, OF, F FieldValue] struct {
	initialState *TuringState[IF, OF, F]   // State at program start
	currentState *TuringState[IF, OF, F]   // Current state
	states       []*TuringState[IF, OF, F] // All states of the machine
}

func NewStateMachine[IF, OF, F FieldValue](initialState *TuringState[IF, OF, F], states []*TuringState[IF, OF, F]) *StateMachine[IF, OF, F] {
	s := new(StateMachine[IF, OF, F])
	s.initialState = initialState
	s.states = states
	return s
}

// TuringState is a single state in the StateMachine
type TuringState[IF, OF, F FieldValue] struct {
	transitions        []*TuringStateTransition[IF, OF, F] // Next state to be entered
	isTerminatingState bool                                // If true, then reaching this state ends the program
}

// Create a new state with transitions
func NewTuringState[IF, OF, F FieldValue](transitions []*TuringStateTransition[IF, OF, F]) *TuringState[IF, OF, F] {
	t := new(TuringState[IF, OF, F])
	t.transitions = transitions
	t.isTerminatingState = false
	return t
}

// Create a new state that terminates the program
func NewTuringTerminatingState[IF, OF, F FieldValue]() *TuringState[IF, OF, F] {
	t := new(TuringState[IF, OF, F])
	t.isTerminatingState = true
	return t
}

// TuringStateTransition defines precondition and result of a transition from
// one state to another.
type TuringStateTransition[IF, OF, F FieldValue] struct {
	precondition *TuringTransitionPrecondition[IF, F] // Precondition for this transition
	result       *TuringTransitionResult[IF, OF, F]   // Next state to be entered
}

func NewTuringStateTransition[IF, OF, F FieldValue](precondition *TuringTransitionPrecondition[IF, F], result *TuringTransitionResult[IF, OF, F]) *TuringStateTransition[IF, OF, F] {
	t := new(TuringStateTransition[IF, OF, F])
	t.precondition = precondition
	t.result = result
	return t
}

// TuringTransitionPrecondition holds all preconditions of a state transition.
type TuringTransitionPrecondition[IF, F FieldValue] struct {
	input   *FieldState[IF]
	working []*FieldState[F]
}

func NewTuringTransitionPrecondition[IF, F FieldValue](input *FieldState[IF], working []*FieldState[F]) *TuringTransitionPrecondition[IF, F] {
	t := new(TuringTransitionPrecondition[IF, F])
	t.input = input
	t.working = working
	return t
}
func (t *TuringTransitionPrecondition[IF, F]) Matches(input *Tape[IF], working []*Tape[F]) bool {
	if !t.input.IsIgnored() {
		if !input.Read().Equals(t.input.Field()) {
			return false
		}
	}
	for i, tape := range working {
		if !t.working[i].IsIgnored() {
			if !tape.Read().Equals(t.working[i].Field()) {
				return false
			}
		}
	}
	return true
}

// TuringTransitionResult holds all tape operations and a subsequent state.
type TuringTransitionResult[IF, OF, F FieldValue] struct {
	working        []*FieldState[F]
	tapeDirections []TapeDirection // tapeDirections must hold the directions for both all working tapes and the input tape! len(tapeDirections) = 1 +len(working)
	output         *FieldState[OF]
	state          *TuringState[IF, OF, F]
}

func NewTuringTransitionResult[IF, OF, F FieldValue](working []*FieldState[F], tapeDirections []TapeDirection, output *FieldState[OF], state *TuringState[IF, OF, F]) *TuringTransitionResult[IF, OF, F] {
	t := new(TuringTransitionResult[IF, OF, F])
	t.working = working
	t.tapeDirections = tapeDirections
	t.output = output
	t.state = state
	return t
}

func (t *TuringTransitionResult[IF, OF, F]) Apply(input *Tape[OF], working []*Tape[F], output *Tape[OF], state **TuringState[IF, OF, F]) {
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
			tape.Write(t.working[i].Field())
		}
		// Move working tape (+1 for the input tape)
		tape.Move(t.tapeDirections[i+1])
	}
	// Write to output
	if !t.output.IsIgnored() {
		output.Write(t.output.Field())
	}
	// Report the resulting state to **state.
	*state = t.state
}

// FieldState: Either holds a new field or indicates that this field should be
// ignored / not updated
type FieldState[F FieldValue] struct {
	field  *Field[F]
	ignore bool
}

func NewFieldState[F FieldValue](field *Field[F]) *FieldState[F] {
	f := new(FieldState[F])
	f.field = field
	f.ignore = false
	return f
}
func NewFieldStateIgnore[F FieldValue]() *FieldState[F] {
	f := new(FieldState[F])
	f.field = nil
	f.ignore = true
	return f
}
func (f *FieldState[F]) IsIgnored() bool {
	return f.ignore
}

func (f *FieldState[F]) Field() *Field[F] {
	if f.ignore {
		panic("Cannot return field as it is supposed to be ignored")
	}
	return f.field
}
