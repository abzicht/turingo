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
	"iter"
	"maps"
	"os"
	"strings"

	"github.com/abzicht/llog"
)

const (
	SYM_INITIALSTATE   = TuringStateID("main")
	SYM_COMMENT_PREFIX = "#"
	SYM_INCLUDE        = "include"
	SYM_DEFINE         = "define"
	SYM_UNDEF          = "undef"
)

type ParseContext struct {
	includeFilesMap map[string]bool
	preprocessor    *Preprocessor
}

func NewParseContext() *ParseContext {
	parseCtx := new(ParseContext)
	parseCtx.includeFilesMap = make(map[string]bool, 0)
	parseCtx.preprocessor = NewPreprocessor()
	return parseCtx
}

// Return the list of lines of a given file
func readFile(path string) []string {
	var lines []string
	f, err := os.Open(path)
	if err != nil {
		llog.Panicf("Failed to read file \"%s\": %s", path, err)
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
func LoadTuringProgram[F CellValue](filePath string, parseValF ValParserFn[F]) *TuringMachine[F] {
	parseCtx := NewParseContext()
	parseCtx.includeFilesMap[filePath] = true
	instructions := ParseInstructions[F](readFile(filePath), parseCtx, parseValF)
	initialState, _ := LoadStates(instructions)
	if nil == initialState {
		llog.Panicf("Instruction set is missing the entrypoint (missing state '%s')", SYM_INITIALSTATE)
	}
	return NewTuringMachineLList[F]().SetState(initialState)
}

// Parse instructions (states, state transitions, include statements, comments,
// etc.).
// Calls itself recursively in the case of include instructions. That's
// intended.
func ParseInstructions[F CellValue](instructionLines []string, parseCtx *ParseContext, parseValF ValParserFn[F]) (instructions []*Instruction[F]) {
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
		if strings.HasPrefix(fields[0], SYM_DEFINE) {
			// Parse a macro
			parseCtx.preprocessor.Define(instructionLine)
			continue
		}
		if strings.HasPrefix(fields[0], SYM_UNDEF) {
			// Remove a macro from current context
			if len(fields) < 2 {
				llog.Panicf("Malformed undef statement '%s': missing parameter", instructionLine)
			}
			parseCtx.preprocessor.Undef(fields[1])
			continue
		}
		if strings.HasPrefix(fields[0], SYM_INCLUDE) {
			// Line starts with include. Let's add the included file's
			// code, but only if it has not been included before.
			if 2 != len(fields) {
				llog.Panicf("Malformed filepath in include statement '%s'", instructionLine)
			}
			filePath := fields[1]
			if _, ok := parseCtx.includeFilesMap[filePath]; ok {
				llog.Warnf("Detected include-loop (%s).\n", filePath)
				continue
			}
			// Register new include file
			parseCtx.includeFilesMap[filePath] = true
			instructions = append(instructions, ParseInstructions[F](readFile(filePath), parseCtx, parseValF)...)
			continue
		}
		{
			expandedLine, didExpansion := parseCtx.preprocessor.Expand(instructionLine)
			if didExpansion {
				llog.Debugf("Preprocessor: expanded instruction '%s' to '%s'\n", instructionLine, expandedLine)
				instructionLine = expandedLine
			}
			// Line must be a state / state transition
			instructions = append(instructions, ParseInstruction[F](instructionLine, parseValF))
			continue
		}
	}
	return instructions
}

// Load states (and state transitions) from a set of instructions. Returns a list of states and the
// initialState, if there is a state with ID SYM_INITIALSTATE.
func LoadStates[F CellValue](instructions []*Instruction[F]) (initialState *TuringState[F], allStates iter.Seq[*TuringState[F]]) {
	states := make(map[TuringStateID]*TuringState[F], 0)
	initialState = nil
	// Load all states into the map
	for _, instruction := range instructions {
		state, ok := states[instruction.FromState]
		if ok {
			// State already exists, so nothing else is TBD
			continue
		}
		state = NewTuringState[F](instruction.FromState)
		if SYM_INITIALSTATE.Equals(instruction.FromState) {
			initialState = state
		}
		if instruction.IsTerminating {
			state.isTerminatingState = true
		}
		states[instruction.FromState] = state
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
