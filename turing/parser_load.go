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
	"unicode"

	"github.com/abzicht/llog"
)

const (
	SYM_INITIALSTATE   = TuringStateID("main")
	SYM_COMMENT_PREFIX = "#"
	SYM_INCLUDE        = "include"
	SYM_DEFINE         = "define"
	SYM_UNDEF          = "undef"
)

type Parser[F CellValue] struct {
	includeFilesMap map[string]bool
	preprocessor    *Preprocessor
	parseValF       ValParserFn[F]
}

func NewParser[F CellValue](parseValF ValParserFn[F]) *Parser[F] {
	parseCtx := new(Parser[F])
	parseCtx.includeFilesMap = make(map[string]bool, 0)
	parseCtx.preprocessor = NewPreprocessor()
	parseCtx.parseValF = parseValF
	return parseCtx
}

func (p *Parser[F]) ParseFile(filePath string) (initialState *TuringState[F], allStates iter.Seq[*TuringState[F]]) {
	f, err := os.Open(filePath)
	if err != nil {
		llog.Panicf("Failed to read file \"%s\": %s", filePath, err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	p.includeFilesMap[filePath] = true
	return p.Parse(scanner)
}

func (p *Parser[F]) Parse(scanner *bufio.Scanner) (initialState *TuringState[F], allStates iter.Seq[*TuringState[F]]) {
	instructions := p.ParseInstructions(scanner)
	return p.LoadStates(instructions)
}

// Parse instructions (states, state transitions, include statements, comments,
// etc.).
// Calls itself recursively in the case of include instructions. That's
// intended.
func (p *Parser[F]) ParseInstructions(scanner *bufio.Scanner) (instructions []*Instruction[F]) {
	for {
		line, isEOF := readLogicalLine(scanner)
		if isEOF {
			break
		}
		fields := strings.Fields(line)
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
			p.preprocessor.Define(line)
			llog.Debugf("Preprocessor: Parsing '%s'. Defining macro.\n", line)
			continue
		}
		if strings.HasPrefix(fields[0], SYM_UNDEF) {
			// Remove a macro from current context
			if len(fields) < 2 {
				llog.Panicf("Malformed undef statement '%s': missing parameter", line)
			}
			llog.Debugf("Preprocessor: Parsing '%s'. Undefining macro '%s'\n", line, fields[1])
			p.preprocessor.Undef(fields[1])
			continue
		}
		if strings.HasPrefix(fields[0], SYM_INCLUDE) {
			// Line starts with include. Let's add the included file's
			// code, but only if it has not been included before.
			if 2 != len(fields) {
				llog.Panicf("Malformed filepath in include statement '%s'", line)
			}
			filePath := fields[1]
			llog.Debugf("Preprocessor: Parsing '%s'. Including file '%s'\n", line, filePath)
			if _, ok := p.includeFilesMap[filePath]; ok {
				llog.Warnf("Detected include-loop (%s).\n", filePath)
				continue
			}
			f, err := os.Open(filePath)
			if err != nil {
				llog.Panicf("Failed to read file \"%s\": %s", filePath, err)
			}
			defer f.Close()
			scannerIncludeFile := bufio.NewScanner(f)
			// Register new include file
			p.includeFilesMap[filePath] = true
			// And add its instructions
			instructions = append(instructions, p.ParseInstructions(scannerIncludeFile)...)
			continue
		}
		{
			llog.Debugf("Preprocessor: Parsing '%s'.\n", line)
			expandedLine, didExpansion := p.preprocessor.Expand(line)
			if didExpansion {
				llog.Debugf("Preprocessor: expanded instruction '%s' to '%s'\n", line, expandedLine)
				expandedScanner := bufio.NewScanner(strings.NewReader(expandedLine))
				instructions = append(instructions, p.ParseInstructions(expandedScanner)...)
			} else {
				// Line must be a state / state transition
				instructions = append(instructions, ParseInstruction[F](line, p.parseValF))
			}
			continue
		}
	}
	return instructions
}

// Load states (and state transitions) from a set of instructions. Returns a list of states and the
// initialState, if there is a state with ID SYM_INITIALSTATE.
func (p *Parser[F]) LoadStates(instructions []*Instruction[F]) (initialState *TuringState[F], allStates iter.Seq[*TuringState[F]]) {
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

// Join any line that ends with "\" with its succeeding one.
// Returns empty string AND true, iff scanner reached EOF
func readLogicalLine(scanner *bufio.Scanner) (string, bool) {
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			llog.Panic(err)
		}
		return "", true
	}

	line := scanner.Text()
	var parts []string

	for {
		trimmed := strings.TrimRightFunc(line, unicode.IsSpace)

		if strings.HasSuffix(trimmed, `\`) {
			// Remove the continuation backslash.
			parts = append(parts, strings.TrimSuffix(trimmed, `\`))

			if !scanner.Scan() {
				llog.Panic("unterminated multiline directive")
			}

			line = scanner.Text()
			continue
		}

		parts = append(parts, line)
		break
	}

	return strings.Join(parts, "\n"), false
}
