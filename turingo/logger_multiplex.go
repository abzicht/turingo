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

import (
	"sync"
)

// MultiplexLogger multiplexes to multiple StateLoggers and TapeLoggers.
// Multiplexing is done in parallel but blocking.
type MultiplexLogger[F CellValue] struct {
	stateLoggers []StateLogger[F]
	tapeLoggers  []TapeLogger[F]
}

func NewMultiplexLogger[F CellValue]() *MultiplexLogger[F] {
	m := new(MultiplexLogger[F])
	m.stateLoggers = make([]StateLogger[F], 0)
	m.tapeLoggers = make([]TapeLogger[F], 0)
	return m
}

func (m *MultiplexLogger[F]) AddStateLogger(logger ...StateLogger[F]) {
	m.stateLoggers = append(m.stateLoggers, logger...)
}

func (m *MultiplexLogger[F]) AddTapeLogger(logger ...TapeLogger[F]) {
	m.tapeLoggers = append(m.tapeLoggers, logger...)
}

func (m *MultiplexLogger[F]) LogStateChange(state *TuringState[F], transition *TuringStateTransition[F]) {
	var wg sync.WaitGroup
	for _, stateLogger := range m.stateLoggers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			stateLogger.LogStateChange(state, transition)
		}()
	}
	wg.Wait()
}

func (m *MultiplexLogger[F]) LogRead(tape *Tape[F], index CellIndex, cell *Cell[F]) {
	var wg sync.WaitGroup
	for _, tapeLogger := range m.tapeLoggers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tapeLogger.LogRead(tape, index, cell)
		}()
	}
	wg.Wait()
}

func (m *MultiplexLogger[F]) LogMove(tape *Tape[F], indexPrev, indexNow CellIndex) {
	var wg sync.WaitGroup
	for _, tapeLogger := range m.tapeLoggers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tapeLogger.LogMove(tape, indexPrev, indexNow)
		}()
	}
	wg.Wait()
}

func (m *MultiplexLogger[F]) LogWrite(tape *Tape[F], index CellIndex, cellPrev, cellCurrent *Cell[F]) {
	var wg sync.WaitGroup
	for _, tapeLogger := range m.tapeLoggers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tapeLogger.LogWrite(tape, index, cellPrev, cellCurrent)
		}()
	}
	wg.Wait()
}
