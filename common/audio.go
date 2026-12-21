package common

import (
	"bytes"
	"io"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

const audioSampleRate = 44100

var AudioManager *audioManager

type Sound int

const (
	SoundClick Sound = iota
	SoundDrop
	SoundSnap
	SoundComplete
	SoundStar
)

type audioManager struct {
	context    *audio.Context
	sfxVolume  float64
	sfxPlayers []*audio.Player
	soundData  map[Sound][]byte
}

func NewAudioManager() *audioManager {
	s := GetSettings()
	am := &audioManager{
		sfxVolume: s.SFXVolume,
		soundData: make(map[Sound][]byte),
	}
	am.loadSounds()
	return am
}

func (am *audioManager) loadSounds() {
	type entry struct {
		sound Sound
		name  string
	}
	entries := []entry{
		{SoundClick, "click"},
		{SoundDrop, "drop"},
		{SoundSnap, "snap"},
		{SoundComplete, "complete"},
		{SoundStar, "star"},
	}
	for _, e := range entries {
		data := loadAudioFile(e.name)
		if len(data) == 0 {
			continue
		}
		stream, err := decodeAudio(data)
		if err != nil {
			continue
		}
		pcm, err := io.ReadAll(stream)
		if err != nil || len(pcm) == 0 {
			continue
		}
		am.soundData[e.sound] = pcm
	}
}

func loadAudioFile(name string) []byte {
	data, err := Resources.LoadBytes("audio/" + name + ".ogg")
	if err == nil && len(data) > 0 {
		return data
	}
	return nil
}

func isOGG(data []byte) bool {
	return len(data) > 4 && data[0] == 'O' && data[1] == 'g' && data[2] == 'g' && data[3] == 'S'
}

func decodeAudio(data []byte) (io.ReadSeeker, error) {
	if isOGG(data) {
		return vorbis.DecodeF32(bytes.NewReader(data))
	}
	return wav.DecodeF32(bytes.NewReader(data))
}

func (am *audioManager) SetSFXVolume(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	am.sfxVolume = v
}

func (am *audioManager) SFXVolume() float64 { return am.sfxVolume }

func (am *audioManager) Play(sound Sound) {
	pcm, ok := am.soundData[sound]
	if !ok || len(pcm) == 0 || am.sfxVolume <= 0 {
		return
	}

	if am.context == nil {
		am.context = audio.NewContext(audioSampleRate)
	}
	player, err := am.context.NewPlayerF32(bytes.NewReader(pcm))
	if err != nil {
		return
	}
	player.SetVolume(am.sfxVolume)
	player.Play()

	w := 0
	for _, p := range am.sfxPlayers {
		if p.IsPlaying() {
			am.sfxPlayers[w] = p
			w++
			continue
		}
		_ = p.Close()
	}
	am.sfxPlayers = append(am.sfxPlayers[:w], player)
}

func (am *audioManager) PlayClick()    { am.Play(SoundClick) }
func (am *audioManager) PlayDrop()     { am.Play(SoundDrop) }
func (am *audioManager) PlaySnap()     { am.Play(SoundSnap) }
func (am *audioManager) PlayComplete() { am.Play(SoundComplete) }
func (am *audioManager) PlayStar()     { am.Play(SoundStar) }
