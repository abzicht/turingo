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
)

// TransitionPrecondition holds all preconditions of a state transition.
type TransitionPrecondition[F CellValue] struct {
	tapeValues map[TapeID]*CellTransition[F]
}

func NewTransitionPrecondition[F CellValue](tapeValues map[TapeID]*CellTransition[F]) *TransitionPrecondition[F] {
	t := new(TransitionPrecondition[F])
	t.tapeValues = tapeValues
	return t
}

func (t *TransitionPrecondition[F]) Match(tm TapeManager[F]) *TransitionMatch {
	var score TransitionMatchScore = 0
	for tapeID := range maps.Keys(t.tapeValues) {
		tapeValue := t.tapeValues[tapeID]
		if !tapeValue.IsIgnored() {
			if !tm.GetTape(tapeID).Read().Equals(tapeValue.Cell()) {
				return NewTransitionMismatch()
			}
			score++
		}
	}
	return NewTransitionMatch(score)
}

func (t *TransitionPrecondition[F]) String() string {
	str := ""
	tapeIDs := slices.Collect(maps.Keys(t.tapeValues))
	slices.Sort(tapeIDs)
	for _, tapeID := range tapeIDs {
		str += string(tapeID) + ":" + t.tapeValues[tapeID].String() + " "
	}
	return str
}
