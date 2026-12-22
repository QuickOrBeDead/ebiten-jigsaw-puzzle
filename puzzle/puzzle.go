package puzzle

import (
	"image"
	"math"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/edge"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/piece"

	"github.com/hajimehoshi/ebiten/v2"
)

type Puzzle struct {
	PieceCount         int
	pieceMap           map[piece.PieceId]*piece.Piece
	groupsMap          map[piece.GroupId]*piece.PieceGroup
	groupSlice         []*piece.PieceGroup
	activeGroup        piece.GroupId
	cachedImage        *ebiten.Image
	atlasImage         *ebiten.Image
	cacheValid         bool
	cacheDirtyRect     image.Rectangle
	totalSlotsCount    int
	completePercentage int
}

func NewPuzzle(pieces []*piece.Piece, groups []*piece.PieceGroup, rows, cols int) *Puzzle {
	groupsMap := make(map[piece.GroupId]*piece.PieceGroup, len(groups))
	for _, g := range groups {
		groupsMap[g.Id] = g
	}

	pieceMap := make(map[piece.PieceId]*piece.Piece, len(pieces))
	for _, p := range pieces {
		pieceMap[p.Id] = p
	}

	return &Puzzle{
		PieceCount:         len(pieces),
		pieceMap:           pieceMap,
		groupsMap:          groupsMap,
		groupSlice:         groups,
		cacheValid:         false,
		completePercentage: 0,
		totalSlotsCount:    len(pieces)*4 - ((rows + cols) * 2),
	}
}

func (puz *Puzzle) SetPieceBeingDragged(mx, my int) bool {
	for i := len(puz.groupSlice) - 1; i >= 0; i-- {
		g := puz.groupSlice[i]
		if g.Contains(mx, my) {
			g.BeginDrag(mx, my)
			puz.activeGroup = g.Id
			g.StartPickupTween()

			copy(puz.groupSlice[i:], puz.groupSlice[i+1:])

			puz.groupSlice[len(puz.groupSlice)-1] = g
			puz.invalidateCacheRect(g.ActiveBounds())
			return true
		}
	}
	return false
}

func (puz *Puzzle) MoveDraggedPiece(mx, my int) bool {
	if puz.activeGroup > 0 {
		if ag, ok := puz.groupsMap[puz.activeGroup]; ok {
			ag.ChangePosition(mx, my)
			return true
		}
	}
	return false
}

func (puz *Puzzle) HandleDraggedPieceSnapping(mx, my int) {
	if puz.activeGroup <= 0 {
		return
	}
	ag, ok := puz.groupsMap[puz.activeGroup]
	if !ok {
		return
	}

	var anchor *piece.PieceGroup
	var snapDX, snapDY int
	merged := false

	for {
		connectGroupId, dx, dy := ag.CheckPieceMerge(puz.pieceMap)
		if connectGroupId <= 0 {
			break
		}
		if _, ok := puz.groupsMap[connectGroupId]; !ok {
			break
		}

		if !merged {
			// Move the dragged group onto the stationary neighbor so the neighbor stays anchored.
			puz.mergeGroups(ag.Id, connectGroupId, -dx, -dy)
			puz.activeGroup = connectGroupId
			ag = puz.groupsMap[connectGroupId]
			anchor = ag
			snapDX, snapDY = -dx, -dy
			merged = true
		} else {
			// Absorb any additional matching neighbors into the anchor group.
			puz.mergeGroups(connectGroupId, ag.Id, dx, dy)
		}
	}

	if merged {
		anchor.UpdateBounds()
		anchor.UpdateConnectedSlotsCount()
		puz.updatePercentage()
		anchor.StartSnapTween(snapDX, snapDY)
		puz.invalidateCacheRect(anchor.ActiveBounds())
	}
}

// FirstPieceCenter returns the approximate center of a piece in the first group.
func (puz *Puzzle) FirstPieceCenter() (int, int, bool) {
	if len(puz.groupSlice) == 0 {
		return 0, 0, false
	}
	for _, p := range puz.groupSlice[0].Pieces {
		return p.Pos.X + int(p.Geo.BoxSize.W)/2, p.Pos.Y + int(p.Geo.BoxSize.H)/2, true
	}
	return 0, 0, false
}

func (puz *Puzzle) DropPuzzlePieces() bool {
	if puz.activeGroup > 0 {
		if ag, ok := puz.groupsMap[puz.activeGroup]; ok {
			ag.StartDropTween()
			puz.invalidateCacheRect(ag.ActiveBounds())
		}
		puz.activeGroup = 0
		puz.cacheValid = false
		return true
	}

	return false
}

// UpdateTweens advances any active piece-group animations and returns true if any are running.
func (puz *Puzzle) UpdateTweens(dt float64) bool {
	anyActive := false
	for _, g := range puz.groupSlice {
		if !g.HasActiveTweens() {
			continue
		}
		still := g.UpdateTweens(dt)
		if still {
			anyActive = true
		} else if g.Id != puz.activeGroup {
			puz.invalidateCacheRect(g.ActiveBounds())
		}
	}
	return anyActive
}

