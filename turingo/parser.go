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
	"bufio"
	"io"
	"strings"
	"unicode"

	"github.com/abzicht/llog"
)

const (
	SYM_INITIALSTATE         = TuringStateID("main")
	SYM_COMMENT_LINE_PREFIX  = "//"
	SYM_COMMENT_BLOCK_PREFIX = "/*"
	SYM_COMMENT_BLOCK_SUFFIX = "*/"
	SYM_INCLUDE              = "include"
	SYM_DEFINE               = "define"
	SYM_UNDEF                = "undef"
)

// File reading { { {
// ParserFileReader abstracts the reading of files.
// Required for systems that do not read files from OS.
type ParserFileReader interface {
	Open(string) (io.Reader, error)
	Close(io.Reader) error
	// Search includeDirs for a given file and return the joined path
	FindIncludeFile(filePath string, includeDirectories ...string) string
}

// } } }

type ParserLogger[F CellValue] interface {
	LogLine(string)
	LogExpandedLine(string)
	LogInstruction(string)
	LogTapeInit(string)
}

// Parser { { {
type Parser[F CellValue] struct {
	includeFilesMap map[string]bool
	includeDirs     []string // The directories to search in
	preprocessor    *Preprocessor
	parseValF       ValParserFn[F]
	fileReader      ParserFileReader
	logger          ParserLogger[F]
}

func NewParser[F CellValue](parseValF ValParserFn[F], fileReader ParserFileReader) *Parser[F] {
	p := new(Parser[F])
	p.includeFilesMap = make(map[string]bool, 0)
	p.includeDirs = make([]string, 2)
	p.includeDirs[0] = ""   // Add empty string for searching absolute paths
	p.includeDirs[1] = "./" // Add current directory
	p.preprocessor = NewPreprocessor()
	p.fileReader = fileReader
	p.parseValF = parseValF
	return p
}

func (p *Parser[F]) WithExpandedLogger(logger ParserLogger[F]) *Parser[F] {
	p.logger = logger
	return p
}

func (p *Parser[F]) WithIncludeDir(includeDir ...string) *Parser[F] {
	p.includeDirs = append(p.includeDirs, includeDir...)
	return p
}

func (p *Parser[F]) ParseFile(filePath string) *TuringProgram[F] {
	f, err := p.fileReader.Open(filePath)
	if err != nil {
		llog.Panicf("Failed to read file \"%s\": %s", filePath, err)
	}
	defer p.fileReader.Close(f)
	scanner := bufio.NewScanner(f)
	p.includeFilesMap[filePath] = true
	return p.Parse(scanner)
}

func (p *Parser[F]) Parse(scanner *bufio.Scanner) *TuringProgram[F] {
	instructions, tapeInit := p.parseSub(scanner)
	tProg := NewTuringProgram[F]()
	return loadStates[F](tProg, instructions).WithTapeInit(tapeInit)
}

// Parse instructions (states, state transitions, include statements, comments,
// etc.).
// Calls itself recursively in the case of include instructions. That's
// intended.
func (p *Parser[F]) parseSub(scanner *bufio.Scanner) (instructions []*Instruction[F], tapeInit *TapeInit[F]) {
	tapeInit = NewTapeInit[F]()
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
		if nil != p.logger {
			p.logger.LogLine(line)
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
		{
			// Before any parsing is done, expand the current line.
			expandedLine, didExpansion := p.preprocessor.Expand(line)
			if didExpansion {
				// Line could be expanded. Then parse the expansion instead of
				// current "line".
				// Yes, this means that one can define a macro within another
				// macro. Ain't that scary?
				llog.Debugf("Preprocessor: Expanded '%s' to '%s'\n", line, expandedLine)
				expandedScanner := bufio.NewScanner(strings.NewReader(expandedLine))
				expandedInstructions, expandedTapeInits := p.parseSub(expandedScanner)
				tapeInit.Join(expandedTapeInits)
				instructions = append(instructions, expandedInstructions...)
				continue
			}
		}
		if nil != p.logger {
			p.logger.LogExpandedLine(line)
		}
		if strings.HasPrefix(fields[0], SYM_INCLUDE) {
			// Line starts with include. Let's add the included file's
			// code, but only if it has not been included before.
			if 2 != len(fields) {
				llog.Panicf("Malformed filepath in include statement '%s'", line)
			}
			filePath := fields[1]
			joinedFilePath := p.fileReader.FindIncludeFile(filePath, p.includeDirs...)
			llog.Debugf("Preprocessor: Parsing '%s'. Including file '%s'\n", line, filePath)
			if _, ok := p.includeFilesMap[filePath]; ok {
				llog.Warnf("Detected include-loop (%s).\n", filePath)
				continue
			}
			f, err := p.fileReader.Open(joinedFilePath)
			if err != nil {
				llog.Panicf("Failed to read file \"%s\": %s", filePath, err)
			}
			defer p.fileReader.Close(f)
			scannerIncludeFile := bufio.NewScanner(f)
			// Register new include file
			p.includeFilesMap[filePath] = true
			// And add its instructions
			includeInstructions, includeTapeInits := p.parseSub(scannerIncludeFile)
			instructions = append(instructions, includeInstructions...)
			tapeInit.Join(includeTapeInits)
			continue
		}
		{
			if IsTapeInit(line) {
				llog.Debugf("Preprocessor: Parsing tape initialization '%s'.\n", line)
				if nil != p.logger {
					p.logger.LogTapeInit(line)
				}
				tapeInit.Parse(line, p.parseValF)
			} else {
				llog.Debugf("Preprocessor: Parsing instruction '%s'.\n", line)
				// Line must be a state / state transition
				if nil != p.logger {
					p.logger.LogInstruction(line)
				}
				instructions = append(instructions, ParseInstruction[F](line, p.parseValF))
			}
			continue
		}
	}
	return instructions, tapeInit
}

