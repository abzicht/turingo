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

type TuringMachineID string
type TuringMachineManager[F turingo.CellValue] map[TuringMachineID]*turingo.TuringMachine[F]

type result struct {
	Status string         `json:"status"`
	Steps  uint64         `json:"steps"`
	State  string         `json:"state,omitempty"`
	Error  string         `json:"error,omitempty"`
	Tapes  []TapeSnapshot `json:"tapes,omitempty"`
}

var turingMachines TuringMachineManager[turingo.CellValueString]

func compile(files js.Value, mainFile string) (out result) {
	defer func() {
		if recovered := recover(); recovered != nil {
			out = result{Status: "error", Error: fmt.Sprint(recovered)}
		}
	}()

	if nil == turingMachines {
		turingMachines = make(TuringMachineManager[turingo.CellValueString], 1)
	}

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
	turingMachines["main-machine"] = turingo.NewTuringMachineLList[turingo.CellValueString]().LoadProgram(program)
	return result{Status: "compiled"}
}

func run(input string, maxSteps uint64) (out result) {
	defer func() {
		if recovered := recover(); recovered != nil {
			out = result{Status: "error", Error: fmt.Sprint(recovered)}
		}
	}()

	var turingMachineID TuringMachineID = "main-machine"
	machine, ok := turingMachines[turingMachineID]
	if !ok {
		return result{Status: "error", Error: fmt.Sprint("Could not find turing machine with ID \"%s\"", turingMachineID)}
	}
	// Write new stuff to input tape
	for _, value := range strings.Fields(input) {
		machine.WriteInput(turingo.ParseCellValueString(value))
	}
	if maxSteps < 1 {
		maxSteps = DEFAULT_MAX_STEPS
		// TODO: if zero, no maximum should be applied
	}

	for steps := uint64(0); steps < maxSteps; steps++ {
		_, terminated, illegal := machine.ClockCycle()
		if terminated {
			return result{Status: "terminated", Steps: machine.StepCounter, State: string(machine.GetState().ID()), Tapes: TapeSnapshotCreate(machine)}
		}
		if illegal {
			return result{Status: "illegal-state", Steps: machine.StepCounter, State: string(machine.GetState().ID()), Error: "No transition matches the current tapes.", Tapes: TapeSnapshotCreate(machine)}
		}
		if machine.GetState().IsTerminating() {
			return result{Status: "terminated", Steps: machine.StepCounter + 1, State: string(machine.GetState().ID()), Tapes: TapeSnapshotCreate(machine)}
		}
	}
	return result{Status: "step-limit", Steps: machine.StepCounter, State: string(machine.GetState().ID()), Error: "Step limit reached.", Tapes: TapeSnapshotCreate(machine)}
}

// Functions that are to be registered in global JavaScript { { {
func TuringoRun(_ js.Value, args []js.Value) any {
	input, maxSteps := "", DEFAULT_MAX_STEPS
	if len(args) > 0 {
		input = args[0].String()
	}
	if len(args) > 1 {
		maxSteps = args[1].Int()
	}
	payload, err := json.Marshal(run(input, uint64(maxSteps)))
	if err != nil {
		return `{"status":"error","error":"Failed to encode result."}`
	}
	return string(payload)
}

// Function that is to be registered in global JavaScript.
func TuringoCompile(_ js.Value, args []js.Value) any {
	if len(args) == 0 {
		return `{"status":"error","error":"Missing program files."}`
	}
	entrypointFile := NAME_MAINFILE
	if len(args) > 1 {
		entrypointFile = args[1].String()
	}
	payload, err := json.Marshal(compile(args[0], entrypointFile))
	if err != nil {
		return `{"status":"error","error":"Failed to encode result."}`
	}
	return string(payload)
}

// } } }
