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

const (
	SYM_INSTRUCTION_TAPE_SEP string = ":"
)

type ValParserFn[F CellValue] func(string) F

type Instruction[F CellValue] struct {
	FromState     TuringStateID                 // e.g., "state1"
	FromTape      map[TapeID]*CellTransition[F] // existing tape values
	ToState       TuringStateID                 // e.g., "state2"
	ToTape        map[TapeID]*CellTransition[F] // new tape values
	TapeMoves     map[TapeID]TapeDirection      // tape move directions for input and working tapes
	IsTerminating bool                          // If true, no other values but FromState must be set
}

// Create a TuringStateTransition from the given instruction. Uses a provided
// state map to link the new transition with existing states
func (ins *Instruction[F]) ToStateTransition(states map[TuringStateID]*TuringState[F]) (transition *TuringStateTransition[F]) {
	resultState, ok := states[ins.ToState]
	if !ok {
		panic(fmt.Sprintf("Could not find transition result state '%s' for instruction of input state '%s'", ins.ToState, ins.FromState))
	}
	precondition := NewTuringTransitionPrecondition[F](ins.FromTape)
	result := NewTuringTransitionResult[F](ins.ToTape, ins.TapeMoves, resultState)
	return NewTuringStateTransition[F](precondition, result)
}

// ParseInstruction parses one instruction line.
// Example valid line:
// "STATE1 val0 # val2 _ -> STATE2 val0 val2 _ R R N _"
// "STATE1 in:# tapeA:1 -> STATE2 tapeA:0:R tapeB:1:N out:1"
func ParseInstruction[F CellValue](line string, parseValF ValParserFn[F]) *Instruction[F] {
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
			return &Instruction[F]{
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

	if len(leftToks) < 1 {
		panic(fmt.Sprintf("left side must contain at least a state name: '%s'", line))
	}
	if len(rightToks) < 1 {
		panic(fmt.Sprintf("right side must contain at least a state name: '%s'", line))
	}

	// Parse precondition
	fromState := TuringStateID(leftToks[0])
	fromTape := make(map[TapeID]*CellTransition[F], len(leftToks[1:]))
	for _, val := range leftToks[1:] {
		tapeToks := strings.Split(val, SYM_INSTRUCTION_TAPE_SEP)
		if len(tapeToks) != 2 {
			panic(fmt.Sprintf("tape instruction must contain exactly two fields separated by ':': '%s'", val))
		}
		fromTape[TapeID(tapeToks[0])] = CellTransitionParse[F](tapeToks[1], parseValF)
	}

	// Parse transition result
	toState := TuringStateID(rightToks[0])
	toTape := make(map[TapeID]*CellTransition[F], len(rightToks)-1)
	tapeMoves := make(map[TapeID]TapeDirection, len(rightToks)-1)

	for _, val := range rightToks[1:] {
		tapeToks := strings.Split(val, SYM_INSTRUCTION_TAPE_SEP)
		if len(tapeToks) < 2 {
			panic(fmt.Sprintf("tape instruction must contain exactly two or three fields separated by ':': '%s'", val))
		}
		if 0 == len(tapeToks[1]) {
			// Parsed, e.g., "tape::R", where the value portion (in-between
			// "::") is empty. Do not write empty string to tape!
		} else {
			toTape[TapeID(tapeToks[0])] = CellTransitionParse[F](tapeToks[1], parseValF)
		}
		if len(tapeToks) >= 3 {
			// Includes tape move instruction
			if SYM_OUTPUT_TAPE == TapeID(tapeToks[0]) {
				panic(fmt.Sprintf("tape instruction for output tape must not define tape move direction: '%s'", val))
			}
			tapeMoves[TapeID(tapeToks[0])] = ParseTapeDirection(tapeToks[2])
		}
	}

	return &Instruction[F]{
		FromState:     fromState,
		FromTape:      fromTape,
		ToState:       toState,
		ToTape:        toTape,
		TapeMoves:     tapeMoves,
		IsTerminating: false,
	}
}
