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

import (
	"maps"
	"regexp"

	"github.com/abzicht/llog"
)

var isTapeInitRE = regexp.MustCompile(
	`^([#;\w\d]+):([#;\w\d]+)(?::([LNR]))?\s*(?:#.*)?$`,
)

type tapeIns[F CellValue] struct {
	cell      *Cell[F]
	direction TapeDirection
}

// TapeInit is used for initializing various tapes with data.
type TapeInit[F CellValue] struct {
	tapeIns map[TapeID][]tapeIns[F]
}

func NewTapeInit[F CellValue]() *TapeInit[F] {
	t := new(TapeInit[F])
	t.tapeIns = make(map[TapeID][]tapeIns[F], 0)
	return t
}

// Add cell values and move directions as cell instruction
func (t *TapeInit[F]) Add(tapeID TapeID, cell *Cell[F], direction TapeDirection) *TapeInit[F] {
	t.tapeIns[tapeID] = append(t.tapeIns[tapeID], tapeIns[F]{cell: cell, direction: direction})
	return t
}

// Apply the tape initialization on a tape manager
func (t *TapeInit[F]) Apply(tm TapeManager[F]) {
	for tapeID := range maps.Keys(t.tapeIns) {
		tape := tm.GetTape(tapeID)
		for _, ins := range t.tapeIns[tapeID] {
			tape.Write(ins.cell)
			tape.Move(ins.direction)
		}
	}
}

// Join the data of two TapeInit objects.
func (t *TapeInit[F]) Join(t2 *TapeInit[F]) *TapeInit[F] {
	for tapeID := range maps.Keys(t2.tapeIns) {
		t.tapeIns[tapeID] = append(t.tapeIns[tapeID], t2.tapeIns[tapeID]...)
	}
	return t
}

func (t *TapeInit[F]) Parse(line string, parseValF ValParserFn[F]) *TapeInit[F] {
	llog.Debugf("Parsing tape initialization '%s'\n", line)
	matches := isTapeInitRE.FindStringSubmatch(line)
	llog.Debugf("Matches: '%v'\n", matches)

	tapeID := TapeID(matches[1])

	value := parseValF(matches[2])
	cell := NewCell[F]()
	if SYM_EMPTY_CELL != matches[2] {
		cell.WithValue(value)
	}

	direction := TapeMoveNone
	if 0 < len(matches[3]) {
		// A direction was specified
		direction = ParseTapeDirection(matches[3])
	}
	t.Add(tapeID, cell, direction)
	return t
}

func IsTapeInit(line string) bool {
	return 0 < len(isTapeInitRE.FindString(line))
}
