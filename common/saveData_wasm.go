//go:build js && wasm

package common

import (
	"encoding/json"
)

const savesStorageKey = "ebiten-jigsaw-puzzle.saves"

func initSaveStorage() {
	loadSaveData()
}

func loadSaveData() {
	ls, ok := getLocalStorage()
	if !ok {
		return
	}
	raw := ls.Call("getItem", savesStorageKey)
	if raw.IsNull() || raw.IsUndefined() {
		return
	}
	var loaded SaveData
	if err := json.Unmarshal([]byte(raw.String()), &loaded); err != nil {
		return
	}
	for i := range loaded.Slots {
		if loaded.Slots[i].Used {
			loaded.Slots[i].ensureMap()
		}
	}
	saveData = &loaded
}

func SaveGameData() {
	ls, ok := getLocalStorage()
	if !ok {
		return
	}
	data, err := json.Marshal(saveData)
	if err != nil {
		return
	}
	ls.Call("setItem", savesStorageKey, string(data))
}
