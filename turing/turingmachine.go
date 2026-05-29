package turing

type TuringMachine[IF, OF, F CellValue] struct {
	input        *Tape[IF]
	working      []*Tape[F]
	Output       *Tape[OF]
	initialState *TuringState[IF, OF, F] // State at program start
	currentState *TuringState[IF, OF, F] // Current state
}

// Create a new k-tape Turing Machine that uses a linked-list cell manager.
// Make sure that a state is set (SetState) before starting the clock
// IF: CellValue of     input tape
// OF: CellValue of    output tape
// F: CellValue of k working tapes
func NewTuringMachineLList[IF, OF, F CellValue](k uint) *TuringMachine[IF, OF, F] {
	m := new(TuringMachine[IF, OF, F])
	m.input = NewTape[IF](0, NewFMllist[IF]())
	m.Output = NewTape[OF](0, NewFMllist[OF]())
	m.working = make([]*Tape[F], k)
	for i, _ := range m.working {
		m.working[i] = NewTape[F](0, NewFMllist[F]())
	}
	return m
}

func (m *TuringMachine[IF, OF, F]) SetState(state *TuringState[IF, OF, F]) *TuringMachine[IF, OF, F] {
	if nil == state {
		panic("Provided state is nil")
	}
	if nil == m.initialState {
		m.initialState = state
	}
	m.currentState = state
	return m
}

func (m *TuringMachine[IF, OF, F]) GetState() (state *TuringState[IF, OF, F]) {
	return m.currentState
}

// Write a value to the end of the input tape
func (m *TuringMachine[IF, OF, F]) WriteInput(val IF) *TuringMachine[IF, OF, F] {
	index := m.input.Max()
	cell := m.input.ReadAt(index)
	if !cell.IsEmpty() {
		// Max cell is not empty. We need to step one cell further right
		index++
	}
	m.input = m.input.WriteTo(index, cell.WithValue(val))
	return m
}

// Perform one clock cycle of the Turing machine
func (m *TuringMachine[IF, OF, F]) ClockCycle() (state *TuringState[IF, OF, F], terminated, illegalState bool) {
	if nil == m.currentState {
		panic("Cannot perform clock cycle. Turing machine state is nil. Set a state via SetState.")
	}
	state, terminated, illegalState = m.currentState.ClockCycle(m.input, m.working, m.Output)
	if !terminated && !illegalState {
		m.currentState = state
	}
	return
}
