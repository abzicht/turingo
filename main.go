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

package main

import (
	"flag"
	"os"
	"strings"
	"time"

	"github.com/abzicht/llog"
	"github.com/abzicht/turingo/term"
	"github.com/abzicht/turingo/turing"
)

type Clargs struct {
	programPath string
	inputTape   string
	timeout     time.Duration
	maxSteps    int64
	noUI        bool
}

func (clargs *Clargs) parseArgs() {
	programPath := flag.String("program", "", "Path to a Turing Machine program")
	inputTape := flag.String("input", "", "Space-separated list of values on the input tape")
	timeout := flag.Duration("perf-timeout", -1, "Run for given duration. After timeout, print statistics and open Turing Machine Viewer. Valid time units are ns, us, ms, s, m, h.")
	maxSteps := flag.Int64("perf-max-steps", -1, "Run for the given number of steps. Thereafter, print statistics and open Turing Machine Viewer.")
	noUI := flag.Bool("no-ui", false, "Disable the UI.")
	logLevel := flag.String("log-level", llog.LSymInfo, "Log level (fatal, panic, error, warn, info (default), debug).")

	flag.Parse()
	clargs.programPath = *programPath
	clargs.inputTape = *inputTape
	clargs.timeout = *timeout
	clargs.maxSteps = *maxSteps
	clargs.noUI = *noUI
	llog.SetLevelStr(*logLevel)
}

func main_sub(clargs *Clargs) {
	// Parse program
	turingProgram := turing.NewParser[turing.CellValueString](turing.ParseCellValueString).ParseFile(clargs.programPath)
	if _, ok := turingProgram.GetInitialState(); !ok {
		llog.Panicf("Instruction set is missing the entrypoint (missing state '%s')", turing.SYM_INITIALSTATE)
	}
	// Create turing machine with entrypoint state.
	tm := turing.NewTuringMachineLList[turing.CellValueString]().LoadProgram(turingProgram)
	// Fill input tape with values provided by user
	for _, inputValue := range strings.Fields(clargs.inputTape) {
		tm.WriteInput(turing.ParseCellValueString(inputValue))
	}

	if clargs.timeout > 0 || clargs.maxSteps > 0 {
		// Choose performance test
		p := turing.NewPerformanceConfig().WithTimeout(clargs.timeout).WithMaxSteps(clargs.maxSteps)
		results := turing.RunPerformanceTest[turing.CellValueString](tm, p)
		llog.Infof("Perf. Results: %s\n", results.String())
	}
	if clargs.noUI {
		// Use no UI
		_, terminated, illegalState := tm.Run()
		if illegalState {
			llog.Error("Turing machine reached illegal state.\n")
			os.Exit(1)
		}
		if terminated {
			llog.Info("Turing machine terminated.\n")
		}
	} else {
		// Use term
		term.TermRunTuringMachine(tm, 5, turing.ParseCellValueString)
	}
	//tm = tm.WithStateLogger(turing.NewFileStateLogger[turing.CellValueString,
	//turing.CellValueString, turing.CellValueString](os.Stdout))
	//tm.Output.WithLogger(turing.NewFileWriteLogger[turing.CellValueString](os.Stdout))
	//tm.Working[0].WithLogger(turing.NewFileWriteLogger[turing.CellValueString](os.Stdout))
	llog.Infof("Output Tape: %s\n", tm.GetOutputTape().String())
}

func main_error_handle() {
	r := recover()
	if nil != r {
		llog.Fatalf("%s\n", r)
	}
}

func main() {
	defer main_error_handle()
	var clargs Clargs
	clargs.parseArgs()
	llog.SetPrefix("Turingo ")
	if "" == clargs.programPath {
		flag.PrintDefaults()
		return
	}

	main_sub(&clargs)
}
