package piece

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/edge"
)

type PieceId int

type Piece struct {
	Id             PieceId
	GroupId        GroupId
	Neighbors      [4]PieceId
	hasNoNeighbors bool
	Pos            image.Point
	Geo            *PieceGeometry
	image          *ebiten.Image
	ownsImage      bool
	hitMask        *image.Alpha
	drawOpts       *ebiten.DrawImageOptions
}

// AtlasPieceSpec describes one piece to be packed and baked into a shared atlas.
type AtlasPieceSpec struct {
	Id        PieceId
	GroupId   GroupId
	Pos       image.Point
	Geo       *PieceGeometry
	Neighbors [4]PieceId
	Picture   *ebiten.Image
}

// BakePieceAtlas renders all piece masks in one vector.FillPath, composites their
// picture regions, applies the bevel shader once across the entire atlas, and
// returns the resulting pieces along with the backing atlas image.
func BakePieceAtlas(specs []AtlasPieceSpec) ([]*Piece, *ebiten.Image) {
	if len(specs) == 0 {
		return nil, nil
	}

	const gutter = 4
	maxW, maxH := 0, 0
	for i := range specs {
		if w := int(specs[i].Geo.BoxSize.W); w > maxW {
			maxW = w
		}
		if h := int(specs[i].Geo.BoxSize.H); h > maxH {
			maxH = h
		}
	}
	cellW := maxW + gutter*2
	cellH := maxH + gutter*2
	gridCols := int(math.Ceil(math.Sqrt(float64(len(specs)))))
	gridRows := (len(specs) + gridCols - 1) / gridCols

	atlasMask := ebiten.NewImage(gridCols*cellW, gridRows*cellH)

	var combined vector.Path
	var addOp vector.AddPathOptions
	cellRects := make([]image.Rectangle, len(specs))
	for i, s := range specs {
		cx := (i%gridCols)*cellW + gutter
		cy := (i/gridCols)*cellH + gutter
		bw := int(s.Geo.BoxSize.W)
		bh := int(s.Geo.BoxSize.H)
		cellRects[i] = image.Rect(cx, cy, cx+bw, cy+bh)

		addOp.GeoM.Reset()
		addOp.GeoM.Translate(float64(cx), float64(cy))
		combined.AddPath(s.Geo.Path, &addOp)
	}

	common.FillPathWithColor(atlasMask, &combined, 0, 0, color.White, true)

	// Extract all piece hit-masks in a single ReadPixels call before picture compositing.
	atlasW, atlasH := atlasMask.Bounds().Dx(), atlasMask.Bounds().Dy()
	atlasPixels := make([]byte, atlasW*atlasH*4)
	atlasMask.ReadPixels(atlasPixels)
	hitMasks := make([]*image.Alpha, len(specs))
	for i, r := range cellRects {
		bw, bh := r.Dx(), r.Dy()
		alpha := image.NewAlpha(image.Rect(0, 0, bw, bh))
		for y := 0; y < bh; y++ {
			srcRow := ((r.Min.Y+y)*atlasW + r.Min.X) * 4
			dstRow := y * alpha.Stride
			for x := 0; x < bw; x++ {
				alpha.Pix[dstRow+x] = atlasPixels[srcRow+x*4+3]
			}
		}
		hitMasks[i] = alpha
	}

	var blendOp ebiten.DrawImageOptions
	blendOp.Blend = ebiten.BlendSourceIn
	for i, s := range specs {
		if s.Picture == nil {
			continue
		}
		sub := common.SubImageClamped(atlasMask, cellRects[i])
		if sub == nil {
			continue
		}
		blendOp.GeoM.Reset()
		blendOp.GeoM.Translate(float64(cellRects[i].Min.X), float64(cellRects[i].Min.Y))
		sub.DrawImage(s.Picture, &blendOp)
	}

	atlas := applyBevelShader(atlasMask, DefaultBevelConfig)
	atlasMask.Deallocate()

	pieces := make([]*Piece, len(specs))
	for i, s := range specs {
		sub := common.SubImageClamped(atlas, cellRects[i])
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(s.Pos.X), float64(s.Pos.Y))
		pieces[i] = &Piece{
			Id:        s.Id,
			GroupId:   s.GroupId,
			Neighbors: s.Neighbors,
			Pos:       s.Pos,
			Geo:       s.Geo,
			image:     sub,
			ownsImage: false,
			hitMask:   hitMasks[i],
			drawOpts:  op,
		}
	}
	return pieces, atlas
}

