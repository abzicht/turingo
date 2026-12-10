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

package wasm

import (
	"fmt"
	"sort"

	"github.com/abzicht/turingo/turingo"
	"github.com/abzicht/turingo/turingo_plugins"
)

type ProgramGraphState struct {
	ID          string `json:"id"`
	Active      bool   `json:"active,omitempty"`
	Terminating bool   `json:"terminating,omitempty"`
}

type ProgramGraphEdge struct {
	From        string   `json:"from"`
	To          string   `json:"to"`
	Transitions []string `json:"transitions"`
}

type ProgramGraph struct {
	States    []ProgramGraphState    `json:"states"`
	Edges     []ProgramGraphEdge     `json:"edges"`
	Subgraphs []ProgramGraphSubgraph `json:"subgraphs"`
}

type ProgramGraphSubgraph struct {
	ID     string              `json:"id"`
	States []ProgramGraphState `json:"states"`
	Edges  []ProgramGraphEdge  `json:"edges"`
}

func NewProgramGraph(program *turingo.TuringProgram[turingo.CellValueString]) *ProgramGraph {
	graph := new(ProgramGraph)
	states := program.GetStates()
	sort.Slice(states, func(i, j int) bool {
		return states[i].ID() < states[j].ID()
	})

	namespaceLogger := turingo_plugins.NewNamespaceLogger[turingo.CellValueString]()
	for _, state := range states {
		namespaceLogger.RegisterStates(state.ID())
	}
	namespaces := namespaceLogger.GetStateNamespaces()
	terminating := make(map[turingo_plugins.Namespace]bool, len(namespaces))
	for _, state := range states {
		namespace := turingo_plugins.NamespaceForStateID(state.ID())
		terminating[namespace] = terminating[namespace] || state.IsTerminating()
	}

	graph.States = make([]ProgramGraphState, 0, len(namespaces))
	graph.Edges = make([]ProgramGraphEdge, 0)
	graph.Subgraphs = make([]ProgramGraphSubgraph, 0, len(namespaces))

	for _, namespace := range namespaces {
		graph.States = append(graph.States, ProgramGraphState{
			ID: string(namespace), Terminating: terminating[namespace],
		})

		subgraph := ProgramGraphSubgraph{
			ID:     string(namespace),
			States: make([]ProgramGraphState, 0),
			Edges:  make([]ProgramGraphEdge, 0),
		}
		subgraphEdgeLabels := make(map[graphEdgeKey][]string)
		for _, state := range states {
			if turingo_plugins.NamespaceForStateID(state.ID()) != namespace {
				continue
			}
			subgraph.States = append(subgraph.States, ProgramGraphState{
				ID: string(state.ID()), Terminating: state.IsTerminating(),
			})
			for _, transition := range state.GetTransitions() {
				if turingo_plugins.NamespaceForStateID(transition.Result.State.ID()) != namespace {
					continue
				}
				subgraphEdgeLabels[graphEdgeKey{from: string(state.ID()), to: string(transition.Result.State.ID())}] = append(subgraphEdgeLabels[graphEdgeKey{from: string(state.ID()), to: string(transition.Result.State.ID())}], fmt.Sprintf("%s %s", state.ID(), transition.String()))
			}
		}
		subgraph.Edges = graphEdges(subgraphEdgeLabels)
		graph.Subgraphs = append(graph.Subgraphs, subgraph)
	}
	edgeLabels := make(map[graphEdgeKey][]string)
	for _, state := range states {
		from := string(turingo_plugins.NamespaceForStateID(state.ID()))
		for _, transition := range state.GetTransitions() {
			to := string(turingo_plugins.NamespaceForStateID(transition.Result.State.ID()))
			edgeLabels[graphEdgeKey{from: from, to: to}] = append(edgeLabels[graphEdgeKey{from: from, to: to}], fmt.Sprintf("%s %s", from, transition.String()))
		}
	}
	graph.Edges = graphEdges(edgeLabels)
	return graph
}

type graphEdgeKey struct {
	from string
	to   string
}

func graphEdges(edgeLabels map[graphEdgeKey][]string) []ProgramGraphEdge {
	edges := make([]graphEdgeKey, 0, len(edgeLabels))
	for edge := range edgeLabels {
		edges = append(edges, edge)
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].from == edges[j].from {
			return edges[i].to < edges[j].to
		}
		return edges[i].from < edges[j].from
	})
	result := make([]ProgramGraphEdge, 0, len(edges))
	for _, edge := range edges {
		result = append(result, ProgramGraphEdge{
			From: edge.from, To: edge.to, Transitions: edgeLabels[edge],
		})
	}
	return result
}
