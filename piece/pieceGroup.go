package piece

import (
	"image"
	"image/color"
	"math"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/edge"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type GroupId int

type PieceGroup struct {
	Id                         GroupId
	Pieces                     []*Piece
	ConnectedSlotsCount        int
	prevX, prevY               int
	path                       *vector.Path
	x, y                       int
	shadowImage                *ebiten.Image
	shadowImageCacheValid      bool
	groupImage                 *ebiten.Image
	groupImageCacheValid       bool
	groupDrawOpts              ebiten.DrawImageOptions
	shadowDrawOpts             ebiten.DrawImageOptions
	boundsX, boundsY           int
	boundsW, boundsH           int
	pieceBoundsW, pieceBoundsH int

	scaleTween   common.Tween
	offsetXTween common.Tween
	offsetYTween common.Tween
	flashTween   common.Tween
}

var inverseEdge = [4]edge.Edge{edge.Bottom, edge.Left, edge.Top, edge.Right}

const (
	MergeSnapThreshold = 5 // Max pixel distance to trigger piece merge
	shadowPadding      = 10
)

func NewPieceGroup(id GroupId, p *Piece) *PieceGroup {
	pg := &PieceGroup{
		Id:                  id,
		Pieces:              []*Piece{p},
		ConnectedSlotsCount: 0,
		path:                &vector.Path{},
		x:                   p.Pos.X,
		y:                   p.Pos.Y,
	}
	pg.path.AddPath(p.Geo.Path, &vector.AddPathOptions{})
	pg.UpdateBounds()
	return pg
}

func (pg *PieceGroup) MergePath(p *Piece) {
	op := &vector.AddPathOptions{}
	op.GeoM.Translate(float64(p.Pos.X-pg.x), float64(p.Pos.Y-pg.y))
	pg.path.AddPath(p.Geo.Path, op)
	pg.shadowImageCacheValid = false
	pg.groupImageCacheValid = false
}

func (g *PieceGroup) bounds() (x, y, w, h, pieceW, pieceH int) {
	minX, minY := math.MaxInt32, math.MaxInt32
	maxX, maxY, maxPieceX, maxPieceY := math.MinInt32, math.MinInt32, math.MinInt32, math.MinInt32
	for _, p := range g.Pieces {
		rx := p.Pos.X - g.x
		ry := p.Pos.Y - g.y
		rw := p.Geo.BoxSize.W
		rh := p.Geo.BoxSize.H
		rPieceW := p.Geo.PieceSize.W
		rPieceH := p.Geo.PieceSize.H
		if rx < minX {
			minX = rx
		}
		if ry < minY {
			minY = ry
		}
		if rx+rw > maxX {
			maxX = rx + rw
		}
		if ry+rh > maxY {
			maxY = ry + rh
		}
		if rx+rPieceW > maxPieceX {
			maxPieceX = rx + rPieceW
		}
		if ry+rPieceH > maxPieceY {
			maxPieceY = ry + rPieceH
		}
	}
	return minX, minY, maxX - minX, maxY - minY, maxPieceX - minX, maxPieceY - minY
}

func (g *PieceGroup) UpdateBounds() {
	g.boundsX, g.boundsY, g.boundsW, g.boundsH, g.pieceBoundsW, g.pieceBoundsH = g.bounds()
}

func (g *PieceGroup) cacheShadow() {
	if g.shadowImage != nil {
		g.shadowImage.Deallocate()
	}

	g.shadowImage = ebiten.NewImage(g.boundsW+shadowPadding*2, g.boundsH+shadowPadding*2)
	if len(g.Pieces) > 1 {
		if !g.groupImageCacheValid {
			g.cacheGroupImage()
		}
		if g.groupImage != nil {
			var op ebiten.DrawImageOptions
			for i := 1; i <= 2; i++ {
				alpha := float32(85/i) / 255.0
				op.GeoM.Reset()
				op.GeoM.Translate(float64(shadowPadding+i), float64(shadowPadding+i))
				op.ColorScale.Reset()
				op.ColorScale.Scale(0, 0, 0, alpha)
				g.shadowImage.DrawImage(g.groupImage, &op)
			}
			return
		}
	}
	common.DrawShadowForPath(g.shadowImage, float64(-g.boundsX+shadowPadding), float64(-g.boundsY+shadowPadding), g.path)
}

// DisposeShadow releases the cached shadow image for this group.
func (g *PieceGroup) DisposeShadow() {
	if g.shadowImage != nil {
		g.shadowImage.Deallocate()
		g.shadowImage = nil
	}
	g.shadowImageCacheValid = false
}

// DisposeGroupImage releases the baked composite image for this group.
func (g *PieceGroup) DisposeGroupImage() {
	if g.groupImage != nil {
		g.groupImage.Deallocate()
		g.groupImage = nil
	}
	g.groupImageCacheValid = false
}

// Dispose releases the group's cached images and all piece images.
func (g *PieceGroup) Dispose() {
	g.DisposeShadow()
	g.DisposeGroupImage()
	for _, p := range g.Pieces {
		if p != nil {
			p.Dispose()
		}
	}
	g.Pieces = nil
}

func (g *PieceGroup) Contains(mx, my int) bool {
	if g.boundsW > 0 && g.boundsH > 0 {
		left := g.x + g.boundsX
		top := g.y + g.boundsY
		if mx < left || mx >= left+g.boundsW || my < top || my >= top+g.boundsH {
			return false
		}
	}
	for _, p := range g.Pieces {
		if p.Contains(mx, my) {
			return true
		}
	}

	return false
}

// BeginDrag records the cursor position as the anchor for subsequent drag deltas.
func (g *PieceGroup) BeginDrag(mx, my int) {
	g.prevX = mx
	g.prevY = my
}

func (g *PieceGroup) ChangePosition(mx, my int) {
	dx := mx - g.prevX
	dy := my - g.prevY

	if dx < 0 {
		if g.x+g.boundsX+dx < 0 {
			dx = -(g.x + g.boundsX)
		}
	} else if dx > 0 {
		if g.x+g.boundsX+g.pieceBoundsW+dx > common.ScreenWidth {
			dx = common.ScreenWidth - (g.x + g.boundsX + g.pieceBoundsW)
		}
	}

	if dy < 0 {
		if g.y+g.boundsY+dy < common.HeaderHeight {
			dy = common.HeaderHeight - (g.y + g.boundsY)
		}
	} else if dy > 0 {
		if g.y+g.boundsY+g.pieceBoundsH+dy > common.ScreenHeight-common.FooterHeight {
			dy = common.ScreenHeight - common.FooterHeight - (g.y + g.boundsY + g.pieceBoundsH)
		}
	}

	for _, p := range g.Pieces {
		p.Move(dx, dy)
	}

	g.prevX = g.prevX + dx
	g.prevY = g.prevY + dy

	g.x += dx
	g.y += dy
}

func (g *PieceGroup) StartPickupTween() {
	g.scaleTween.Start(1.0, 1.035, 0.09, common.EaseOutCubic)
}

func (g *PieceGroup) StartDropTween() {
	if g.flashTween.Active() {
		return
	}
	from := 1.0
	if g.scaleTween.Active() || g.scaleTween.Value() > 1.0 {
		from = g.scaleTween.Value()
	}
	if from == 1.0 {
		return
	}
	g.scaleTween.Start(from, 1.0, 0.11, common.EaseOutCubic)
}

func (g *PieceGroup) StartSnapTween(dx, dy int) {
	g.offsetXTween.Start(float64(-dx), 0, 0.14, common.EaseOutCubic)
	g.offsetYTween.Start(float64(-dy), 0, 0.14, common.EaseOutCubic)
	g.scaleTween.Start(1.045, 1.0, 0.16, common.EaseOutBack)
	g.flashTween.Start(1.0, 0.0, 0.18, common.EaseOutCubic)
}

func (g *PieceGroup) HasActiveTweens() bool {
	return g.scaleTween.Active() || g.offsetXTween.Active() || g.offsetYTween.Active() || g.flashTween.Active()
}

func (g *PieceGroup) UpdateTweens(dt float64) bool {
	s := g.scaleTween.Update(dt)
	ox := g.offsetXTween.Update(dt)
	oy := g.offsetYTween.Update(dt)
	fl := g.flashTween.Update(dt)
	return s || ox || oy || fl
}

func (g *PieceGroup) visualTransform() (ox, oy, scale float64) {
	scale = 1.0
	if g.offsetXTween.Active() {
		ox = g.offsetXTween.Value()
	}
	if g.offsetYTween.Active() {
		oy = g.offsetYTween.Value()
	}
	if g.scaleTween.Active() || g.scaleTween.Value() > 1.0 {
		scale = g.scaleTween.Value()
	}
	return ox, oy, scale
}

// ActiveBounds returns a conservative screen-space rectangle covering this group,
// its shadow, and any active pickup/snap tween offsets.
func (g *PieceGroup) ActiveBounds() image.Rectangle {
	ox, oy, _ := g.visualTransform()
	const pad = 28
	minX := g.x + g.boundsX - pad
	minY := g.y + g.boundsY - pad
	maxX := g.x + g.boundsX + g.boundsW + pad
	maxY := g.y + g.boundsY + g.boundsH + pad
	if ox < 0 {
		minX += int(math.Floor(ox))
	} else if ox > 0 {
		maxX += int(math.Ceil(ox))
	}
	if oy < 0 {
		minY += int(math.Floor(oy))
	} else if oy > 0 {
		maxY += int(math.Ceil(oy))
	}
	return image.Rect(minX, minY, maxX, maxY)
}

func (g *PieceGroup) cacheGroupImage() {
	if g.groupImage != nil {
		g.groupImage.Deallocate()
		g.groupImage = nil
	}
	if len(g.Pieces) <= 1 || g.boundsW <= 0 || g.boundsH <= 0 {
		g.groupImageCacheValid = true
		return
	}
	for _, p := range g.Pieces {
		if p.image == nil {
			g.groupImageCacheValid = true
			return
		}
	}

	g.groupImage = ebiten.NewImage(g.boundsW, g.boundsH)
	originX := g.x + g.boundsX
	originY := g.y + g.boundsY
	var op ebiten.DrawImageOptions
	for _, p := range g.Pieces {
		op.GeoM.Reset()
		op.GeoM.Translate(float64(p.Pos.X-originX), float64(p.Pos.Y-originY))
		g.groupImage.DrawImage(p.image, &op)
	}
	g.groupImageCacheValid = true
}

func (g *PieceGroup) Draw(screen *ebiten.Image) {
	ox, oy, scale := g.visualTransform()
	if len(g.Pieces) > 1 && !g.groupImageCacheValid {
		g.cacheGroupImage()
	}

	if len(g.Pieces) > 1 && g.groupImage != nil {
		g.groupDrawOpts.GeoM.Reset()
		gx := float64(g.x + g.boundsX)
		gy := float64(g.y + g.boundsY)
		if ox == 0 && oy == 0 && scale == 1 {
			g.groupDrawOpts.GeoM.Translate(gx, gy)
		} else {
			cx := gx + float64(g.boundsW)/2
			cy := gy + float64(g.boundsH)/2
			g.groupDrawOpts.GeoM.Translate(gx+ox-cx, gy+oy-cy)
			g.groupDrawOpts.GeoM.Scale(scale, scale)
			g.groupDrawOpts.GeoM.Translate(cx, cy)
		}
		screen.DrawImage(g.groupImage, &g.groupDrawOpts)
	} else if ox == 0 && oy == 0 && scale == 1 {
		for _, p := range g.Pieces {
			p.Draw(screen)
		}
	} else {
		cx := float64(g.x+g.boundsX) + float64(g.boundsW)/2
		cy := float64(g.y+g.boundsY) + float64(g.boundsH)/2
		for _, p := range g.Pieces {
			p.DrawWithTransform(screen, ox, oy, scale, cx, cy)
		}
	}

	if g.flashTween.Active() {
		alpha := uint8(190 * g.flashTween.Value())
		if alpha > 0 {
			glow := color.RGBA{
				R: uint8(255 * float64(alpha) / 255),
				G: uint8(212 * float64(alpha) / 255),
				B: uint8(71 * float64(alpha) / 255),
				A: alpha,
			}
			fx := float32(float64(g.x+g.boundsX)+ox) - 2
			fy := float32(float64(g.y+g.boundsY)+oy) - 2
			vector.StrokeRect(screen, fx, fy, float32(g.boundsW)+4, float32(g.boundsH)+4, 2.5, glow, false)
		}
	}
}

func (g *PieceGroup) DrawShadow(screen *ebiten.Image) {
	if !g.shadowImageCacheValid {
		g.cacheShadow()
		g.shadowImageCacheValid = true
	}

	ox, oy, scale := g.visualTransform()
	cx := float64(g.x+g.boundsX) + float64(g.boundsW)/2
	cy := float64(g.y+g.boundsY) + float64(g.boundsH)/2
	lift := 0.0
	if scale > 1.005 {
		lift = (scale - 1.0) * 80.0
	}

	g.shadowDrawOpts.GeoM.Reset()
	if scale != 1.0 || ox != 0 || oy != 0 {
		g.shadowDrawOpts.GeoM.Translate(float64(g.x+g.boundsX)+ox-cx, float64(g.y+g.boundsY)+oy+lift-cy)
		g.shadowDrawOpts.GeoM.Scale(scale, scale)
		g.shadowDrawOpts.GeoM.Translate(cx, cy)
	} else {
		g.shadowDrawOpts.GeoM.Translate(float64(g.x+g.boundsX), float64(g.y+g.boundsY))
	}
	screen.DrawImage(g.shadowImage, &g.shadowDrawOpts)
}

func (g *PieceGroup) CheckPieceMerge(pieceMap map[PieceId]*Piece) (GroupId, int, int) {
	for _, p := range g.Pieces {
		if p.hasNoNeighbors {
			continue
		}
		px, py := p.GetCenterBoxCoordinates()

		for ni, n := range p.Neighbors {
			if n <= 0 {
				continue
			}

			np := pieceMap[n]
			ne := edge.Edge(ni)

			if g.Id == np.GroupId {
				p.SetNeighbor(ne, 0)

				npe := inverseEdge[ne]
				np.SetNeighbor(npe, 0)
				continue
			}

			nx, ny := np.GetCenterBoxCoordinates()

			switch ne {
			case edge.Top:
				dx := px - nx
				dy := py - (ny + int(np.Geo.Size.H))

				if common.Abs(dy) <= MergeSnapThreshold &&
					common.Abs(dx) <= MergeSnapThreshold {
					return np.GroupId, dx, dy
				}
			case edge.Right:
				dx := (px + int(p.Geo.Size.W)) - nx
				dy := py - ny

				if common.Abs(dx) <= MergeSnapThreshold &&
					common.Abs(dy) <= MergeSnapThreshold {
					return np.GroupId, dx, dy
				}
			case edge.Bottom:
				dx := px - nx
				dy := (py + int(p.Geo.Size.H)) - ny

				if common.Abs(dy) <= MergeSnapThreshold &&
					common.Abs(dx) <= MergeSnapThreshold {
					return np.GroupId, dx, dy
				}
			case edge.Left:
				dx := px - (nx + int(np.Geo.Size.W))
				dy := py - ny

				if common.Abs(dx) <= MergeSnapThreshold &&
					common.Abs(dy) <= MergeSnapThreshold {
					return np.GroupId, dx, dy
				}
			}
		}
	}
	return 0, 0, 0
}

func (g *PieceGroup) ResetNeighbors(pieceMap map[PieceId]*Piece, pieces []*Piece) {
	for _, p := range pieces {
		if p.hasNoNeighbors {
			continue
		}

		for ni, n := range p.Neighbors {
			if n <= 0 {
				continue
			}

			np := pieceMap[n]
			if np.GroupId == g.Id {
				ne := edge.Edge(ni)
				p.SetNeighbor(ne, 0)
				np.SetNeighbor(inverseEdge[ne], 0)
			}
		}
	}
}

func (g *PieceGroup) UpdateConnectedSlotsCount() {
	connectedSlotsCount := 0
	for _, p := range g.Pieces {
		for _, n := range p.Neighbors {
			if n == 0 {
				connectedSlotsCount++
			}
		}
	}

	g.ConnectedSlotsCount = connectedSlotsCount
}
