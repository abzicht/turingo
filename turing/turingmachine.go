package turing

type TuringMachine[IF, OF, F CellValue] struct {
	input        *Tape[IF]
	working      []*Tape[F]
	output       *Tape[OF]
	stateMachine *StateMachine[IF, OF, F]
}

// Create a new k-tape Turing Machine that uses a linked-list cell manager.
// IF: CellValue of     input tape
// OF: CellValue of    output tape
//
//	F: CellValue of k working tapes
func NewTuringMachineLList[IF, OF, F CellValue](k uint, stateMachine *StateMachine[IF, OF, F]) *TuringMachine[IF, OF, F] {
	m := new(TuringMachine[IF, OF, F])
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
func (m *TuringMachine[IF, OF, F]) WriteInput(val IF) {
	index := m.input.Max()
	cell := m.input.ReadAt(index)
	if !cell.IsEmpty() {
		// Max cell is not empty. We need to step one cell further right
		index++
	}
	m.input = m.input.WriteTo(index, cell.WithValue(val))
}

// Perform one clock cycle of the Turing machine
func (m *TuringMachine[IF, OF, F]) ClockCycle() {
	valOutput, hasOutput := m.clockCycleStateMachine()
	if hasOutput {
		m.output = m.output.WriteValue(valOutput).Move(TapeMoveRight)
	}
}

// Perform one clock cycle of the state machine and, if there is one, returns a
// new value that should be written to the end of the output tape.
func (m *TuringMachine[IF, OF, F]) clockCycleStateMachine() (val OF, hasVal bool) {
	return
}
