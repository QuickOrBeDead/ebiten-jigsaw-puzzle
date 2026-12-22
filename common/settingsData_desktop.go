//go:build !js

package common

var settingsPath string

func initSettingsStorage() {
	settingsPath = resolveConfigPath("settings", "settings.json")
	loadSettings()
}

func loadSettings() {
	if loaded, ok := loadJSONFile[SettingsData](settingsPath, "settings"); ok {
		settings = loaded
	}
}

func SaveSettings() {
	saveJSONFile(settingsPath, "settings", settings)
}
