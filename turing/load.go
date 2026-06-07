package turing

import (
	"fmt"
	"iter"
	"maps"
	"strings"
)

const (
	SYM_INITIALSTATE   = TuringStateID("main")
	SYM_COMMENT_PREFIX = "#"
)

func ParseProgram[IF, OF, F CellValue](instructionLines []string, parseValIF ValParserFn[IF], parseValOF ValParserFn[OF], parseValF ValParserFn[F]) *TuringMachine[IF, OF, F] {
	instructions := make([]*Instruction[IF, OF, F], 0)
	for _, instructionLine := range instructionLines {
		{
			fields := strings.Fields(instructionLine)
			if 0 < len(fields) {
				if strings.HasPrefix(fields[0], SYM_COMMENT_PREFIX) {
					// Line starts with comment prefix. It is being ignored
					continue
				}
			} else {
				// Empty line
				continue
			}
		}
		instructions = append(instructions, ParseInstruction[IF, OF, F](instructionLine, parseValIF, parseValOF, parseValF))
	}
	k, initialState, _ := LoadStates(instructions)
	if nil == initialState {
		panic(fmt.Sprintf("Instruction set is missing the entrypoint (missing state '%s')", SYM_INITIALSTATE))
	}
	return NewTuringMachineMap[IF, OF, F](k).SetState(initialState)
	//return NewTuringMachineLlist[IF, OF, F](k).SetState(initialState)
}

// Load states from a set of instructions. Returns a list of states and the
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
		} else {
			if uint(len(instruction.FromTape)) != k {
				panic(fmt.Sprintf("Instructions use mismatching number of tapes. Found %d and %d", k, len(instruction.FromTape)))
			}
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
