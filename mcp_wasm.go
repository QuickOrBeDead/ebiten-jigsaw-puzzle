//go:build js && wasm

package main

import "github.com/hajimehoshi/ebiten/v2"

func wrapGame(game ebiten.Game) ebiten.Game {
	return game
}
