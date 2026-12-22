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

func resolveConfigPath(tag, filename string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Printf("%s: failed to resolve config dir: %v", tag, err)
		return ""
	}
	return filepath.Join(dir, "ebiten-jigsaw-puzzle", filename)
}

func loadJSONFile[T any](path, tag string) (*T, bool) {
	if path == "" {
		return nil, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("%s: failed to read %s: %v", tag, path, err)
		}
		return nil, false
	}
	var loaded T
	if err := json.Unmarshal(data, &loaded); err != nil {
		log.Printf("%s: failed to parse %s: %v", tag, path, err)
		return nil, false
	}
	return &loaded, true
}

func saveJSONFile(path, tag string, v any) {
	if path == "" {
		return
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Printf("%s: failed to marshal data: %v", tag, err)
		return
	}
	if err := writeFileAtomic(path, data); err != nil {
		log.Printf("%s: failed to write %s: %v", tag, path, err)
	}
}

func initSaveStorage() {
	savesPath = resolveConfigPath("saveData", "saves.json")
	loadSaveData()
}

func loadSaveData() {
	loaded, ok := loadJSONFile[SaveData](savesPath, "saveData")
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
	saveJSONFile(savesPath, "saveData", saveData)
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
