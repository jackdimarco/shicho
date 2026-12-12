//go:build js && wasm

package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/jackdimarco/shicho/internal/protocol"
)

func main() {
	session := newWasmSession()
	api := js.Global().Get("Object").New()

	api.Set("info", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		payload, err := json.Marshal(map[string]any{
			"protocolVersion": protocol.ProtocolVersion,
			"presets":         protocol.DefaultPresets(),
		})
		if err != nil {
			return `{"error":"marshal failed"}`
		}
		return string(payload)
	}))

	api.Set("dispatch", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 1 {
			return `{"ok":false,"error":"missing request payload"}`
		}
		return session.Dispatch(args[0].String())
	}))

	js.Global().Set("ShichoWasm", api)

	// Block forever so exported functions remain callable from the Web Worker.
	select {}
}
