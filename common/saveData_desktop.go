//go:build !js

package common

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
)

var savesPath string

func initSaveStorage() {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Printf("saveData: failed to resolve config dir: %v", err)
	} else {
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
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("saveData: failed to read %s: %v", savesPath, err)
		}
		return
	}
	var loaded SaveData
	if err := json.Unmarshal(data, &loaded); err != nil {
		log.Printf("saveData: failed to parse %s: %v", savesPath, err)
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
	data, err := json.MarshalIndent(saveData, "", "  ")
	if err != nil {
		log.Printf("saveData: failed to marshal save data: %v", err)
		return
	}
	if err := writeFileAtomic(savesPath, data); err != nil {
		log.Printf("saveData: failed to write %s: %v", savesPath, err)
	}
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
