package wasm

import (
	"sort"
	"strings"

	"github.com/abzicht/turingo/turingo"
	"github.com/abzicht/turingo/turingo_plugins"
)

type ProgramGraphState struct {
	ID          string `json:"id"`
	Active      bool   `json:"active,omitempty"`
	Terminating bool   `json:"terminating,omitempty"`
}

type ProgramGraphEdge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label"`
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
				subgraph.Edges = append(subgraph.Edges, ProgramGraphEdge{
					From:  string(state.ID()),
					To:    string(transition.Result.State.ID()),
					Label: transition.String(),
				})
			}
		}
		graph.Subgraphs = append(graph.Subgraphs, subgraph)
	}
	type namespaceEdge struct {
		from turingo_plugins.Namespace
		to   turingo_plugins.Namespace
	}
	edgeLabels := make(map[namespaceEdge][]string)
	for _, state := range states {
		from := turingo_plugins.NamespaceForStateID(state.ID())
		for _, transition := range state.GetTransitions() {
			to := turingo_plugins.NamespaceForStateID(transition.Result.State.ID())
			edgeLabels[namespaceEdge{from: from, to: to}] = append(edgeLabels[namespaceEdge{from: from, to: to}], transition.String())
		}
	}

	edges := make([]namespaceEdge, 0, len(edgeLabels))
	for edge := range edgeLabels {
		edges = append(edges, edge)
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].from == edges[j].from {
			return edges[i].to < edges[j].to
		}
		return edges[i].from < edges[j].from
	})
	for _, edge := range edges {
		graph.Edges = append(graph.Edges, ProgramGraphEdge{
			From:  string(edge.from),
			To:    string(edge.to),
			Label: strings.Join(edgeLabels[edge], "\n"),
		})
	}
	return graph
}
