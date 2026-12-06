/**
 * Copyright (C) 2026 Abzicht (https://github.com/abzicht)
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */
package turingo

type TuringProgram[F CellValue] struct {
	initialState *TuringState[F]
	states       map[TuringStateID]*TuringState[F]
	tapeInit     *TapeInit[F]
}

func NewTuringProgram[F CellValue]() *TuringProgram[F] {
	t := new(TuringProgram[F])
	t.states = make(map[TuringStateID]*TuringState[F], 0)
	t.tapeInit = NewTapeInit[F]()
	return t
}

func (t *TuringProgram[F]) GetInitialState() (*TuringState[F], bool) {
	return t.initialState, nil != t.initialState
}

func (t *TuringProgram[F]) GetState(id TuringStateID) (*TuringState[F], bool) {
	state, ok := t.states[id]
	return state, ok
}

// GetStates returns all states in the program.
func (t *TuringProgram[F]) GetStates() []*TuringState[F] {
	states := make([]*TuringState[F], 0, len(t.states))
	for _, state := range t.states {
		states = append(states, state)
	}
	return states
}

func (t *TuringProgram[F]) WithInitialState(state *TuringState[F]) *TuringProgram[F] {
	t.initialState = state
	t.states[state.ID()] = state
	return t
}

func (t *TuringProgram[F]) WithState(state *TuringState[F]) *TuringProgram[F] {
	t.states[state.ID()] = state
	return t
}

func (t *TuringProgram[F]) GetTapeInit() *TapeInit[F] {
	return t.tapeInit
}
func (t *TuringProgram[F]) WithTapeInit(tapeInit *TapeInit[F]) *TuringProgram[F] {
	t.tapeInit.Join(tapeInit)
	return t
}
