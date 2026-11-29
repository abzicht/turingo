// Author: Abzicht (https://github.com/abzicht)

package wasm

import (
	"sort"

	"github.com/abzicht/turingo/turingo"
)

type TapeSnapshot struct {
	Name  string   `json:"name"`
	Head  int64    `json:"head"`
	Start int64    `json:"start"`
	Cells []string `json:"cells"`
}

func TapeSnapshotCreate(machine *turingo.TuringMachine[turingo.CellValueString]) []TapeSnapshot {
	names := make([]string, 0, len(machine.GetTapes()))
	for id := range machine.GetTapes() {
		names = append(names, string(id))
	}
	sort.Strings(names)

	tapes := make([]TapeSnapshot, 0, len(names))
	for _, name := range names {
		tape := machine.GetTape(turingo.TapeID(name))
		start, end := tape.Min(), tape.Max()
		cells := make([]string, 0, end-start+1)
		for i := start; i <= end; i++ {
			cells = append(cells, tape.ReadAt(i).String())
		}
		tapes = append(tapes, TapeSnapshot{
			Name: name, Head: int64(tape.Head()), Start: int64(start), Cells: cells,
		})
	}
	return tapes
}
