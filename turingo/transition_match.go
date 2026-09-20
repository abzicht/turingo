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

type TransitionMatchScore int32

/*
 * TransitionMatch indicates, if a given transition matches the current Turing
 * machine configuration. The score is a heuristic that expresses "how much"
 * the transition matches. The score should be treated as the sum of tapes that
 * must match for the given transitions.
 */
type TransitionMatch struct {
	Matches bool
	Score   TransitionMatchScore
}

func NewTransitionMatch(score TransitionMatchScore) *TransitionMatch {
	t := new(TransitionMatch)
	t.Matches = true
	t.Score = score
	return t
}

func NewTransitionMismatch() *TransitionMatch {
	t := new(TransitionMatch)
	t.Matches = false
	t.Score = 0
	return t
}

func (t *TransitionMatch) BetterThan(t2 *TransitionMatch) bool {
	if !t.Matches && !t2.Matches {
		return false
	}
	if !t2.Matches {
		return true
	}
	if !t.Matches {
		return false
	}
	return t.Score > t2.Score
}
