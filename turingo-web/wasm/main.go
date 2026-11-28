//go:build js && wasm

// Turingo Web exposes the Go simulator to the browser through WebAssembly.
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"syscall/js"

	"github.com/abzicht/turingo/turingo"
	"github.com/abzicht/turingo/turingo_plugins"
)

const (
	NAME_MAINFILE   = "main.tm"
	defaultMaxSteps = 100_000
)

type tapeSnapshot struct {
	Name  string   `json:"name"`
	Head  int64    `json:"head"`
	Start int64    `json:"start"`
	Cells []string `json:"cells"`
}

type result struct {
	Status string         `json:"status"`
	Steps  uint64         `json:"steps"`
	State  string         `json:"state,omitempty"`
	Error  string         `json:"error,omitempty"`
	Tapes  []tapeSnapshot `json:"tapes,omitempty"`
}

func snapshot(machine *turingo.TuringMachine[turingo.CellValueString]) []tapeSnapshot {
	names := make([]string, 0, len(machine.GetTapes()))
	for id := range machine.GetTapes() {
		names = append(names, string(id))
	}
	sort.Strings(names)

	tapes := make([]tapeSnapshot, 0, len(names))
	for _, name := range names {
		tape := machine.GetTape(turingo.TapeID(name))
		start, end := tape.Min(), tape.Max()
		cells := make([]string, 0, end-start+1)
		for i := start; i <= end; i++ {
			cells = append(cells, tape.ReadAt(i).String())
		}
		tapes = append(tapes, tapeSnapshot{
			Name: name, Head: int64(tape.Head()), Start: int64(start), Cells: cells,
		})
	}
	return tapes
}

func run(source string, input string, maxSteps int) (out result) {
	defer func() {
		if recovered := recover(); recovered != nil {
			out = result{Status: "error", Error: fmt.Sprint(recovered)}
		}
	}()

	parserFileReader := turingo_plugins.NewFileReaderWeb()
	parserFileReader.SetFile(NAME_MAINFILE, source)
	parser := turingo.NewParser[turingo.CellValueString](turingo.ParseCellValueString, parserFileReader)
	program := parser.ParseFile(NAME_MAINFILE)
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
			return result{Status: "terminated", Steps: uint64(steps), State: string(machine.GetState().ID()), Tapes: snapshot(machine)}
		}
		if illegal {
			return result{Status: "illegal-state", Steps: uint64(steps), State: string(machine.GetState().ID()), Error: "No transition matches the current tapes.", Tapes: snapshot(machine)}
		}
		if machine.GetState().IsTerminating() {
			return result{Status: "terminated", Steps: uint64(steps + 1), State: string(machine.GetState().ID()), Tapes: snapshot(machine)}
		}
	}
	return result{Status: "step-limit", Steps: uint64(maxSteps), State: string(machine.GetState().ID()), Error: "Step limit reached.", Tapes: snapshot(machine)}
}

func main() {
	js.Global().Set("turingoRun", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 {
			return `{"status":"error","error":"Missing program source."}`
		}
		input, maxSteps := "", defaultMaxSteps
		if len(args) > 1 {
			input = args[1].String()
		}
		if len(args) > 2 {
			maxSteps = args[2].Int()
		}
		payload, err := json.Marshal(run(args[0].String(), input, maxSteps))
		if err != nil {
			return `{"status":"error","error":"Failed to encode result."}`
		}
		return string(payload)
	}))
	js.Global().Call("turingoReady")
	select {}
}
