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

func loadJSONStorage[T any](key string) (*T, bool) {
	raw, ok := localStorageGetItem(key)
	if !ok {
		return nil, false
	}
	var loaded T
	if err := json.Unmarshal([]byte(raw), &loaded); err != nil {
		log.Printf("storage: failed to parse %q: %v", key, err)
		return nil, false
	}
	return &loaded, true
}

func saveJSONStorage(key string, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		log.Printf("storage: failed to marshal %q: %v", key, err)
		return
	}
	localStorageSetItem(key, string(data))
}

func loadSettings() {
	if loaded, ok := loadJSONStorage[SettingsData](settingsStorageKey); ok {
		settings = loaded
	}
}

func SaveSettings() {
	saveJSONStorage(settingsStorageKey, settings)
}
