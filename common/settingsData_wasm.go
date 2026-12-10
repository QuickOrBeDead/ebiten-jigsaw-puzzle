//go:build js && wasm

package common

import (
	"encoding/json"
	"syscall/js"
)

const settingsStorageKey = "ebiten-jigsaw-puzzle.settings"

func initSettingsStorage() {
	loadSettings()
}

func getLocalStorage() (js.Value, bool) {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return js.Undefined(), false
	}
	return ls, true
}

func loadSettings() {
	ls, ok := getLocalStorage()
	if !ok {
		return
	}
	raw := ls.Call("getItem", settingsStorageKey)
	if raw.IsNull() || raw.IsUndefined() {
		return
	}
	var loaded SettingsData
	if err := json.Unmarshal([]byte(raw.String()), &loaded); err != nil {
		return
	}
	settings = &loaded
}

func SaveSettings() {
	ls, ok := getLocalStorage()
	if !ok {
		return
	}
	data, err := json.Marshal(settings)
	if err != nil {
		return
	}
	ls.Call("setItem", settingsStorageKey, string(data))
}
