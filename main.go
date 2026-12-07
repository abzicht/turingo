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
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/abzicht/llog"
	"github.com/abzicht/turingo/term"
	"github.com/abzicht/turingo/turingo"
)

type Clargs struct {
	programPath    string
	preprocessOnly bool
	inputTape      string
	timeout        time.Duration
	maxSteps       int64
	noUI           bool
	includeDirs    []string
}

func (clargs *Clargs) parseArgs() {
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, "Turingo is both a language for defining Turing machines and a Turing machine simulator.\n")
		fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
		flag.PrintDefaults()
	}

	programPath := flag.String("program", "", "Path to a Turing machine program")
	inputTape := flag.String("input", "", "Space-separated list of values on the input tape")
	timeout := flag.Duration("perf-timeout", -1, "Run for given duration. After timeout, print statistics and open Turing Machine Viewer. Valid time units are ns, us, ms, s, m, h.")
	maxSteps := flag.Int64("perf-max-steps", -1, "Run for the given number of steps. Thereafter, print statistics and open Turing Machine Viewer.")
	noUI := flag.Bool("no-ui", false, "Disable the UI.")
	logLevel := flag.String("log-level", llog.LSymInfo, "Log level (fatal, panic, error, warn, info (default), debug).")
	preprocessOnly := flag.Bool("preprocess-only", false, "Print the preprocessed program instead of running it.")
	flag.Func("I", "Add path to the list of directories to be searched for included files during preprocessing.", func(path string) error {
		clargs.includeDirs = append(clargs.includeDirs, path)
		return nil
	})

	clargs.includeDirs = make([]string, 0)
	flag.Parse()
	clargs.programPath = *programPath
	clargs.inputTape = *inputTape
	clargs.timeout = *timeout
	clargs.maxSteps = *maxSteps
	clargs.noUI = *noUI
	clargs.preprocessOnly = *preprocessOnly
	llog.SetLevelStr(*logLevel)

}

// preprocLogger is used for command-line-option preprocess-only
type preprocLogger struct{}

func (p *preprocLogger) LogLine(line string)         {}
func (p *preprocLogger) LogExpandedLine(line string) {}
func (p *preprocLogger) LogInstruction(line string) {
	// Do not use llog, as output should be machine-readable
	fmt.Printf("%s\n", strings.TrimSpace(line))
}
func (p *preprocLogger) LogTapeInit(line string) {
	// Do not use llog, as output should be machine-readable
	fmt.Printf("%s\n", strings.TrimSpace(line))
}

func main_sub(clargs *Clargs) {
	// Parse program
	fileReader := turingo.NewFileReaderOs() // Program files are read from OS
	parser := turingo.NewParser[turingo.CellValueString](turingo.ParseCellValueString, fileReader).WithIncludeDir(clargs.includeDirs...)
	if clargs.preprocessOnly {
		parser.WithExpandedLogger(&preprocLogger{})
	}
	turingProgram := parser.ParseFile(clargs.programPath)
	if clargs.preprocessOnly {
		return
	}
	if _, ok := turingProgram.GetInitialState(); !ok {
		llog.Panicf("Instruction set is missing the entrypoint (missing state '%s')", turingo.SYM_INITIALSTATE)
	}
	// Create turing machine with entrypoint state.
	tm := turingo.NewTuringMachineLList[turingo.CellValueString]().LoadProgram(turingProgram)
	// Fill input tape with values provided by user
	for _, inputValue := range strings.Fields(clargs.inputTape) {
		tm.WriteInput(turingo.ParseCellValueString(inputValue))
	}

	if clargs.timeout > 0 || clargs.maxSteps > 0 {
		// Choose performance test
		p := turingo.NewPerformanceConfig().WithTimeout(clargs.timeout).WithMaxSteps(clargs.maxSteps)
		results := turingo.RunPerformanceTest[turingo.CellValueString](tm, p)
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
		term.TermRunTuringMachine(tm, 5, turingo.ParseCellValueString)
	}
	//tm = tm.WithStateLogger(turingo.NewFileStateLogger[turingo.CellValueString,
	//turingo.CellValueString, turingo.CellValueString](os.Stdout))
	//tm.Output.WithLogger(turingo.NewFileWriteLogger[turingo.CellValueString](os.Stdout))
	//tm.Working[0].WithLogger(turingo.NewFileWriteLogger[turingo.CellValueString](os.Stdout))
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
