// Author: Abzicht (https://github.com/abzicht)

package main

import (
	"fmt"

	"github.com/abzicht/goturing/turing"
)

func main() {
	//band := turing.NewBand[turing.FieldValueInt32](0, turing.NewFMmap[turing.FieldValueInt32]())
	llist := turing.NewFMllist[turing.FieldValueInt32]()
	band := turing.NewBand[turing.FieldValueInt32](0, llist)
	band.Read()
	band.Write(1)
	band.Move(turing.Left)

	fmt.Println("vim-go")
}
