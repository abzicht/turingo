// Author: Abzicht (https://github.com/abzicht)

package main

import (
	"bufio"
	"fmt"
	"os"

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

func main() {
	//terminating := turing.NewTuringTerminatingState[turing.CellValueInt32, turing.CellValueInt32, turing.CellValueInt32]()
	//state := turing.NewTuringState[turing.CellValueInt32, turing.CellValueInt32, turing.CellValueInt32](transitions)
	// Todo: Create preconditions and results

	lines := readFile("instructions.txt")

	tm := turing.ParseProgram[turing.CellValueInt32, turing.CellValueInt32, turing.CellValueInt32](lines, turing.ParseCellValueInt32, turing.ParseCellValueInt32, turing.ParseCellValueInt32).WithStateLogger(turing.NewFileStateLogger[turing.CellValueInt32, turing.CellValueInt32, turing.CellValueInt32](os.Stdout))
	//tm.Output.WithLogger(turing.NewFileWriteLogger[turing.CellValueInt32](os.Stdout))
	tm.WriteInput(1).WriteInput(1)
	var terminated, illegalState bool
	for !terminated && !illegalState {
		_, terminated, illegalState = tm.ClockCycle()
	}
	if illegalState {
		fmt.Printf("Turing machine reached illegal state\n")
		os.Exit(1)
	}
	if terminated {
		fmt.Printf("Turing machine terminated\n")
	}
	fmt.Printf("Output: %s\n", tm.Output.String())
}
