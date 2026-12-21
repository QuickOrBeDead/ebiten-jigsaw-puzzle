//go:build !js

package common

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
)

var settingsPath string

func initSettingsStorage() {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Printf("settings: failed to resolve config dir: %v", err)
	} else {
		settingsPath = filepath.Join(dir, "ebiten-jigsaw-puzzle", "settings.json")
	}
	loadSettings()
}

func loadSettings() {
	if settingsPath == "" {
		return
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("settings: failed to read %s: %v", settingsPath, err)
		}
		return
	}
	var loaded SettingsData
	if err := json.Unmarshal(data, &loaded); err != nil {
		log.Printf("settings: failed to parse %s: %v", settingsPath, err)
		return
	}
	settings = &loaded
}

func SaveSettings() {
	if settingsPath == "" {
		return
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		log.Printf("settings: failed to marshal settings: %v", err)
		return
	}
	if err := writeFileAtomic(settingsPath, data); err != nil {
		log.Printf("settings: failed to write %s: %v", settingsPath, err)
	}
}