func NewPiece(id PieceId, groupId GroupId, pos image.Point, geo *PieceGeometry, neighbors [4]PieceId, picture *ebiten.Image) *Piece {
	p := &Piece{
		Id:             id,
		GroupId:        groupId,
		Pos:            pos,
		Geo:            geo,
		Neighbors:      neighbors,
		hasNoNeighbors: false,
	}

	p.drawOpts = &ebiten.DrawImageOptions{}
	p.drawOpts.GeoM.Translate(float64(p.Pos.X), float64(p.Pos.Y))

	boxSize := geo.BoxSize
	mask := common.CreateMask(int(boxSize.W), int(boxSize.H), geo.Path, true)
	op := &ebiten.DrawImageOptions{Blend: ebiten.BlendSourceIn}
	mask.DrawImage(picture, op)

	if int(boxSize.W) > 0 && int(boxSize.H) > 0 {
		p.image = applyBevelShader(mask, DefaultBevelConfig)
		mask.Deallocate()
	} else {
		p.image = mask
	}
	p.ownsImage = true

	return p
}

func (p *Piece) SetEdgeType(e edge.Edge, t edge.EdgeType) {
	p.Geo.Edges[e] = t
}

func (p *Piece) GetEdgeType(e edge.Edge) edge.EdgeType {
	return p.Geo.Edges[e]
}

func (p *Piece) SetNeighbor(e edge.Edge, pieceId PieceId) {
	p.Neighbors[e] = pieceId
	p.hasNoNeighbors = p.Neighbors[edge.Top] == 0 && p.Neighbors[edge.Right] == 0 && p.Neighbors[edge.Bottom] == 0 && p.Neighbors[edge.Left] == 0
}

func (p *Piece) GetNeighbor(e edge.Edge) PieceId {
	return p.Neighbors[e]
}

// SetHitMask sets the alpha hit-test mask for the piece.
func (p *Piece) SetHitMask(mask *image.Alpha) {
	p.hitMask = mask
}

func (p *Piece) Contains(x, y int) bool {
	if p.hitMask == nil {
		return false
	}
	if x < p.Pos.X || x >= p.Pos.X+p.hitMask.Rect.Dx() ||
		y < p.Pos.Y || y >= p.Pos.Y+p.hitMask.Rect.Dy() {
		return false
	}

	return p.hitMask.Pix[(y-p.Pos.Y)*p.hitMask.Stride+x-p.Pos.X] > 0
}

func (p *Piece) Move(dx, dy int) {
	p.Pos.X += dx
	p.Pos.Y += dy
	if p.drawOpts == nil {
		p.drawOpts = &ebiten.DrawImageOptions{}
	}
	p.drawOpts.GeoM.Reset()
	p.drawOpts.GeoM.Translate(float64(p.Pos.X), float64(p.Pos.Y))
}

func (p *Piece) GetCenterBoxCoordinates() (int, int) {
	x, y := p.Pos.X, p.Pos.Y
	if p.Geo.Edges[edge.Left] > 0 {
		x += int(p.Geo.EdgeGeos[edge.Left].TabHeight)
	}

	if p.Geo.Edges[edge.Top] > 0 {
		y += int(p.Geo.EdgeGeos[edge.Top].TabHeight)
	}

	return x, y
}

func (p *Piece) Draw(screen *ebiten.Image) {
	screen.DrawImage(p.image, p.drawOpts)
}

// Dispose releases the piece's GPU image resources.
func (p *Piece) Dispose() {
	if p.image != nil {
		if p.ownsImage {
			p.image.Deallocate()
		}
		p.image = nil
	}
}

func (p *Piece) DrawWithTransform(screen *ebiten.Image, offsetX, offsetY, scale, originX, originY float64) {
	if offsetX == 0 && offsetY == 0 && scale == 1 {
		screen.DrawImage(p.image, p.drawOpts)
		return
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(p.Pos.X)+offsetX-originX, float64(p.Pos.Y)+offsetY-originY)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(originX, originY)
	screen.DrawImage(p.image, &op)
}
