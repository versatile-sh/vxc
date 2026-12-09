//go:build js && wasm

package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/versatile-sh/vxc/lint/playground"
)

func serve() {
	api := map[string]any{
		"format": js.FuncOf(func(_ js.Value, args []js.Value) any {
			var o playground.FormatOptions
			_ = json.Unmarshal([]byte(args[1].String()), &o)
			return playground.JSON(playground.Format(args[0].String(), o))
		}),
		"lint": js.FuncOf(func(_ js.Value, args []js.Value) any {
			var enabled []string
			_ = json.Unmarshal([]byte(args[1].String()), &enabled)
			return playground.JSON(playground.Lint(args[0].String(), enabled))
		}),
		"rules": js.FuncOf(func(js.Value, []js.Value) any { return playground.JSON(playground.Rules()) }),
	}
	js.Global().Set("vxc", api)
	select {}
}
