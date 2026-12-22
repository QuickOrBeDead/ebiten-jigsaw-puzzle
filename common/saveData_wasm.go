//go:build js && wasm

package common

const savesStorageKey = "ebiten-jigsaw-puzzle.saves"

func initSaveStorage() {
	loadSaveData()
}

func loadSaveData() {
	loaded, ok := loadJSONStorage[SaveData](savesStorageKey)
	if !ok {
		return
	}
	for i := range loaded.Slots {
		if loaded.Slots[i].Used {
			loaded.Slots[i].ensureMap()
		}
	}
	saveData = loaded
}

func SaveGameData() {
	saveJSONStorage(savesStorageKey, saveData)
}
