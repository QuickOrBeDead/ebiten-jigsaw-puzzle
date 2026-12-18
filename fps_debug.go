//go:build debug

package main

import (
	"fmt"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

var lastFPSUpdate time.Time

func updateFPS() {
	now := time.Now()
	if now.Sub(lastFPSUpdate) < time.Second {
		return
	}
	lastFPSUpdate = now
	ebiten.SetWindowTitle(fmt.Sprintf("Jigsaw Puzzle | FPS: %.1f | TPS: %.1f", ebiten.ActualFPS(), ebiten.ActualTPS()))
}
