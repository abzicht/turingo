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
	"sort"

	"github.com/abzicht/turingo/turingo"
	"github.com/abzicht/turingo/turingo_plugins"
)

type TapeSnapshot struct {
	Name      string                    `json:"name"`
	Namespace turingo_plugins.Namespace `json:"namespace"`
	Head      int64                     `json:"head"`
	Start     int64                     `json:"start"`
	Cells     []string                  `json:"cells"`
}

func TapeSnapshotCreate(machine *turingo.TuringMachine[turingo.CellValueString]) []TapeSnapshot {
	names := make([]string, 0, len(machine.GetTapes()))
	for id := range machine.GetTapes() {
		names = append(names, string(id))
	}
	sort.Strings(names)

	namespaceLogger := turingo_plugins.NewNamespaceLogger[turingo.CellValueString]()
	tapeIDs := make([]turingo.TapeID, 0, len(names))
	for _, name := range names {
		tapeIDs = append(tapeIDs, turingo.TapeID(name))
	}
	namespaceLogger.RegisterTapes(tapeIDs...)
	tapeNamespaces := namespaceLogger.GetTapeNamespaces()

	tapes := make([]TapeSnapshot, 0, len(names))
	for _, namespace := range tapeNamespaces {
		for _, name := range names {
			if turingo_plugins.NamespaceForTapeID(turingo.TapeID(name)) != namespace {
				continue
			}
			tape := machine.GetTape(turingo.TapeID(name))
			start, end := tape.Min(), tape.Max()
			cells := make([]string, 0, end-start+1)
			for i := start; i <= end; i++ {
				cells = append(cells, tape.ReadAt(i).String())
			}
			tapes = append(tapes, TapeSnapshot{
				Name: name, Namespace: namespace, Head: int64(tape.Head()), Start: int64(start), Cells: cells,
			})
		}
	}
	return tapes
}