func (puz *Puzzle) GroupCount() int {
	return len(puz.groupsMap)
}

func (puz *Puzzle) IsSolved() bool {
	return puz.GroupCount() == 1
}

// FindHintPair returns two neighboring pieces that belong to different groups,
// preferring pieces in the largest existing group so hints build on current progress.
func (puz *Puzzle) FindHintPair() (*piece.Piece, *piece.Piece, bool) {
	if len(puz.groupSlice) <= 1 {
		return nil, nil, false
	}

	var bestA, bestB *piece.Piece
	bestSize := -1

	for _, g := range puz.groupSlice {
		gSize := len(g.Pieces)
		if gSize <= bestSize {
			continue
		}
		for _, p := range g.Pieces {
			for _, nid := range p.Neighbors {
				if nid == 0 {
					continue
				}
				neighbor, ok := puz.pieceMap[nid]
				if ok && neighbor.GroupId != p.GroupId {
					bestA = p
					bestB = neighbor
					bestSize = gSize
					break
				}
			}
			if bestSize == gSize {
				break
			}
		}
	}

	if bestA == nil || bestB == nil {
		return nil, nil, false
	}
	return bestA, bestB, true
}

// PinFirstPieceTopLeft moves the top-left piece (ID 1) to the top-left of the
// board mat and places its group first in groupSlice so automated snapping
// grows the solved group cleanly from the top-left.
func (puz *Puzzle) PinFirstPieceTopLeft() {
	p, ok := puz.pieceMap[1]
	if !ok {
		return
	}
	g, ok := puz.groupsMap[p.GroupId]
	if !ok {
		return
	}
	targetX := 80
	targetY := common.HeaderHeight + 30
	dx := targetX - p.Pos.X
	dy := targetY - p.Pos.Y
	if dx != 0 || dy != 0 {
		g.BeginDrag(0, 0)
		g.ChangePosition(dx, dy)
	}
	for i, grp := range puz.groupSlice {
		if grp.Id == g.Id {
			if i > 0 {
				copy(puz.groupSlice[1:i+1], puz.groupSlice[:i])
				puz.groupSlice[0] = g
			}
			break
		}
	}
	puz.cacheValid = false
}

// FindSnapMove selects two neighboring pieces in different groups, brings the
// smaller piece's group to the front, and returns drag start/target coordinates
// that snap them together.
func (puz *Puzzle) FindSnapMove() (startX, startY, targetX, targetY int, ok bool) {
	a, b, found := puz.FindHintPair()
	if !found {
		return 0, 0, 0, 0, false
	}

	ax, ay := a.GetCenterBoxCoordinates()
	bx, by := b.GetCenterBoxCoordinates()

	var wantBX, wantBY int
	matched := false
	for ni, nid := range a.Neighbors {
		if nid != b.Id {
			continue
		}
		switch edge.Edge(ni) {
		case edge.Top:
			wantBX, wantBY = ax, ay-int(b.Geo.Size.H)
		case edge.Right:
			wantBX, wantBY = ax+int(a.Geo.Size.W), ay
		case edge.Bottom:
			wantBX, wantBY = ax, ay+int(a.Geo.Size.H)
		case edge.Left:
			wantBX, wantBY = ax-int(b.Geo.Size.W), ay
		}
		matched = true
		break
	}
	if !matched {
		return 0, 0, 0, 0, false
	}

	puz.BringGroupToFront(b.GroupId)
	startX = bx + int(b.Geo.Size.W)/2
	startY = by + int(b.Geo.Size.H)/2
	targetX = startX + (wantBX - bx)
	targetY = startY + (wantBY - by)
	return startX, startY, targetX, targetY, true
}

// BringGroupToFront moves the specified group to the end of groupSlice so it
// renders and hit-tests above all other groups.
func (puz *Puzzle) BringGroupToFront(groupId piece.GroupId) {
	for i, g := range puz.groupSlice {
		if g.Id == groupId {
			if i == len(puz.groupSlice)-1 {
				return
			}
			copy(puz.groupSlice[i:], puz.groupSlice[i+1:])
			puz.groupSlice[len(puz.groupSlice)-1] = g
			puz.cacheValid = false
			return
		}
	}
}

func (p *Puzzle) GetCompletePercentage() int {
	return p.completePercentage
}

func (puz *Puzzle) invalidateCacheRect(r image.Rectangle) {
	puz.cacheValid = false
	puz.cacheDirtyRect = puz.cacheDirtyRect.Union(r)
}

func (puz *Puzzle) IsCacheValid() bool {
	return puz.cacheValid
}

func (puz *Puzzle) CachedImage() *ebiten.Image {
	return puz.cachedImage
}

