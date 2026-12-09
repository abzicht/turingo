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
	"slices"
	"strings"

	"github.com/abzicht/turingo/turingo"
)

const (
	SYM_NAMESPACE_SEPARATOR string = "_"
)

type Namespace string
type NamespaceSuffix string

// NamespaceLogger keeps track of utilized states and tapes at runtime and
// sorts them into namespaces.
// Namespaces are generally represented by prefixes in state and tape names.
type NamespaceLogger[F turingo.CellValue] struct {
	states map[Namespace]map[NamespaceSuffix]bool
	tapes  map[Namespace]map[NamespaceSuffix]bool
}

func NewNamespaceLogger[F turingo.CellValue]() *NamespaceLogger[F] {
	n := new(NamespaceLogger[F])
	n.states = make(map[Namespace]map[NamespaceSuffix]bool, 0)
	n.tapes = make(map[Namespace]map[NamespaceSuffix]bool, 0)
	return n
}

func splitPrefix(value string) (namespace Namespace, suffix NamespaceSuffix, found bool) {
	before, after, found := strings.Cut(value, SYM_NAMESPACE_SEPARATOR)
	return Namespace(before), NamespaceSuffix(after), found
}

// NamespaceForStateID returns the namespace represented by a state ID. IDs
// without a separator are their own namespace.
func NamespaceForStateID(stateID turingo.TuringStateID) Namespace {
	namespace, _, _ := splitPrefix(string(stateID))
	return namespace
}

// NamespaceForTapeID returns the namespace represented by a tape ID. IDs
// without a separator are their own namespace.
func NamespaceForTapeID(tapeID turingo.TapeID) Namespace {
	namespace, _, _ := splitPrefix(string(tapeID))
	return namespace
}

// GetStateNamespaces returns the namespaces registered for states in sorted
// order.
func (n *NamespaceLogger[F]) GetStateNamespaces() []Namespace {
	namespaces := slices.Collect(maps.Keys(n.states))
	slices.Sort(namespaces)
	return namespaces
}

// GetTapeNamespaces returns the namespaces registered for tapes in sorted
// order.
func (n *NamespaceLogger[F]) GetTapeNamespaces() []Namespace {
	namespaces := slices.Collect(maps.Keys(n.tapes))
	slices.Sort(namespaces)
	return namespaces
}

func (n *NamespaceLogger[F]) RegisterStates(stateIDs ...turingo.TuringStateID) {
	for _, stateID := range stateIDs {
		namespace, suffix, _ := splitPrefix(string(stateID))
		if _, ok := n.states[namespace]; !ok {
			n.states[namespace] = make(map[NamespaceSuffix]bool)
		}
		n.states[namespace][suffix] = true
	}
}

func (n *NamespaceLogger[F]) RegisterTapes(tapeIDs ...turingo.TapeID) {
	for _, tapeID := range tapeIDs {
		namespace, suffix, _ := splitPrefix(string(tapeID))
		if _, ok := n.tapes[namespace]; !ok {
			n.tapes[namespace] = make(map[NamespaceSuffix]bool)
		}
		n.tapes[namespace][suffix] = true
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
