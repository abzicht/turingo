package wasm

import (
	"sort"

	"github.com/abzicht/turingo/turingo"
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

	graph.States = make([]ProgramGraphState, 0, len(states))
	graph.Edges = make([]ProgramGraphEdge, 0)

	for _, state := range states {
		graph.States = append(graph.States, ProgramGraphState{
			ID: string(state.ID()), Terminating: state.IsTerminating(),
		})
		for _, transition := range state.GetTransitions() {
			graph.Edges = append(graph.Edges, ProgramGraphEdge{
				From:  string(state.ID()),
				To:    string(transition.Result.State.ID()),
				Label: transition.String(),
			})
		}
	}
	return graph
}
