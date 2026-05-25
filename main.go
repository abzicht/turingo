// Author: Abzicht (https://github.com/abzicht)

package main

import (
	"fmt"

	"github.com/abzicht/goturing/turing"
)

func main() {
	//tape := turing.NewTape[turing.FieldValueInt32](0, turing.NewFMmap[turing.FieldValueInt32]())
	llist := turing.NewFMllist[turing.FieldValueInt32]()
	tape := turing.NewTape[turing.FieldValueInt32](0, llist)
	tape.Read()
	tape.WriteValue(1)
	tape.Move(turing.TapeMoveLeft)

	fmt.Println("vim-go")
}
