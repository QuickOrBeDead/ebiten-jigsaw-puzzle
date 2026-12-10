package common

type SettingsData struct {
	SFXVolume   float64 `json:"sfx_volume"`
	MusicVolume float64 `json:"music_volume"`
}

var settings *SettingsData

func init() {
	settings = &SettingsData{
		SFXVolume:   0.7,
		MusicVolume: 0.5,
	}
	initSettingsStorage()
}

func GetSettings() *SettingsData {
	return settings
}
