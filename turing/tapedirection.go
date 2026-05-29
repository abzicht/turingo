package turing

import "fmt"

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
	panic(fmt.Sprintf("invalid tape direction: '%q'", tok))
}
