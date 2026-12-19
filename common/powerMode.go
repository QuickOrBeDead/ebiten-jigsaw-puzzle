package common

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// PowerController manages dynamic TPS scaling between active (60 TPS),
// mouse-hovering (15 TPS), and idle (1 TPS) states.
type PowerController struct {
	lastInputTime time.Time
	lastMouseX    int
	lastMouseY    int
}

// NewPowerController returns an initialized PowerController.
func NewPowerController() PowerController {
	return PowerController{lastInputTime: time.Now()}
}

// Reset wakes the controller to 60 TPS and resets the idle timer.
func (p *PowerController) Reset() {
	p.lastInputTime = time.Now()
	ebiten.SetTPS(60)
	SetIdleMode(false)
}

// LastMousePos returns the last recorded cursor coordinates.
func (p *PowerController) LastMousePos() (int, int) {
	return p.lastMouseX, p.lastMouseY
}

// Update adjusts TPS based on active input, mouse movement, and idle timeout.
func (p *PowerController) Update(now time.Time, mx, my int, hasInput bool) {
	mouseMoved := mx != p.lastMouseX || my != p.lastMouseY
	if mouseMoved {
		p.lastMouseX, p.lastMouseY = mx, my
	}
	mouseClicked := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	if hasInput {
		p.lastInputTime = now
		ebiten.SetTPS(60)
		SetIdleMode(false)
	} else if mouseMoved || mouseClicked {
		p.lastInputTime = now
		ebiten.SetTPS(30)
		SetIdleMode(false)
	} else if now.Sub(p.lastInputTime) > 2*time.Second {
		ebiten.SetTPS(1)
		SetIdleMode(true)
	}
}
