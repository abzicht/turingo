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

package wasm

import (
	"encoding/json"
	"fmt"
	"strings"
	"syscall/js"

	"github.com/abzicht/turingo/turingo"
	"github.com/abzicht/turingo/turingo_plugins"
)

const (
	NAME_MAINFILE     = "main.tm"
	DEFAULT_MAX_STEPS = 100_000
)

type JsonStatus string

const (
	S_SUCCESS          = JsonStatus("success")
	S_ERROR            = JsonStatus("error")
	S_STEP_LIMIT       = JsonStatus("step-limit")
	S_TM_TERMINATED    = JsonStatus("terminated")
	S_TM_ILLEGAL_STATE = JsonStatus("illegal-state")
)

type graphResult struct {
	Graph     *ProgramGraph             `json:"graph,omitempty"`
	Namespace turingo_plugins.Namespace `json:"namespace,omitempty"`
}

type result struct {
	Status      JsonStatus     `json:"status"`
	Steps       uint64         `json:"steps"`
	State       string         `json:"state,omitempty"`
	Error       string         `json:"error,omitempty"`
	Tapes       []TapeSnapshot `json:"tapes,omitempty"`
	Transition  string         `json:"transition,omitempty"`
	GraphResult graphResult    `json:"graphresult,omitempty"`
}

type TuringMachineID string
type TuringMachineManager[F turingo.CellValue] map[TuringMachineID]*turingo.TuringMachine[F]

var turingMachines TuringMachineManager[turingo.CellValueString]

// Compile and register a turing machine. Machine is named after mainFile which
// is also the file that must hold the machine's entrypoint.
func compile(files js.Value, mainFile string, includeDirs []string) (out result) {
	defer func() {
		if recovered := recover(); recovered != nil {
			out = result{Status: S_ERROR, Error: fmt.Sprint(recovered)}
		}
	}()

	if nil == turingMachines {
		turingMachines = make(TuringMachineManager[turingo.CellValueString], 1)
	}

	parserFileReader := turingo_plugins.NewFileReaderWeb()
	fileNames := js.Global().Get("Object").Call("keys", files)
	if fileNames.Length() == 0 {
		return result{Status: S_ERROR, Error: "Add at least one program file."}
	}
	for index := 0; index < fileNames.Length(); index++ {
		name := fileNames.Index(index).String()
		parserFileReader.SetFile(name, files.Get(name).String())
	}
	if mainFile == "" {
		mainFile = NAME_MAINFILE
	}
	parser := turingo.NewParser[turingo.CellValueString](turingo.ParseCellValueString, parserFileReader).WithIncludeDir(includeDirs...)
	program := parser.ParseFile(mainFile)
	if _, ok := program.GetInitialState(); !ok {
		return result{Status: S_ERROR, Error: "The program needs a main state."}
	}
	turingMachines[TuringMachineID(mainFile)] = turingo.NewTuringMachineLList[turingo.CellValueString]().LoadProgram(program)
	return result{
		Status: S_SUCCESS,
		GraphResult: graphResult{
			Graph: NewProgramGraph(program),
		},
		Error: "Compiled Turing machine",
	}
}

func run(machineName TuringMachineID, input string, maxSteps uint64) (out result) {
	defer func() {
		if recovered := recover(); recovered != nil {
			out = result{Status: S_ERROR, Error: fmt.Sprint(recovered)}
		}
	}()

	machine, ok := turingMachines[machineName]
	if !ok {
		return result{Status: S_ERROR, Error: fmt.Sprintf("Could not find turing machine with ID \"%s\"", machineName)}
	}
	// Write new stuff to input tape
	for _, value := range strings.Fields(input) {
		machine.WriteInput(turingo.ParseCellValueString(value))
	}
	var transition_string string = ""
	steps := uint64(0)
	for {
		if (maxSteps > 0) && (steps >= maxSteps) {
			break
		}
		steps++
		_, transition, terminated, illegal := machine.ClockCycle()
		if transition != nil {
			transition_string = transition.String()
		}
		if terminated {
			return result{
				Status: S_TM_TERMINATED,
				Error:  "Turing machine terminated",
				Steps:  machine.StepCounter,
				State:  string(machine.GetState().ID()),
				Tapes:  TapeSnapshotCreate(machine),
				GraphResult: graphResult{
					Namespace: turingo_plugins.NamespaceForStateID(machine.GetState().ID()),
				},
			}
		}
		if illegal {
			return result{
				Status: S_TM_ILLEGAL_STATE,
				Steps:  machine.StepCounter,
				State:  string(machine.GetState().ID()),
				Error:  "No transition matches the current tapes.",
				Tapes:  TapeSnapshotCreate(machine),
				GraphResult: graphResult{
					Namespace: turingo_plugins.NamespaceForStateID(machine.GetState().ID()),
				},
			}
		}
	}
	stepErrorMsg := "Step limit reached."
	status := S_STEP_LIMIT
	if 1 == maxSteps {
		status = S_SUCCESS
		stepErrorMsg = ""
	}
	return result{
		Status:     status,
		Transition: transition_string,
		Steps:      machine.StepCounter,
		State:      string(machine.GetState().ID()),
		Error:      stepErrorMsg,
		Tapes:      TapeSnapshotCreate(machine),
		GraphResult: graphResult{
			Namespace: turingo_plugins.NamespaceForStateID(machine.GetState().ID()),
		},
	}
}

// Functions that are to be registered in global JavaScript { { {
func TuringoRun(_ js.Value, args []js.Value) any {
	machineName, input, maxSteps := TuringMachineID(""), "", DEFAULT_MAX_STEPS
	if len(args) > 0 {
		machineName = TuringMachineID(args[0].String())
	}
	if len(args) > 1 {
		input = args[1].String()
	}
	if len(args) > 2 {
		maxSteps = args[2].Int()
	}
	payload, err := json.Marshal(run(machineName, input, uint64(maxSteps)))
	if err != nil {
		return fmt.Sprintf(`{"status":"%s","error":"Failed to encode result."}`, S_ERROR)
	}
	return string(payload)
}

// Function that is to be registered in global JavaScript.
func TuringoCompile(_ js.Value, args []js.Value) any {
	if len(args) == 0 {
		return fmt.Sprintf(`{"status":"%s","error":"Missing program files."}`, S_ERROR)
	}
	entrypointFile := NAME_MAINFILE
	if len(args) > 1 {
		entrypointFile = args[1].String()
	}
	includeDirs := make([]string, 0)
	if len(args) > 2 && args[2].Truthy() {
		includeDirValue := args[2]
		for index := 0; index < includeDirValue.Length(); index++ {
			includeDirs = append(includeDirs, includeDirValue.Index(index).String())
		}
	}
	payload, err := json.Marshal(compile(args[0], entrypointFile, includeDirs))
	if err != nil {
		return fmt.Sprintf(`{"status":"%s","error":"Failed to encode result."}`, S_ERROR)
	}
	return string(payload)
}

// } } }
