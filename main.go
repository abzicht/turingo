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
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/abzicht/turingo/term"
	"github.com/abzicht/turingo/turing"
)

//func main() {
//tape := turing.NewTape[turing.CellValueInt32](0, turing.NewFMmap[turing.CellValueInt32]())
//llist := turing.NewFMllist[turing.CellValueInt32]()
//tape := turing.NewTape[turing.CellValueInt32](0, llist)
//tape.Read()
//tape.WriteValue(1)
//tape.Move(turing.TapeMoveLeft)
//}

func readFile(path string) []string {
	var lines []string
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

type Clargs struct {
	programPath string
	inputTape   string
	timeout     time.Duration
}

func (clargs *Clargs) parseArgs() {
	programPath := flag.String("program", "", "Path to a Turing Machine program")
	inputTape := flag.String("input", "", "Space-separated list of values on the input tape")
	timeout := flag.Duration("timeout", -1, "Run for given duration. After timeout, print statistics and open Turing Machine Viewer. Valid time units are ns, us, ms, s, m, h.")

	flag.Parse()
	clargs.programPath = *programPath
	clargs.inputTape = *inputTape
	clargs.timeout = *timeout
}

func main() {
	var clargs Clargs
	clargs.parseArgs()
	if "" == clargs.programPath {
		flag.PrintDefaults()
		return
	}
	lines := readFile(clargs.programPath)

	tm := turing.ParseProgram[turing.CellValueInt32, turing.CellValueInt32, turing.CellValueInt32](lines, turing.ParseCellValueInt32, turing.ParseCellValueInt32, turing.ParseCellValueInt32)
	for _, inputValue := range strings.Fields(clargs.inputTape) {
		tm.WriteInput(turing.ParseCellValueInt32(inputValue))
	}

	if clargs.timeout > 0 {
		// Choose performance test
		p := turing.NewPerformanceConfig().WithTimeout(clargs.timeout)
		results := turing.RunPerformanceTest[turing.CellValueInt32, turing.CellValueInt32, turing.CellValueInt32](tm, p)
		fmt.Printf("Results:\n%s\n", results.String())
	}
	{
		// Choose term
		term.TermRunTuringMachine(tm, 1, turing.ParseCellValueInt32)
	}
	//tm = tm.WithStateLogger(turing.NewFileStateLogger[turing.CellValueInt32, turing.CellValueInt32, turing.CellValueInt32](os.Stdout))
	//tm.Output.WithLogger(turing.NewFileWriteLogger[turing.CellValueInt32](os.Stdout))
	//tm.Working[0].WithLogger(turing.NewFileWriteLogger[turing.CellValueInt32](os.Stdout))

	//var terminated, illegalState bool
	//for !terminated && !illegalState {
	//	_, terminated, illegalState = tm.ClockCycle()
	//}
	//if illegalState {
	//	fmt.Printf("Turing machine reached illegal state\n")
	//	os.Exit(1)
	//}
	//if terminated {
	//	fmt.Printf("Turing machine terminated\n")
	//}
	fmt.Printf("Output: %s\n", tm.Output.String())
}
