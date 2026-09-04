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
package turing

import (
	"fmt"
	"strings"
)

type ValParserFn[F CellValue] func(string) F

type Instruction[IF, OF, F CellValue] struct {
	FromState     TuringStateID        // e.g., "state1"
	InputTape     *CellTransition[IF]  // value in input tape
	FromTape      []*CellTransition[F] // k>=1 symbols on left side
	ToState       TuringStateID        // e.g., "state2"
	ToTape        []*CellTransition[F] // k symbols on right side, aligned with FromTape
	OutputTape    *CellTransition[OF]  // value in output tape
	HeadMoves     []TapeDirection      // k+1 directions for input and working tapes
	IsTerminating bool                 // If true, no other values but FromState must be set
}

// Create a TuringStateTransition from the given instruction. Uses a provided
// state map to link the new transition with existing states
func (ins *Instruction[IF, OF, F]) ToStateTransition(states map[TuringStateID]*TuringState[IF, OF, F]) (transition *TuringStateTransition[IF, OF, F]) {
	resultState, ok := states[ins.ToState]
	if !ok {
		panic(fmt.Sprintf("Could not find transition result state '%s' for instruction of input state '%s'", ins.ToState, ins.FromState))
	}
	precondition := NewTuringTransitionPrecondition[IF, F](ins.InputTape, ins.FromTape)
	result := NewTuringTransitionResult[IF, OF, F](ins.ToTape, ins.HeadMoves, ins.OutputTape, resultState)
	return NewTuringStateTransition[IF, OF, F](precondition, result)
}

// ParseInstruction parses one instruction line.
// Example valid line:
// "STATE1 val0 # val2 _ -> STATE2 val0 val2 _ R R N _"
func ParseInstruction[IF, OF, F CellValue](line string, parseValIF ValParserFn[IF], parseValOF ValParserFn[OF], parseValF ValParserFn[F]) *Instruction[IF, OF, F] {
	// Trim and normalize spaces
	line = strings.TrimSpace(line)
	if line == "" {
		panic("empty line")
	}

	// Split at arrow
	parts := strings.Split(line, SYM_TRANSITION)
	if len(parts) != 2 {
		fields := strings.Fields(line)
		if len(fields) == 1 {
			// This is a terminating state that only defines its name
			return &Instruction[IF, OF, F]{
				FromState:     TuringStateID(fields[0]),
				IsTerminating: true,
			}
		}
		panic(fmt.Sprintf("instruction must contain a single '"+SYM_TRANSITION+"': '%s'", line))
	}
	left := strings.TrimSpace(parts[0])
	right := strings.TrimSpace(parts[1])

	// Tokenize by whitespace
	leftToks := strings.Fields(left)
	rightToks := strings.Fields(right)

	if len(leftToks) < 3 {
		panic(fmt.Sprintf("left side must contain at least a state and two tape symbols: '%s'", line))
	}
	if len(rightToks) < 5 {
		panic(fmt.Sprintf("right side must contain at least a state, two tape symbols and two directions: '%s'", line))
	}

	fromState := TuringStateID(leftToks[0])
	inputTape := CellTransitionParse[IF](leftToks[1], parseValIF)
	fromTape := make([]*CellTransition[F], len(leftToks[2:]))
	for i, val := range leftToks[2:] {
		fromTape[i] = CellTransitionParse[F](val, parseValF)
	}

	toState := TuringStateID(rightToks[0])
	toFields := rightToks[1 : len(rightToks)-1]
	outputTape := CellTransitionParse[OF](rightToks[len(rightToks)-1], parseValOF)

	// We need to split toFields into tape symbols and directions.
	// Assumption: there are exactly len(fromTape) tape-symbol tokens on the right
	// and the remainder are directions (one per tape position)
	n := len(fromTape)
	if len(toFields) < n {
		panic(fmt.Sprintf("right side must contain at least %d tokens for tape output': '%s'", n, line))
	}

	// If the right side has exactly 2*n fields, treat first n as symbols, last n as directions.
	// Otherwise if it has exactly n fields, treat them as symbols and set directions to N.
	toTape := make([]*CellTransition[F], n)
	for i, val := range toFields[:n] {
		toTape[i] = CellTransitionParse[F](val, parseValF)
	}

	headMoves := make([]TapeDirection, n+1)

	if len(toFields) == n {
		// default directions to N
		for i := range headMoves {
			headMoves[i] = TapeMoveNone
		}
	} else if len(toFields) == 2*n+1 {
		for i, dt := range toFields[n : n+n+1] {
			headMoves[i] = ParseTapeDirection(dt)
		}
	} else {
		panic(fmt.Sprintf("right side token count %d incompatible with left side count %d", len(toFields), n))
	}

	// Final validation: lengths match
	if len(fromTape) != len(toTape) || len(toTape) != len(headMoves)-1 {
		panic(fmt.Sprintf("internal mismatch: from=%d to=%d moves=%d", len(fromTape), len(toTape), len(headMoves)))
	}

	return &Instruction[IF, OF, F]{
		FromState:     fromState,
		InputTape:     inputTape,
		FromTape:      fromTape,
		ToState:       toState,
		ToTape:        toTape,
		OutputTape:    outputTape,
		HeadMoves:     headMoves,
		IsTerminating: false,
	}
}
