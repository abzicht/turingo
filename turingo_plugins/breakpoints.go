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

package turingo_plugins

import (
	"fmt"

	"github.com/abzicht/gogenericfunc/fun"
	"github.com/abzicht/llog"
	"github.com/abzicht/turingo/turingo"
)

type TuringoBreakpointID uint64

/*
* Breakpoints fire, if their present stateID and precondition match with a turing
* machine's current state.
 */
type TuringoBreakpoint[F turingo.CellValue] struct {
	ID           TuringoBreakpointID
	stateID      fun.Option[turingo.TuringStateID]
	precondition fun.Option[*turingo.TransitionPrecondition[F]]
	isEnabled    bool
}

func NewTuringoBreakpoint[F turingo.CellValue](id TuringoBreakpointID) *TuringoBreakpoint[F] {
	tb := new(TuringoBreakpoint[F])
	tb.ID = id
	tb.isEnabled = true
	tb.stateID = fun.NewNone[turingo.TuringStateID]()
	tb.precondition = fun.NewNone[*turingo.TransitionPrecondition[F]]()
	return tb
}

/* Disable the breakpoint. Method Match always returns true. */
func (tb *TuringoBreakpoint[F]) Disable() *TuringoBreakpoint[F] {
	tb.isEnabled = false
	return tb
}

/* Enable the breakpoint. See also Disable. */
func (tb *TuringoBreakpoint[F]) Enable() *TuringoBreakpoint[F] {
	tb.isEnabled = true
	return tb
}

/* Add a stateID that is checked by method Match */
func (tb *TuringoBreakpoint[F]) WithState(stateID turingo.TuringStateID) *TuringoBreakpoint[F] {
	tb.stateID = fun.NewSome[turingo.TuringStateID](stateID)
	return tb
}

/* Add a precondition that is checked by method Match */
func (tb *TuringoBreakpoint[F]) WithPrecondition(precondition *turingo.TransitionPrecondition[F]) *TuringoBreakpoint[F] {
	tb.precondition = fun.NewSome[*turingo.TransitionPrecondition[F]](precondition)
	return tb
}

/* Check, if a given state and tape manager's current tape values match with
* the breakpoint conditions.
* The breakpoint's stateID and precondition are both optional. If one of them
* is absent, then only the other property is matched.
* Returns false, if the breakpoint is not enabled or if it has no conditions at
* all (tb.stateID and tb.precondition are both fun.None).
 */
func (tb *TuringoBreakpoint[F]) Match(stateID turingo.TuringStateID, tm turingo.TapeManager[F]) bool {
	if !tb.isEnabled {
		return false
	}
	var retVal bool = false
	switch tb.stateID.(type) {
	default:
		llog.Panic("Unsupported type")
	case fun.Some[turingo.TuringStateID]:
		if tb.stateID.GetValue() != stateID {
			return false
		}
		retVal = true
	case fun.None[turingo.TuringStateID]:
	}
	switch tb.precondition.(type) {
	default:
		llog.Panic("Unsupported type")
	case fun.Some[*turingo.TransitionPrecondition[F]]:
		transitionMatch := tb.precondition.GetValue().Match(tm)
		retVal = transitionMatch.Matches
	case fun.None[*turingo.TransitionPrecondition[F]]:
	}
	return retVal
}

func (tb *TuringoBreakpoint[F]) String() string {
	enabledStr := "disabled"
	if tb.isEnabled {
		enabledStr = "enabled"
	}
	str := fmt.Sprintf("%d (%s)", tb.ID, enabledStr)
	switch tb.stateID.(type) {
	default:
		llog.Panic("Unsupported type")
	case fun.Some[turingo.TuringStateID]:
		str += fmt.Sprintf(" %s", tb.stateID.GetValue())
	case fun.None[turingo.TuringStateID]:
	}
	switch tb.precondition.(type) {
	default:
		llog.Panic("Unsupported type")
	case fun.Some[*turingo.TransitionPrecondition[F]]:
		str += fmt.Sprintf(" %s", tb.precondition.GetValue().String())
	case fun.None[*turingo.TransitionPrecondition[F]]:
	}
	return str
}

func (tID TuringoBreakpointID) String() string {
	return fmt.Sprintf("%d", tID)
}
