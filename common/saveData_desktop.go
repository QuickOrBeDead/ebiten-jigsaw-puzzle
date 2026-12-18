//go:build !js

package common

import (
	"encoding/json"
	"os"
	"path/filepath"
)

var savesPath string

func initSaveStorage() {
	dir, err := os.UserConfigDir()
	if err == nil {
		savesPath = filepath.Join(dir, "ebiten-jigsaw-puzzle", "saves.json")
	}
	loadSaveData()
}

func loadSaveData() {
	if savesPath == "" {
		return
	}
	data, err := os.ReadFile(savesPath)
	if err != nil {
		return
	}
	var loaded SaveData
	if err := json.Unmarshal(data, &loaded); err != nil {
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
	if savesPath == "" {
		return
	}
	dir := filepath.Dir(savesPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return
	}
	data, err := json.MarshalIndent(saveData, "", "  ")
	if err != nil {
		return
	}
	os.WriteFile(savesPath, data, 0644)
}
