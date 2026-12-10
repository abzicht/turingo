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
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/abzicht/llog"
)

const (
	MaxExpandRecursion = 100
)

type Macro struct {
	Params []string
	Body   string
}

type Preprocessor struct {
	Macros map[string]Macro
}

var defineRE = regexp.MustCompile(
	`(?s)^define\s+([A-Za-z_][A-Za-z0-9_]*)(?:\(([^)]*)\))?\s+(.*)$`,
)

var identifierRE = regexp.MustCompile(`\b[A-Za-z_][A-Za-z0-9_]*\b`)

func NewPreprocessor() *Preprocessor {
	return &Preprocessor{
		Macros: make(map[string]Macro),
	}
}

func (p *Preprocessor) Define(line string) {
	matches := defineRE.FindStringSubmatch(strings.TrimSpace(line))
	if matches == nil {
		panic(fmt.Sprintf("Preprocessor: invalid definition: %q", line))
	}

	name := matches[1]
	paramText := strings.TrimSpace(matches[2])
	body := matches[3]

	var params []string

	if paramText != "" {
		for _, param := range strings.Split(paramText, ",") {
			param = strings.TrimSpace(param)

			if !isIdentifier(param) {
				panic(fmt.Sprintf("Preprocessor: invalid parameter: %q", param))
			}

			params = append(params, param)
		}
	}

	p.Macros[name] = Macro{
		Params: params,
		Body:   body,
	}
}

func (p *Preprocessor) Undef(name string) {
	name = strings.TrimSpace(name)

	if !isIdentifier(name) {
		panic(fmt.Sprintf("Preprocessor: invalid macro name %q", name))
	}

	delete(p.Macros, name)
}

// Expand the given input based on all macros registered in the preprocessor.
// Returns expanded string and bool that is true, iff any expansion actually
// happened.
func (p *Preprocessor) Expand(text string) (string, bool) {
	didExpand := false // tracks, if we did any expansion at all.
	recursionCount := 0
	for {
		changed := false
		if recursionCount >= MaxExpandRecursion {
			llog.Panicf("Preprocessor hit max. recursion limit for macro expansion (%d) while trying to expand text: %s", MaxExpandRecursion, text)
		}
		recursionCount++
		var result strings.Builder

		for i := 0; i < len(text); {
			if !isIdentifierStart(rune(text[i])) {
				result.WriteByte(text[i])
				i++
				continue
			}

			start := i
			i++

			for i < len(text) && isIdentifierPart(rune(text[i])) {
				i++
			}

			name := text[start:i]
			macro, exists := p.Macros[name]

			if !exists {
				result.WriteString(name)
				continue
			}

			// Function-like macro.
			if len(macro.Params) > 0 {
				j := i

				for j < len(text) && unicode.IsSpace(rune(text[j])) {
					j++
				}

				if j >= len(text) || text[j] != '(' {
					result.WriteString(name)
					continue
				}

				args, end := parseArguments(text, j)

				if len(args) != len(macro.Params) {
					panic(fmt.Sprintf(
						"Preprocessor: macro %s expects %d arguments, got %d",
						name,
						len(macro.Params),
						len(args),
					))
				}

				expandedBody := macro.Body

				for n, param := range macro.Params {
					expandedBody = replaceIdentifier(
						expandedBody,
						param,
						args[n],
					)
				}

				result.WriteString(expandedBody)
				i = end
				changed = true
				didExpand = true
				continue
			}

			// Object-like macro.
			result.WriteString(macro.Body)
			changed = true
			didExpand = true
		}

		text = result.String()

		if !changed {
			return text, didExpand
		}
	}
}

func parseArguments(text string, opening int) ([]string, int) {
	depth := 0
	start := opening + 1
	var args []string

	for i := opening; i < len(text); i++ {
		switch text[i] {
		case '(':
			depth++

		case ')':
			depth--

			if depth == 0 {
				args = append(args, strings.TrimSpace(text[start:i]))
				return args, i + 1
			}

		case ',':
			if depth == 1 {
				args = append(args, strings.TrimSpace(text[start:i]))
				start = i + 1
			}
		}
	}

	panic(fmt.Sprintf("Preprocessor: unterminated macro invocation"))
}

func replaceIdentifier(text, name, replacement string) string {
	return identifierRE.ReplaceAllStringFunc(text, func(token string) string {
		if token == name {
			return replacement
		}
		return token
	})
}

func isIdentifier(text string) bool {
	if text == "" {
		return false
	}

	for i, r := range text {
		if i == 0 {
			if !isIdentifierStart(r) {
				return false
			}
		} else if !isIdentifierPart(r) {
			return false
		}
	}

	return true
}

func isIdentifierStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentifierPart(r rune) bool {
	return isIdentifierStart(r) || unicode.IsDigit(r)
}
