//go:build js && wasm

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
