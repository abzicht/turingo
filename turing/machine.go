package turing

type Machine[IF, OF, F FieldValue] struct {
	input   *Tape[IF]
	working []*Tape[F]
	output  *Tape[OF]
}

// Create a new k-tape Turing Machine that uses a linked-list field manager.
func NewMachineLList[IF, OF, F FieldValue](k uint) *Machine[IF, OF, F] {
	m := new(Machine[IF, OF, F])
	m.input = NewTape[IF](0, NewFMllist[IF]())
	m.output = NewTape[OF](0, NewFMllist[OF]())
	m.working = make([]*Tape[F], k)
	for i, _ := range m.working {
		m.working[i] = NewTape[F](0, NewFMllist[F]())
	}
	return m
}
