//go:build js && wasm

package common

import "syscall/js"

var wasmIdle bool

func init() {
	js.Global().Set("__onGameWake", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		wasmIdle = false
		return nil
	}))
}

// SetIdleMode toggles idle requestAnimationFrame throttling in the browser host.
// Only crosses the JS↔WASM boundary when the idle state changes.
func SetIdleMode(idle bool) {
	if wasmIdle == idle {
		return
	}
	wasmIdle = idle
	js.Global().Set("__gameIdle", idle)
}
