package common

import "image/color"

const (
	ScreenWidth  = 1280
	ScreenHeight = 720
	HeaderHeight = 64 // Height of the game header bar
	FooterHeight = 56 // Height of the game footer bar
	// Spawn area bounds for puzzle pieces
	SpawnAreaLeftMaxX     = 320 // Max X for left spawn column (320px from left)
	SpawnAreaRightMinX    = 960 // Min X for right spawn column (ScreenWidth - SpawnAreaLeftMaxX)
	SpawnAreaMinY         = 76  // Min Y for spawn area
	SpawnAreaBottomOffset = 72  // Offset from ScreenHeight for spawn area max Y
)

var (
	// Sunlit Linen & Oak - Cozy Tabletop palette
	BackgroundColor    = color.RGBA{R: 243, G: 236, B: 225, A: 255} // #F3ECE1 - Warm linen tabletop
	HeaderColor        = color.RGBA{R: 230, G: 219, B: 201, A: 255} // #E6DBC9 - Soft oak frame
	FooterColor        = color.RGBA{R: 230, G: 219, B: 201, A: 255} // #E6DBC9 - Soft oak frame
	HudBackgroundColor = color.RGBA{R: 235, G: 231, B: 225, A: 235} // #FFFBF4 @ 92% (premultiplied) - Translucent HUD pill

	// Surface colors for panels, cards, and UI elements
	SurfaceColor       = color.RGBA{R: 255, G: 251, B: 244, A: 255} // #FFFBF4 - Warm cream card
	SurfaceHoverColor  = color.RGBA{R: 247, G: 239, B: 226, A: 255} // #F7EFE2 - Hover state
	SurfaceActiveColor = color.RGBA{R: 237, G: 227, B: 210, A: 255} // #EDE3D2 - Active/pressed state
	BorderColor        = color.RGBA{R: 200, G: 184, B: 162, A: 255} // #C8B8A2 - Crisp oak border

	// Text colors - Flat, high-contrast espresso & warm taupe
	TitleColor        = color.RGBA{R: 45, G: 36, B: 30, A: 255}    // #2D241E - Deep espresso
	BodyTextColor     = color.RGBA{R: 45, G: 36, B: 30, A: 255}    // #2D241E - Deep espresso
	MutedTextColor    = color.RGBA{R: 117, G: 104, B: 92, A: 255}  // #75685C - Warm taupe
	DisabledTextColor = color.RGBA{R: 168, G: 156, B: 144, A: 255} // #A89C90 - Muted oak
	PrimaryTextColor  = color.RGBA{R: 255, G: 255, B: 255, A: 255} // #FFFFFF - Crisp white on sage

	// Accent colors - Sage green primary, warm clay highlight
	PrimaryColor       = color.RGBA{R: 78, G: 122, B: 91, A: 255} // #4E7A5B - Sage green
	PrimaryHoverColor  = color.RGBA{R: 94, G: 141, B: 108, A: 255} // #5E8D6C - Lighter sage
	PrimaryActiveColor = color.RGBA{R: 63, G: 102, B: 75, A: 255}  // #3F664B - Deeper sage
	AccentColor        = color.RGBA{R: 200, G: 109, B: 81, A: 255} // #C86D51 - Warm clay

	SecondaryButtonColor       = color.RGBA{R: 255, G: 251, B: 244, A: 255} // #FFFBF4 - Warm cream button
	SecondaryButtonHoverColor  = color.RGBA{R: 245, G: 235, B: 220, A: 255} // #F5EBDC - Hover cream
	SecondaryButtonActiveColor = color.RGBA{R: 234, G: 224, B: 208, A: 255} // #EAE0D0 - Active oak

	// Semantic colors
	SuccessColor = color.RGBA{R: 78, G: 122, B: 91, A: 255}  // #4E7A5B - Sage green
	WarningColor = color.RGBA{R: 200, G: 135, B: 60, A: 255} // #C8873C - Warm ochre
	ErrorColor   = color.RGBA{R: 192, G: 78, B: 68, A: 255}  // #C04E44 - Terracotta red

	// Shadow colors (premultiplied RGBA)
	ShadowColor     = color.RGBA{R: 5, G: 4, B: 3, A: 28}  // Warm subtle shadow
	ShadowColorDark = color.RGBA{R: 10, G: 8, B: 6, A: 55} // Deeper warm shadow
)
