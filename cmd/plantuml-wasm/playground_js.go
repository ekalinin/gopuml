// SPDX-License-Identifier: MIT
// Provenance: original

//go:build js && wasm && playground

package main

import (
	"syscall/js"

	"github.com/ekalinin/gopuml/internal/stdlib"
)

func init() {
	api["setLibraryReader"] = js.FuncOf(func(_ js.Value, args []js.Value) any {
		stdlib.SetLibraryReader(args[0])
		return nil
	})
}
