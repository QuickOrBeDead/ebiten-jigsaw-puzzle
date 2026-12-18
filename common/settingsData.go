package common

type SettingsData struct {
	SFXVolume float64 `json:"sfx_volume"`
}

var settings *SettingsData

func init() {
	settings = &SettingsData{
		SFXVolume: 0.7,
	}
	initSettingsStorage()
}

func GetSettings() *SettingsData {
	return settings
}
