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
	NAME_MAINFILE   = "main.tm"
	defaultMaxSteps = 100_000
)

type result struct {
	Status string         `json:"status"`
	Steps  uint64         `json:"steps"`
	State  string         `json:"state,omitempty"`
	Error  string         `json:"error,omitempty"`
	Tapes  []TapeSnapshot `json:"tapes,omitempty"`
}

func run(files js.Value, mainFile string, input string, maxSteps int) (out result) {
	defer func() {
		if recovered := recover(); recovered != nil {
			out = result{Status: "error", Error: fmt.Sprint(recovered)}
		}
	}()

	parserFileReader := turingo_plugins.NewFileReaderWeb()
	fileNames := js.Global().Get("Object").Call("keys", files)
	if fileNames.Length() == 0 {
		return result{Status: "error", Error: "Add at least one program file."}
	}
	for index := 0; index < fileNames.Length(); index++ {
		name := fileNames.Index(index).String()
		parserFileReader.SetFile(name, files.Get(name).String())
	}
	if mainFile == "" {
		mainFile = NAME_MAINFILE
	}
	parser := turingo.NewParser[turingo.CellValueString](turingo.ParseCellValueString, parserFileReader)
	program := parser.ParseFile(mainFile)
	if _, ok := program.GetInitialState(); !ok {
		return result{Status: "error", Error: "The program needs a main state."}
	}
	machine := turingo.NewTuringMachineLList[turingo.CellValueString]().LoadProgram(program)
	for _, value := range strings.Fields(input) {
		machine.WriteInput(turingo.ParseCellValueString(value))
	}
	if maxSteps < 1 {
		maxSteps = defaultMaxSteps
	}

	for steps := 0; steps < maxSteps; steps++ {
		_, terminated, illegal := machine.ClockCycle()
		if terminated {
			return result{Status: "terminated", Steps: uint64(steps), State: string(machine.GetState().ID()), Tapes: TapeSnapshotCreate(machine)}
		}
		if illegal {
			return result{Status: "illegal-state", Steps: uint64(steps), State: string(machine.GetState().ID()), Error: "No transition matches the current tapes.", Tapes: TapeSnapshotCreate(machine)}
		}
		if machine.GetState().IsTerminating() {
			return result{Status: "terminated", Steps: uint64(steps + 1), State: string(machine.GetState().ID()), Tapes: TapeSnapshotCreate(machine)}
		}
	}
	return result{Status: "step-limit", Steps: uint64(maxSteps), State: string(machine.GetState().ID()), Error: "Step limit reached.", Tapes: TapeSnapshotCreate(machine)}
}

// Function that is to be registered in global JavaScript.
func TuringoRun(_ js.Value, args []js.Value) any {
	if len(args) == 0 {
		return `{"status":"error","error":"Missing program files."}`
	}
	entrypointFile, input, maxSteps := NAME_MAINFILE, "", defaultMaxSteps
	if len(args) > 1 {
		entrypointFile = args[1].String()
	}
	if len(args) > 2 {
		input = args[2].String()
	}
	if len(args) > 3 {
		maxSteps = args[3].Int()
	}
	payload, err := json.Marshal(run(args[0], entrypointFile, input, maxSteps))
	if err != nil {
		return `{"status":"error","error":"Failed to encode result."}`
	}
	return string(payload)
}