// UpdateStaticCache refreshes puz.cachedImage if invalid and returns the screen-space
// rectangle affected by the cache change.
func (puz *Puzzle) UpdateStaticCache() image.Rectangle {
	if puz.cachedImage == nil {
		puz.cachedImage = ebiten.NewImage(common.ScreenWidth, common.ScreenHeight)
		puz.cacheValid = false
		puz.cacheDirtyRect = image.Rectangle{}
	}
	if !puz.cacheValid {
		dirty := puz.cacheDirtyRect.Intersect(puz.cachedImage.Bounds())
		if !dirty.Empty() {
			if sub := common.SubImageClamped(puz.cachedImage, dirty); sub != nil {
				sub.Clear()
				for _, g := range puz.groupSlice {
					if (puz.activeGroup == 0 || g.Id != puz.activeGroup) && !g.HasActiveTweens() && g.ActiveBounds().Overlaps(dirty) {
						g.Draw(sub)
					}
				}
			}
		} else {
			puz.cachedImage.Clear()
			for _, g := range puz.groupSlice {
				if (puz.activeGroup == 0 || g.Id != puz.activeGroup) && !g.HasActiveTweens() {
					g.Draw(puz.cachedImage)
				}
			}
		}
		puz.cacheValid = true
	}
	dirty := puz.cacheDirtyRect
	puz.cacheDirtyRect = image.Rectangle{}
	return dirty
}

// HasActiveDraw returns true if a group is currently dragged or animating.
func (puz *Puzzle) HasActiveDraw() bool {
	if puz.activeGroup > 0 {
		return true
	}
	for _, g := range puz.groupSlice {
		if g.HasActiveTweens() {
			return true
		}
	}
	return false
}

// ActiveDrawBounds returns the union of screen-space bounds for the dragged group
// and any tweening groups.
func (puz *Puzzle) ActiveDrawBounds() image.Rectangle {
	var rect image.Rectangle
	for _, g := range puz.groupSlice {
		if g.Id == puz.activeGroup || g.HasActiveTweens() {
			rect = rect.Union(g.ActiveBounds())
		}
	}
	return rect
}

// DrawStatic updates and draws the cached stationary puzzle groups.
func (puz *Puzzle) DrawStatic(screen *ebiten.Image) {
	if puz.cachedImage == nil {
		puz.cachedImage = ebiten.NewImage(common.ScreenWidth, common.ScreenHeight)
	}

	if !puz.cacheValid {
		puz.cachedImage.Clear()
		for _, g := range puz.groupSlice {
			if (puz.activeGroup == 0 || g.Id != puz.activeGroup) && !g.HasActiveTweens() {
				g.Draw(puz.cachedImage)
			}
		}
		puz.cacheValid = true
	}

	screen.DrawImage(puz.cachedImage, nil)
}

// DrawActive draws only the currently dragged group and any tweening groups.
func (puz *Puzzle) DrawActive(screen *ebiten.Image) {
	for _, g := range puz.groupSlice {
		if g.HasActiveTweens() && g.Id != puz.activeGroup {
			g.Draw(screen)
		}
	}

	if puz.activeGroup > 0 {
		if ag, ok := puz.groupsMap[puz.activeGroup]; ok {
			ag.DrawShadow(screen)
			ag.Draw(screen)
		}
	}
}

func (puz *Puzzle) Draw(screen *ebiten.Image) {
	puz.DrawStatic(screen)
	puz.DrawActive(screen)
}

func (puz *Puzzle) mergeGroups(sourceId, targetId piece.GroupId, translateX, translateY int) {
	s := puz.groupsMap[sourceId]
	t := puz.groupsMap[targetId]

	for _, p := range s.Pieces {
		p.GroupId = targetId
		p.Move(translateX, translateY)

		t.MergePath(p)
	}

	puz.invalidateCacheRect(s.ActiveBounds())
	t.ResetNeighbors(puz.pieceMap, s.Pieces)
	t.Pieces = append(t.Pieces, s.Pieces...)
	s.Pieces = nil
	s.DisposeShadow()
	s.DisposeGroupImage()

	puz.deleteGroup(sourceId)
}

// SetAtlasImage attaches the shared piece texture atlas so Dispose releases it.
func (puz *Puzzle) SetAtlasImage(atlas *ebiten.Image) {
	puz.atlasImage = atlas
}

// Dispose releases all GPU images owned by the puzzle and its piece groups.
func (puz *Puzzle) Dispose() {
	if puz.cachedImage != nil {
		puz.cachedImage.Deallocate()
		puz.cachedImage = nil
	}
	puz.cacheValid = false
	for _, g := range puz.groupSlice {
		if g != nil {
			g.Dispose()
		}
	}
	if puz.atlasImage != nil {
		puz.atlasImage.Deallocate()
		puz.atlasImage = nil
	}
	puz.groupSlice = nil
	puz.groupsMap = nil
	puz.pieceMap = nil
	puz.activeGroup = 0
}

func (puz *Puzzle) deleteGroup(sourceId piece.GroupId) {
	delete(puz.groupsMap, sourceId)
	w := 0
	for _, g := range puz.groupSlice {
		if g.Id != sourceId {
			puz.groupSlice[w] = g
			w++
		}
	}
	puz.groupSlice = puz.groupSlice[:w]
}

func (puz *Puzzle) updatePercentage() {
	connectedSlotsCount := 0
	for _, g := range puz.groupSlice {
		connectedSlotsCount += g.ConnectedSlotsCount
	}

	puz.completePercentage = int(math.Floor(float64(connectedSlotsCount) / float64(puz.totalSlotsCount) * 100))
}
