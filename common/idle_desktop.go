//go:build !js || !wasm

package common

// SetIdleMode is a no-op on non-WASM targets.
func SetIdleMode(_ bool) {}
