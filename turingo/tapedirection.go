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

import "github.com/abzicht/llog"

type TapeDirection int

const (
	TapeMoveLeft  TapeDirection = -1
	TapeMoveNone  TapeDirection = 0
	TapeMoveRight TapeDirection = 1
)

func (t TapeDirection) String() string {
	switch t {
	case TapeMoveLeft:
		return "L"
	case TapeMoveRight:
		return "R"
	default:
		return "N"
	}
}

func ParseTapeDirection(tok string) TapeDirection {
	switch tok {
	case "l":
		fallthrough
	case "L":
		return TapeMoveLeft
	case "r":
		fallthrough
	case "R":
		return TapeMoveRight
	case "0":
		fallthrough
	case "n":
		fallthrough
	case "N":
		return TapeMoveNone
	}
	llog.Panicf("invalid tape direction: '%q'", tok)
	panic("Should not be reached")
}
