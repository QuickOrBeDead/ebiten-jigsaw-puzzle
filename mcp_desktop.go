//go:build !js

package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sedyh/ebitengine-mcp/mcp"
)

func wrapGame(game ebiten.Game) ebiten.Game {
	return mcp.Wrap(game)
}
