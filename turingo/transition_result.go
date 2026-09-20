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
	"maps"
	"slices"

	"github.com/abzicht/llog"
)

// TransitionResult holds all tape operations and a subsequent state.
type TransitionResult[F CellValue] struct {
	tapeValues     map[TapeID]*CellTransition[F]
	tapeDirections map[TapeID]TapeDirection // tapeDirections must hold the directions for both all working tapes and the input tape! len(tapeDirections) = 1 +len(working)
	state          *TuringState[F]
}

func NewTransitionResult[F CellValue](tapeValues map[TapeID]*CellTransition[F], tapeDirections map[TapeID]TapeDirection, state *TuringState[F]) *TransitionResult[F] {
	t := new(TransitionResult[F])
	t.tapeValues = tapeValues
	t.tapeDirections = tapeDirections
	t.state = state
	return t
}

func (t *TransitionResult[F]) Apply(tm TapeManager[F]) (state *TuringState[F]) {
	// Write/Clear tapes
	for tapeID := range maps.Keys(t.tapeValues) {
		tapeValue := t.tapeValues[tapeID]
		if !tapeValue.IsIgnored() {
			if SYM_INPUT_TAPE == tapeID {
				llog.Panic("illegal attempt to write to input tape")
			}
			tm.GetTape(tapeID).Write(tapeValue.Cell())
		}
	}
	// Move tapes
	for tapeID := range maps.Keys(t.tapeDirections) {
		tapeDirection := t.tapeDirections[tapeID]
		if SYM_OUTPUT_TAPE == tapeID {
			llog.Panic("illegal attempt to move head of output tape")
		}
		// Move tape
		tm.GetTape(tapeID).Move(tapeDirection)
	}
	// Move output tape
	if tapeValue, ok := t.tapeValues[SYM_OUTPUT_TAPE]; ok {
		if !tapeValue.IsIgnored() {
			tm.GetOutputTape().Move(TapeMoveRight)
		}
	}
	// Report the resulting state.
	state = t.state
	return
}

func (t *TransitionResult[F]) String() string {
	str := string(t.state.ID())
	tapeIDs := slices.Collect(maps.Keys(t.tapeValues))
	slices.Sort(tapeIDs)
	for _, tapeID := range tapeIDs {
		str += " " + string(tapeID) + ":" + t.tapeValues[tapeID].String()
		dir, ok := t.tapeDirections[tapeID]
		if ok {
			str += ":" + dir.String()
		}
	}
	return str
}
