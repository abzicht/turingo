// Author: Abzicht (https://github.com/abzicht)

package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/abzicht/goturing/term"
	"github.com/abzicht/goturing/turing"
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
}

func (clargs *Clargs) parseArgs() {
	programPath := flag.String("program", "", "Path to a Turing Machine program")
	inputTape := flag.String("input", "", "Space-separated list of values on the input tape")
	flag.Parse()
	clargs.programPath = *programPath
	clargs.inputTape = *inputTape
}

func main() {
	var clargs Clargs
	clargs.parseArgs()
	lines := readFile(clargs.programPath)

	tm := turing.ParseProgram[turing.CellValueInt32, turing.CellValueInt32, turing.CellValueInt32](lines, turing.ParseCellValueInt32, turing.ParseCellValueInt32, turing.ParseCellValueInt32)
	for _, inputValue := range strings.Fields(clargs.inputTape) {
		tm.WriteInput(turing.ParseCellValueInt32(inputValue))
	}

	//tm = tm.WithStateLogger(turing.NewFileStateLogger[turing.CellValueInt32, turing.CellValueInt32, turing.CellValueInt32](os.Stdout))
	//tm.Output.WithLogger(turing.NewFileWriteLogger[turing.CellValueInt32](os.Stdout))
	//tm.Working[0].WithLogger(turing.NewFileWriteLogger[turing.CellValueInt32](os.Stdout))
	term.TermRunTuringMachine(tm, 1, turing.ParseCellValueInt32)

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
