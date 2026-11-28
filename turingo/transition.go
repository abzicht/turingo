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

const (
	SYM_TRANSITION string = "->"
)

// TuringStateTransition defines precondition and result of a transition from
// one state to another.
type TuringStateTransition[F CellValue] struct {
	Precondition *TransitionPrecondition[F] // Precondition for this transition
	Result       *TransitionResult[F]       // Next state to be entered
}

func NewTuringStateTransition[F CellValue](precondition *TransitionPrecondition[F], result *TransitionResult[F]) *TuringStateTransition[F] {
	t := new(TuringStateTransition[F])
	t.Precondition = precondition
	t.Result = result
	return t
}

func (t *TuringStateTransition[F]) Match(tm TapeManager[F]) *TransitionMatch {
	return t.Precondition.Match(tm)
}

func (t *TuringStateTransition[F]) Apply(tm TapeManager[F]) (state *TuringState[F]) {
	return t.Result.Apply(tm)
}

func (t *TuringStateTransition[F]) String() string {
	return t.Precondition.String() + " " + SYM_TRANSITION + " " + t.Result.String()
}
