//go:build js && wasm

// Turingo Web exposes the Go simulator to the browser through WebAssembly.
package main

import (
	"syscall/js"

	"github.com/abzicht/llog"
	"github.com/abzicht/turingo/turingo-web/wasm/wasm"
)

func main() {
	llog.SetPrefix("Turingo ")
	js.Global().Set("turingoRun", js.FuncOf(wasm.TuringoRun))
	js.Global().Set("turingoCompile", js.FuncOf(wasm.TuringoCompile))
	js.Global().Call("turingoWasmReady") // Tell JS that WASM is loaded
	select {}
}
