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
	"bufio"
	"fmt"
	"iter"
	"maps"
	"os"
	"strings"
)

const (
	SYM_INITIALSTATE   = TuringStateID("main")
	SYM_COMMENT_PREFIX = "#"
	SYM_INCLUDE        = "include"
)

// Return the list of lines of a given file
func readFile(path string) []string {
	var lines []string
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

// Parse the instructions of a program file, prepare all Turing states and
// return a corresponding Turing machine. Requires program to define an
// entrypoint.
func LoadTuringProgram[IF, OF, F CellValue](filePath string, parseValIF ValParserFn[IF], parseValOF ValParserFn[OF], parseValF ValParserFn[F]) *TuringMachine[IF, OF, F] {
	includeFilesMap := make(map[string]bool, 0)
	instructions := ParseInstructions[IF, OF, F](readFile(filePath), includeFilesMap, parseValIF, parseValOF, parseValF)
	k, initialState, _ := LoadStates(instructions)
	if nil == initialState {
		panic(fmt.Sprintf("Instruction set is missing the entrypoint (missing state '%s')", SYM_INITIALSTATE))
	}
	//return NewTuringMachineMap[IF, OF, F](k).SetState(initialState)
	return NewTuringMachineLList[IF, OF, F](k).SetState(initialState)
}

// Parse instructions (states, state transitions, include statements, comments,
// etc.).
// Calls itself recursively in the case of include instructions. That's
// intended.
func ParseInstructions[IF, OF, F CellValue](instructionLines []string, includeFilesMap map[string]bool, parseValIF ValParserFn[IF], parseValOF ValParserFn[OF], parseValF ValParserFn[F]) (instructions []*Instruction[IF, OF, F]) {
	for _, instructionLine := range instructionLines {
		fields := strings.Fields(instructionLine)
		if 0 == len(fields) {
			// Empty line
			continue
		}
		if strings.HasPrefix(fields[0], SYM_COMMENT_PREFIX) {
			// Line starts with comment prefix. It is being ignored
			continue
		}
		if strings.HasPrefix(fields[0], SYM_INCLUDE) {
			// Line starts with include. Let's add the included file's
			// code, but only if it has not been included before.
			if 2 != len(fields) {
				panic(fmt.Sprintf("Malformed filepath in include statement '%s'", instructionLine))
			}
			filePath := fields[1]
			if _, ok := includeFilesMap[filePath]; ok {
				fmt.Printf("Detected include-loop (%s).\n", filePath)
				continue
			}
			// Register new include file
			includeFilesMap[filePath] = true
			instructions = append(instructions, ParseInstructions[IF, OF, F](readFile(filePath), includeFilesMap, parseValIF, parseValOF, parseValF)...)
			continue
		}
		{
			// Line must be a state / state transition
			instructions = append(instructions, ParseInstruction[IF, OF, F](instructionLine, parseValIF, parseValOF, parseValF))
			continue
		}
	}
	return instructions
}

// Load states (and state transitions) from a set of instructions. Returns a list of states and the
// initialState, if there is a state with ID SYM_INITIALSTATE.
// Determines the number of utilized tapes and returns it as value k
func LoadStates[IF, OF, F CellValue](instructions []*Instruction[IF, OF, F]) (k uint, initialState *TuringState[IF, OF, F], allStates iter.Seq[*TuringState[IF, OF, F]]) {
	states := make(map[TuringStateID]*TuringState[IF, OF, F], 0)
	initialState = nil
	k = 0
	// Load all states into the map
	for _, instruction := range instructions {
		_, ok := states[instruction.FromState]
		if instruction.IsTerminating {
			if !ok {
				// State doesn't exist
				states[instruction.FromState] = NewTuringTerminatingState[IF, OF, F](instruction.FromState)
			}
			// We are done
			continue
		}
		// Instruction is not terminating. Let's assert that K matches
		if 0 == k {
			if len(instruction.FromTape) > 0 {
				k = uint(len(instruction.FromTape))
				// from now on, all instructions must meet the value k
			} else {
				panic("Illegal number of tapes: Instruction uses zero working tapes")
			}
		} else if uint(len(instruction.FromTape)) != k {
			panic(fmt.Sprintf("Instructions use mismatching number of tapes. Found %d and %d", k, len(instruction.FromTape)))
		}
		// State already exists, so nothing else is TBD
		if ok {
			continue
		}
		states[instruction.FromState] = NewTuringState[IF, OF, F](instruction.FromState)
		if SYM_INITIALSTATE.Equals(instruction.FromState) {
			initialState = states[instruction.FromState]
		}
	}
	// Now that all states exist, create transitions that point to the existing
	// states
	for _, instruction := range instructions {
		if instruction.IsTerminating {
			continue
		}
		states[instruction.FromState].AddTransition(instruction.ToStateTransition(states))
	}
	allStates = maps.Values(states)
	return
}
