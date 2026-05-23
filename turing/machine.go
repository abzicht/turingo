package turing

type Machine[IF, OF, F FieldValue] struct {
	input   *Band[IF]
	working []*Band[F]
	output  *Band[OF]
}

// Create a new k-band Turing Machine that uses a linked-list field manager.
func NewMachineLList[IF, OF, F FieldValue](k uint) *Machine[IF, OF, F] {
	m := new(Machine[IF, OF, F])
	m.input = NewBand[IF](0, NewFMllist[IF]())
	m.output = NewBand[OF](0, NewFMllist[OF]())
	m.working = make([]*Band[F], k)
	for i, _ := range m.working {
		m.working[i] = NewBand[F](0, NewFMllist[F]())
	}
	return m
}
