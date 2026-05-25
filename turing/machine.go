package turing

type Machine[IF, OF, F FieldValue] struct {
	input        *Tape[IF]
	working      []*Tape[F]
	output       *Tape[OF]
	stateMachine *StateMachine[IF, OF, F]
}

// Create a new k-tape Turing Machine that uses a linked-list field manager.
// IF: FieldValue of     input tape
// OF: FieldValue of    output tape
//
//	F: FieldValue of k working tapes
func NewMachineLList[IF, OF, F FieldValue](k uint, stateMachine *StateMachine[IF, OF, F]) *Machine[IF, OF, F] {
	m := new(Machine[IF, OF, F])
	m.stateMachine = stateMachine
	m.input = NewTape[IF](0, NewFMllist[IF]())
	m.output = NewTape[OF](0, NewFMllist[OF]())
	m.working = make([]*Tape[F], k)
	for i, _ := range m.working {
		m.working[i] = NewTape[F](0, NewFMllist[F]())
	}
	return m
}

// Write a value to the end of the input tape
func (m *Machine[IF, OF, F]) WriteInput(val IF) {
	index := m.input.Max()
	field := m.input.ReadAt(index)
	if !field.IsEmpty() {
		// Max field is not empty. We need to step one field further right
		index++
	}
	m.input = m.input.WriteTo(index, field.WithValue(val))
}

// Perform one clock cycle of the Turing machine
func (m *Machine[IF, OF, F]) ClockCycle() {
	valOutput, hasOutput := m.clockCycleStateMachine()
	if hasOutput {
		m.output = m.output.WriteValue(valOutput).Move(TapeMoveRight)
	}
}

// Perform one clock cycle of the state machine and, if there is one, returns a
// new value that should be written to the end of the output tape.
func (m *Machine[IF, OF, F]) clockCycleStateMachine() (val OF, hasVal bool) {
	return
}
