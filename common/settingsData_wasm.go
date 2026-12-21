//go:build js && wasm

package common

import (
	"encoding/json"
	"log"
	"syscall/js"
)

const settingsStorageKey = "ebiten-jigsaw-puzzle.settings"

func initSettingsStorage() {
	loadSettings()
}

func getLocalStorage() (ls js.Value, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("localStorage unavailable: %v", r)
			ls = js.Undefined()
			ok = false
		}
	}()
	ls = js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return js.Undefined(), false
	}
	return ls, true
}

func localStorageGetItem(key string) (val string, ok bool) {
	ls, lsOK := getLocalStorage()
	if !lsOK {
		return "", false
	}
	defer func() {
		if r := recover(); r != nil {
			log.Printf("localStorage.getItem(%q) failed: %v", key, r)
			val = ""
			ok = false
		}
	}()
	raw := ls.Call("getItem", key)
	if raw.IsNull() || raw.IsUndefined() {
		return "", false
	}
	return raw.String(), true
}

func localStorageSetItem(key, value string) {
	ls, ok := getLocalStorage()
	if !ok {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			log.Printf("localStorage.setItem(%q) failed: %v", key, r)
		}
	}()
	ls.Call("setItem", key, value)
}

func loadSettings() {
	raw, ok := localStorageGetItem(settingsStorageKey)
	if !ok {
		return
	}
	var loaded SettingsData
	if err := json.Unmarshal([]byte(raw), &loaded); err != nil {
		return
	}
	settings = &loaded
}

func SaveSettings() {
	data, err := json.Marshal(settings)
	if err != nil {
		return
	}
	localStorageSetItem(settingsStorageKey, string(data))
}
