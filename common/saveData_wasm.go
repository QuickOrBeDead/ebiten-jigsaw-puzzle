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
	raw, ok := localStorageGetItem(savesStorageKey)
	if !ok {
		return
	}
	var loaded SaveData
	if err := json.Unmarshal([]byte(raw), &loaded); err != nil {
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
	data, err := json.Marshal(saveData)
	if err != nil {
		return
	}
	localStorageSetItem(savesStorageKey, string(data))
}