// } } }

// Load states (and state transitions) from a set of instructions. Returns a
// TuringProgram that holds all states (and the initial state, if there is
// one).
func loadStates[F CellValue](tProg *TuringProgram[F], instructions []*Instruction[F]) *TuringProgram[F] {
	// Load all states into the map
	for _, instruction := range instructions {
		state, ok := tProg.GetState(instruction.FromState)
		if ok {
			// State already exists, so nothing else is TBD besides potentially adding the
			// info that it is a terminating state.
			if instruction.IsTerminating {
				state.isTerminatingState = true
			}
			continue
		}
		state = NewTuringState[F](instruction.FromState)
		state.isTerminatingState = instruction.IsTerminating
		if SYM_INITIALSTATE.Equals(instruction.FromState) {
			tProg.WithInitialState(state)
		} else {
			tProg.WithState(state)
		}
	}
	// Now that all states exist, create transitions that point to the existing
	// states
	for _, instruction := range instructions {
		if instruction.IsTerminating {
			continue
		}
		state, ok := tProg.GetState(instruction.FromState)
		if !ok {
			llog.Panicf("Failed to get state '%s' although it must have been registered before.", instruction.FromState)
		}
		state.AddTransition(instruction.ToStateTransition(tProg))
	}
	return tProg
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
	var isInBlockComment bool = false

	for {
		// Remove any block comment
		trimmed := strings.TrimFunc(line, unicode.IsSpace)
		trimmed, isInBlockComment = removeBlockComments(trimmed, isInBlockComment)
		if isInBlockComment {
			// Remove the continuation backslash.
			parts = append(parts, trimmed)

			if !scanner.Scan() {
				llog.Panic("unterminated multiline directive")
			}

			line = scanner.Text()
			continue
		}

		// Line suffix that starts with comment prefix is being ignored
		trimmed = strings.Split(trimmed, SYM_COMMENT_LINE_PREFIX)[0]
		if strings.HasSuffix(trimmed, `\`) {
			// Remove the continuation backslash.
			parts = append(parts, strings.TrimSuffix(trimmed, `\`))

			if !scanner.Scan() {
				llog.Panic("unterminated multiline directive")
			}

			line = scanner.Text()
			continue
		}

		parts = append(parts, trimmed)
		break
	}

	return strings.Join(parts, "\n"), false
}

// removeBlockComments removes non-nested block comments delimited by /* and */.
// An unterminated comment is removed through the end of the string.
func removeBlockComments(s string, isInComment bool) (string, bool) {
	var result strings.Builder
	result.Grow(len(s))

	for {
		if !isInComment {
			start := strings.Index(s, SYM_COMMENT_BLOCK_PREFIX)
			if start == -1 {
				result.WriteString(s)
				break
			}
			// Keep the text before the comment.
			result.WriteString(s[:start])
			// Remove everything through the closing delimiter.
			s = s[start+2:]
			isInComment = true
		}

		if isInComment {
			end := strings.Index(s, SYM_COMMENT_BLOCK_SUFFIX)
			if end == -1 {
				break
			}
			s = s[end+2:]
			isInComment = false
		}
	}

	return result.String(), isInComment
}
