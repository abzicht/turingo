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
	"maps"

	"github.com/abzicht/turingo/turingo"
)

// NamespaceLogger keeps track of utilized states and tapes at runtime and
// sorts them into namespaces.
// Namespaces are generally represented by prefixes in state and tape names.
type NamespaceLogger[F turingo.CellValue] struct {
	states map[turingo.TuringStateID]bool
	tapes  map[turingo.TapeID]bool
}

func NewNamespaceLogger[F turingo.CellValue]() *NamespaceLogger[F] {
	n := new(NamespaceLogger[F])
	n.states = make(map[turingo.TuringStateID]bool, 0)
	n.tapes = make(map[turingo.TapeID]bool, 0)
	return n
}

// TODO: add function that parses prefix from StateID or TapeID and adjust maps
// such that they point to corresponding prefix cluster.

func (n *NamespaceLogger[F]) RegisterStates(stateIDs ...turingo.TuringStateID) {
	for _, stateID := range stateIDs {
		_, ok := n.states[stateID]
		if !ok {
			n.states[stateID] = true
		}
	}
}

func (n *NamespaceLogger[F]) RegisterTapes(tapeIDs ...turingo.TapeID) {
	for _, tapeID := range tapeIDs {
		_, ok := n.tapes[tapeID]
		if !ok {
			n.tapes[tapeID] = true
		}
	}
}

func (n *NamespaceLogger[F]) LogStateChange(state *turingo.TuringState[F], transition *turingo.TuringStateTransition[F]) {
	n.RegisterStates(state.ID(), transition.Result.State.ID())
	for tapeID := range maps.Keys(transition.Precondition.TapeValues) {
		n.RegisterTapes(tapeID)
	}
	for tapeID := range maps.Keys(transition.Result.TapeValues) {
		n.RegisterTapes(tapeID)
	}
	for tapeID := range maps.Keys(transition.Result.TapeDirections) {
		n.RegisterTapes(tapeID)
	}
}
