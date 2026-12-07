package wasm

import (
	"sort"

	"github.com/abzicht/turingo/turingo"
	"github.com/abzicht/turingo/turingo_plugins"
)

type ProgramGraphState struct {
	ID          string `json:"id"`
	Terminating bool   `json:"terminating,omitempty"`
}

type ProgramGraphEdge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label"`
}

type ProgramGraph struct {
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

	for _, namespace := range namespaces {
		graph.States = append(graph.States, ProgramGraphState{
			ID: string(namespace), Terminating: terminating[namespace],
		})
	}
	for _, state := range states {
		from := string(turingo_plugins.NamespaceForStateID(state.ID()))
		for _, transition := range state.GetTransitions() {
			graph.Edges = append(graph.Edges, ProgramGraphEdge{
				From:  from,
				To:    string(turingo_plugins.NamespaceForStateID(transition.Result.State.ID())),
				Label: transition.String(),
			})
		}
	}
	return graph
}
