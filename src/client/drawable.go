package client

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	// GAME.EXE 0049A8E0 allocates the grid and 0049AA00 indexes its 128-pixel cells.
	drawableSpatialGridSide = 47
	DrawableSpatialCellSize = 128
	// GAME.EXE 0049AAAB and 0049AABB bound the coordinates passed to the grid.
	DrawableWorldLimit = 0x1700
	// GAME.EXE 0049AAC6 uses this coordinate for both axes on an invalid move.
	drawableFallbackCoordinate = 50
)

const (
	WorldDrawableQueueLimit_4756B4 = 8192 // GAME.EXE 004756B4 bounds the world sprite queue.
	LayerDrawableQueueLimit_475577 = 512  // GAME.EXE 00475577, 004755AA, and 004755DD bound the other sprite queues.
	WallDrawQueueLimit_4754C5      = 256  // GAME.EXE 004754C5, 00475B66, and 00475B8A bound the wall queues.
)

func (c *Client) InitDrawableLists() {
	c.DrawableQueue = make([]*Drawable, 0, WorldDrawableQueueLimit_4756B4)
	c.PreWallDrawables = make([]*Drawable, 0, LayerDrawableQueueLimit_475577)
	c.PreFloorDrawables = make([]*Drawable, 0, LayerDrawableQueueLimit_475577)
	c.OverlayDrawables = make([]*Drawable, 0, LayerDrawableQueueLimit_475577)

	c.BackWalls = make([]*server.Wall, 0, WallDrawQueueLimit_4754C5)
	c.FrontWalls = make([]*server.Wall, 0, WallDrawQueueLimit_4754C5)
	c.DepthSortedWalls = make([]*server.Wall, 0, WallDrawQueueLimit_4754C5)
}

func (c *Client) FreeDrawableLists() {
	c.DrawableQueue = nil
	c.PreWallDrawables = nil
	c.PreFloorDrawables = nil
	c.OverlayDrawables = nil

	c.BackWalls = nil
	c.FrontWalls = nil
	c.DepthSortedWalls = nil
}

// AppendDepthSortedWall retains the first walls admitted by GAME.EXE 004754C0.
func (c *Client) AppendDepthSortedWall(w *server.Wall) {
	if len(c.DepthSortedWalls) < WallDrawQueueLimit_4754C5 {
		c.DepthSortedWalls = append(c.DepthSortedWalls, w)
	}
}

// LinkDrawableThing_44D0C0 looks up a thing type, initializes its drawable and
// schedules its expiry when LIFETIME is set. The GAME.EXE entry is at PE32 file
// offset 0x04D0C0.
func (c *Client) LinkDrawableThing_44D0C0(drawable *Drawable, typeIndex int) int {
	typ := c.Things.TypeByInd(typeIndex)
	if typ == nil {
		return 0
	}
	drawable.LinkType(typeIndex, typ)
	if typ.LifetimeFrames != 0 {
		c.Objs.ScheduleDrawableExpiry_49B950(drawable, int(typ.LifetimeFrames))
	}
	return 1
}

// SetDrawablePosition_49AA90 records the previous position and frame before
// relocating the drawable. GAME.EXE starts at PE32 file offset 0x09AA90.
func (c *Client) SetDrawablePosition_49AA90(drawable *Drawable, worldX, worldY int) {
	drawable.PreviousPositionX = uint32(drawable.WorldPosition.X)
	drawable.PreviousPositionY = uint32(drawable.WorldPosition.Y)
	if worldX < 0 || worldX >= DrawableWorldLimit || worldY < 0 || worldY >= DrawableWorldLimit {
		worldX = drawableFallbackCoordinate
		worldY = drawableFallbackCoordinate
		if !drawable.Flags().Has(object.FlagTransient) {
			c.Objs.LinkEvictableDrawable_45A110(drawable)
		}
	}
	drawable.WorldPosition.X = worldX
	drawable.PreviousPositionFrame = drawable.PositionUpdateFrame
	drawable.WorldPosition.Y = worldY
	drawable.PositionUpdateFrame = c.Server.Frame()
	c.Objs.UpdateDrawableSpatialCell_49AA00(drawable)
}

// ExtrapolateSimpleAndComplexDrawables_45A750 is the standalone PE32 pass.
// player is the local drawable cached at 00852980 on entry. A signed shift
// rounds negative odd steps down, unlike integer division by two.
func (c *Client) ExtrapolateSimpleAndComplexDrawables_45A750(player *Drawable) {
	for dr := c.Objs.FirstDrawable_45A060(); dr != nil; dr = dr.NextDrawable {
		if dr.ObjClass&(object.ClassSimple|object.ClassComplex) == 0 {
			continue
		}
		x, y := int32(dr.WorldPosition.X), int32(dr.WorldPosition.Y)
		if dr.PreviousPositionX == 0 {
			dr.PreviousPositionX, dr.PreviousPositionY = uint32(x), uint32(y)
			continue
		}
		dx := (x - int32(dr.PreviousPositionX)) >> 1
		dy := (y - int32(dr.PreviousPositionY)) >> 1
		if dx < -10 || dx > 10 || dy < -10 || dy > 10 {
			continue
		}
		if dx >= -1 && dx <= 1 {
			dx = 0
		}
		if dy >= -1 && dy <= 1 {
			dy = 0
		}
		// Even a stationary sample advances the frame and spatial links.
		dr.LastNetworkUpdateFrame = c.Server.Frame()
		c.SetDrawablePosition_49AA90(dr, int(x+dx), int(y+dy))
		if dr == player && (dx != 0 || dy != 0) {
			c.UpdateCameraCenter_435600(dr.WorldPosition.X, dr.WorldPosition.Y)
		}
	}
}

func (c *Client) DeactivateDrawable_45A9A0(drawable *Drawable) {
	//c.Objs.Ext.Delete(drawable)
	drawable.ObjFlags &^= object.FlagActive
}

type clientDrawables struct {
	c   *Client
	Ext clientDrawablesExt

	Alloc                       alloc.ClassT[Drawable] // GAME.EXE 006D3DD4.
	Count                       int                    // GAME.EXE 006D3DD0.
	DrawableHead_6D3DC0         *Drawable
	SightOccluderHead_6D3DBC    *Drawable
	evictableHead_6D3DC8        *Drawable     // GAME.EXE 0045A13A publishes the newest eviction candidate.
	EvictableTail_6D3DCC        *Drawable     // GAME.EXE 0045A147 sets the oldest eviction candidate.
	updateListHead_712984       *Drawable     // GAME.EXE 0049BCB4 stores the head, 0049BD40 reads it.
	playerListHead_6D3DDC       *Drawable     // GAME.EXE 00459EFA stores the head, 0045A000 reads it.
	minimapListHead_6D3DD8      *Drawable     // GAME.EXE 00459E18 stores the head, 00459EB0 reads it.
	OffscreenCleanupHead_712944 *Drawable     // GAME.EXE 0049BADA stores the head, 0049BB41 reads it.
	ExpiryHead_712940           *Drawable     // GAME.EXE 0049B990 stores the first expiry, 0049BA70 reads it.
	AmbientLoopListHead_6D3DC4  *Drawable     // GAME.EXE 00459F6A sets the head, 0045A090 reads it.
	SpatialCells_7122AC         [][]*Drawable // PE32 grid pointer assigned by 0049A8F8. Indexed by column, then row.
	SpatialGridSide_7122B0      int           // PE32 cells per axis set by 0049A8E6.
	freeSpatialCellHeads        func()
	LoadError                   bool
}

func (c *clientDrawables) New() *Drawable {
	dr := c.Alloc.NewObject()
	if dr == nil {
		return nil
	}
	dr.clientHandle = c.c.handle
	return dr
}

func (c *clientDrawables) init(cli *Client) {
	c.c = cli
}

func (c *clientDrawables) Init(cnt int) {
	c.Alloc = alloc.NewClassT("drawableClass", Drawable{}, cnt)
	c.initAllocator()
}

// InitHigh selects high foreign addresses for drawable pointer fixtures.
// Ordinary Init continues to allocate its native records on the C heap.
func (c *clientDrawables) InitHigh(cnt int) {
	c.Alloc = alloc.NewClassTHigh("drawableClass", Drawable{}, cnt)
	c.initAllocator()
}

func (c *clientDrawables) initAllocator() {
	c.initDrawableSpatialGrid_49A8E0()
	c.Ext.init(c)
}

func (c *clientDrawables) Free() {
	c.Ext.free()
	c.freeDrawableSpatialGrid_49A950()
	c.Alloc.Free()
	c.DrawableHead_6D3DC0 = nil
	c.SightOccluderHead_6D3DBC = nil
	c.evictableHead_6D3DC8 = nil
	c.EvictableTail_6D3DCC = nil
	c.Count = 0
}

func (c *Client) MarkDrawableLoadError_4356E0() {
	c.Objs.LoadError = true
}

// initDrawableSpatialGrid_49A8E0 allocates one zeroed head per tile cell,
// grouped by column. GAME.EXE PE32 file offset 0x09A8E0.
func (c *clientDrawables) initDrawableSpatialGrid_49A8E0() {
	const side = drawableSpatialGridSide
	// Drawable records keep cell head addresses, so the heads live in native storage too.
	heads, free := alloc.Make([]*Drawable(nil), side*side)
	c.freeSpatialCellHeads = free
	c.SpatialGridSide_7122B0 = side
	c.SpatialCells_7122AC = make([][]*Drawable, side)
	for column := range c.SpatialCells_7122AC {
		start, end := column*side, (column+1)*side
		c.SpatialCells_7122AC[column] = heads[start:end:end]
	}
}

// freeDrawableSpatialGrid_49A950 releases the column table. GAME.EXE PE32
// file offset 0x09A950. Go also resets the side so queries on a closed grid
// have no cells to visit.
func (c *clientDrawables) freeDrawableSpatialGrid_49A950() {
	c.SpatialCells_7122AC = nil
	c.SpatialGridSide_7122B0 = 0
	if c.freeSpatialCellHeads != nil {
		c.freeSpatialCellHeads()
		c.freeSpatialCellHeads = nil
	}
}

func (c *clientDrawables) FirstDrawable_45A060() *Drawable {
	return c.DrawableHead_6D3DC0
}

// The mask is tested at PE32 +0x78 (flags). The class word is at +0x70.
func (c *clientDrawables) firstPendingDrawable_45A0C0() *Drawable {
	return pendingDrawableFrom(c.DrawableHead_6D3DC0)
}

func (dr *Drawable) nextPendingDrawable_45A0E0() *Drawable {
	return pendingDrawableFrom(dr.NextDrawable)
}

func pendingDrawableFrom(dr *Drawable) *Drawable {
	for ; dr != nil; dr = dr.NextDrawable {
		if dr.ObjFlags.Has(object.FlagPending) {
			return dr
		}
	}
	return nil
}

func (c *clientDrawables) AllDrawables() []*Drawable {
	var out []*Drawable
	for dr := c.DrawableHead_6D3DC0; dr != nil; dr = dr.NextDrawable {
		out = append(out, dr)
	}
	return out
}

func (c *clientDrawables) FirstSightOccluder_45A030() *Drawable {
	return c.SightOccluderHead_6D3DBC
}

// FirstUpdatingDrawable_49BD40 reads the update-list head at 0x712984.
// GAME.EXE PE32 file offset 0x09BD40.
func (c *clientDrawables) FirstUpdatingDrawable_49BD40() *Drawable {
	return c.updateListHead_712984
}

func (c *clientDrawables) FirstAmbientLoopDrawable_45A090() *Drawable {
	return c.AmbientLoopListHead_6D3DC4
}

// FirstMinimapDrawable_459EB0 reads the marker-list head at 0x6D3DD8.
// GAME.EXE PE32 file offset 0x059EB0.
func (c *clientDrawables) FirstMinimapDrawable_459EB0() *Drawable {
	return c.minimapListHead_6D3DD8
}

// FirstPlayerDrawable_45A000 reads the player-list head at 0x6D3DDC.
// GAME.EXE PE32 file offset 0x05A000.
func (c *clientDrawables) FirstPlayerDrawable_45A000() *Drawable {
	return c.playerListHead_6D3DDC
}

// LinkEvictableDrawable_45A110 adds the newest evictable drawable at the head.
// GAME.EXE PE32 file offset 0x05A110.
func (c *clientDrawables) LinkEvictableDrawable_45A110(drawable *Drawable) {
	drawable.PreviousEvictableDrawable = nil
	drawable.NextEvictableDrawable = c.evictableHead_6D3DC8
	if c.evictableHead_6D3DC8 != nil {
		c.evictableHead_6D3DC8.PreviousEvictableDrawable = drawable
	} else {
		c.EvictableTail_6D3DCC = drawable
	}
	c.evictableHead_6D3DC8 = drawable
	drawable.ObjFlags |= object.FlagTransient
}

// UnlinkEvictableDrawable_45A160 clears membership and preserves the original
// previous and next fields on the removed record. GAME.EXE file offset 0x05A160.
func (c *clientDrawables) UnlinkEvictableDrawable_45A160(drawable *Drawable) {
	if !drawable.Flags().Has(object.FlagTransient) {
		return
	}
	if previous := drawable.PreviousEvictableDrawable; previous != nil {
		previous.NextEvictableDrawable = drawable.NextEvictableDrawable
	} else {
		c.evictableHead_6D3DC8 = drawable.NextEvictableDrawable
	}
	if next := drawable.NextEvictableDrawable; next != nil {
		next.PreviousEvictableDrawable = drawable.PreviousEvictableDrawable
	} else {
		c.EvictableTail_6D3DCC = drawable.PreviousEvictableDrawable
	}
	drawable.ObjFlags &^= object.FlagTransient
}

// LinkUpdatingDrawable_49BC80 prepends a drawable once to the callback list.
// GAME.EXE starts at PE32 file offset 0x09BC80.
func (c *clientDrawables) LinkUpdatingDrawable_49BC80(drawable *Drawable) {
	if drawable.InClientUpdateList != 0 {
		return
	}
	drawable.PreviousUpdatingDrawable = nil
	drawable.NextUpdatingDrawable = c.updateListHead_712984
	if c.updateListHead_712984 != nil {
		c.updateListHead_712984.PreviousUpdatingDrawable = drawable
	}
	c.updateListHead_712984 = drawable
	drawable.InClientUpdateList = 1
}

// UnlinkUpdatingDrawable_49BCD0 splices a linked drawable out of the update
// list and clears its membership word. GAME.EXE PE32 file offset 0x09BCD0.
func (c *clientDrawables) UnlinkUpdatingDrawable_49BCD0(drawable *Drawable) {
	if drawable.InClientUpdateList == 0 {
		return
	}
	if previous := drawable.PreviousUpdatingDrawable; previous != nil {
		previous.NextUpdatingDrawable = drawable.NextUpdatingDrawable
	} else {
		c.updateListHead_712984 = drawable.NextUpdatingDrawable
	}
	if next := drawable.NextUpdatingDrawable; next != nil {
		next.PreviousUpdatingDrawable = drawable.PreviousUpdatingDrawable
	}
	drawable.InClientUpdateList = 0
}

// LinkOffscreenCleanupDrawable_49BAB0 prepends a drawable for removal when it
// leaves the rendered scene. GAME.EXE starts at PE32 file offset 0x09BAB0.
func (c *clientDrawables) LinkOffscreenCleanupDrawable_49BAB0(drawable *Drawable) {
	drawable.PreviousOffscreenCleanup = nil
	drawable.NextOffscreenCleanup = c.OffscreenCleanupHead_712944
	if c.OffscreenCleanupHead_712944 != nil {
		c.OffscreenCleanupHead_712944.PreviousOffscreenCleanup = drawable
	}
	c.OffscreenCleanupHead_712944 = drawable
	drawable.ObjFlags |= object.FlagSightDestroy
}

// UnlinkOffscreenCleanupDrawable_49BAF0 removes the drawable from the
// offscreen cleanup list when its flag is set. GAME.EXE file offset 0x09BAF0.
func (c *clientDrawables) UnlinkOffscreenCleanupDrawable_49BAF0(drawable *Drawable) {
	if !drawable.Flags().Has(object.FlagSightDestroy) {
		return
	}
	if previous := drawable.PreviousOffscreenCleanup; previous != nil {
		previous.NextOffscreenCleanup = drawable.NextOffscreenCleanup
	} else {
		c.OffscreenCleanupHead_712944 = drawable.NextOffscreenCleanup
	}
	if next := drawable.NextOffscreenCleanup; next != nil {
		next.PreviousOffscreenCleanup = drawable.PreviousOffscreenCleanup
	}
	drawable.ObjFlags &^= object.FlagSightDestroy
}

// LinkAmbientLoopDrawable_459F40 prepends an emitter to the ambient loop list.
// The GAME.EXE entry is at PE32 file offset 0x059F40.
func (c *clientDrawables) LinkAmbientLoopDrawable_459F40(source *Drawable) {
	source.NextAmbientLoopDrawable = c.AmbientLoopListHead_6D3DC4
	source.PreviousAmbientLoopDrawable = nil
	if c.AmbientLoopListHead_6D3DC4 != nil {
		c.AmbientLoopListHead_6D3DC4.PreviousAmbientLoopDrawable = source
	}
	c.AmbientLoopListHead_6D3DC4 = source
}

// RemoveMinimapMarkerReasons_459E30 unlinks the drawable when its last reason
// is cleared. The GAME.EXE entry is at PE32 file offset 0x059E30.
func (c *clientDrawables) RemoveMinimapMarkerReasons_459E30(drawable *Drawable, reasons uint8) {
	if !drawable.Flags().Has(object.FlagMarked) {
		return
	}
	drawable.MinimapMarkerReasons &^= reasons
	if drawable.MinimapMarkerReasons != 0 {
		return
	}
	if next := drawable.NextMinimapDrawable; next != nil {
		next.PreviousMinimapDrawable = drawable.PreviousMinimapDrawable
	}
	if previous := drawable.PreviousMinimapDrawable; previous != nil {
		previous.NextMinimapDrawable = drawable.NextMinimapDrawable
	} else {
		c.minimapListHead_6D3DD8 = drawable.NextMinimapDrawable
	}
	drawable.ObjFlags &^= object.FlagMarked
}

// AddMinimapMarkerReasons_459DD0 combines the reasons and links the first
// marker for a drawable. The GAME.EXE entry is at PE32 file offset 0x059DD0.
func (c *clientDrawables) AddMinimapMarkerReasons_459DD0(drawable *Drawable, reasons uint8) {
	if drawable == nil {
		return
	}
	drawable.MinimapMarkerReasons |= reasons
	if drawable.Flags().Has(object.FlagMarked) {
		return
	}
	for existing := c.FirstMinimapDrawable_459EB0(); existing != nil; existing = existing.NextMinimapDrawable_459EC0(existing) {
		// A drawable may already be linked when hosting a Solo map in Arena mode.
		if drawable == existing {
			drawable.ObjFlags |= object.FlagMarked
			return
		}
	}
	oldHead := c.minimapListHead_6D3DD8
	drawable.PreviousMinimapDrawable = nil
	drawable.NextMinimapDrawable = oldHead
	if oldHead != nil {
		oldHead.PreviousMinimapDrawable = drawable
	}
	c.minimapListHead_6D3DD8 = drawable
	drawable.ObjFlags |= object.FlagMarked
}

// CancelDrawableExpiry_49BA10 splices out the drawable when its expiry frame
// is nonzero and clears the deadline. GAME.EXE PE32 file offset 0x09BA10.
func (c *clientDrawables) CancelDrawableExpiry_49BA10(drawable *Drawable) {
	if drawable.ExpiryFrame == 0 {
		return
	}
	if previous := drawable.PreviousExpiringDrawable; previous != nil {
		previous.NextExpiringDrawable = drawable.NextExpiringDrawable
	} else {
		c.ExpiryHead_712940 = drawable.NextExpiringDrawable
	}
	if next := drawable.NextExpiringDrawable; next != nil {
		next.PreviousExpiringDrawable = drawable.PreviousExpiringDrawable
	}
	drawable.ExpiryFrame = 0
}

// ScheduleDrawableExpiry_49B950 inserts by unsigned expiry frame, ahead of
// existing entries at the same frame. GAME.EXE starts at file offset 0x09B950.
func (c *clientDrawables) ScheduleDrawableExpiry_49B950(drawable *Drawable, lifetimeFrames int) {
	if drawable.ExpiryFrame != 0 {
		c.CancelDrawableExpiry_49BA10(drawable)
	}
	expiryFrame := c.c.Server.Frame() + uint32(lifetimeFrames)
	drawable.ExpiryFrame = expiryFrame
	if c.ExpiryHead_712940 == nil {
		drawable.NextExpiringDrawable = nil
		drawable.PreviousExpiringDrawable = nil
		c.ExpiryHead_712940 = drawable
		return
	}

	var last *Drawable
	for queued := c.ExpiryHead_712940; queued != nil; queued = queued.NextExpiringDrawable {
		if queued.ExpiryFrame >= expiryFrame {
			drawable.NextExpiringDrawable = queued
			drawable.PreviousExpiringDrawable = queued.PreviousExpiringDrawable
			if previous := queued.PreviousExpiringDrawable; previous != nil {
				previous.NextExpiringDrawable = drawable
			} else {
				c.ExpiryHead_712940 = drawable
			}
			queued.PreviousExpiringDrawable = drawable
			return
		}
		last = queued
	}
	last.NextExpiringDrawable = drawable
	drawable.NextExpiringDrawable = nil
	drawable.PreviousExpiringDrawable = last
}

func (c *clientDrawables) ByNetCode(code uint16) *Drawable {
	return c.ByNetCode32(uint32(code))
}

func (c *clientDrawables) ByNetCode32(code uint32) *Drawable {
	id := int(code &^ 0x8000)
	if code&0x8000 != 0 {
		return c.ByNetCodeStatic(id)
	}
	return c.ByNetCodeDynamic(id)
}

func (c *clientDrawables) ByNetCodeStatic(id int) *Drawable {
	for dr := c.DrawableHead_6D3DC0; dr != nil; dr = dr.NextDrawable {
		if dr.Class()&0x20400000 != 0 && dr.NetCode32 == uint32(id) {
			return dr
		}
	}
	return nil
}

func (c *clientDrawables) ByNetCodeDynamic(id int) *Drawable {
	for dr := c.DrawableHead_6D3DC0; dr != nil; dr = dr.NextDrawable {
		if dr.Class()&0x20400000 == 0 && dr.NetCode32 == uint32(id) {
			return dr
		}
	}
	return nil
}

// MatchesActivePlayerNetCode_45A630 compares the drawable's DWORD code to
// the active roster in slot order. GAME.EXE PE32 file offset 0x05A630.
func (c *clientDrawables) MatchesActivePlayerNetCode_45A630(drawable *Drawable) bool {
	for player := c.c.Server.Players.First(); player != nil; player = c.c.Server.Players.Next(player) {
		if drawable.NetCode32 == player.NetCodeVal {
			return true
		}
	}
	return false
}

// Deprecated: Use MatchesActivePlayerNetCode_45A630.
func (c *clientDrawables) IsPlayer(drawable *Drawable) bool {
	return c.MatchesActivePlayerNetCode_45A630(drawable)
}

// LinkPlayerDrawable_459ED0 prepends to the renderable player list.
// The GAME.EXE entry is at PE32 file offset 0x059ED0.
func (c *clientDrawables) LinkPlayerDrawable_459ED0(drawable *Drawable) {
	drawable.NextPlayerDrawable = c.playerListHead_6D3DDC
	drawable.PreviousPlayerDrawable = nil
	if c.playerListHead_6D3DDC != nil {
		c.playerListHead_6D3DDC.PreviousPlayerDrawable = drawable
	}
	c.playerListHead_6D3DDC = drawable
}

// UnlinkPlayerDrawable_459F00 splices the player out of the renderable list.
// GAME.EXE PE32 file offset 0x059F00.
func (c *clientDrawables) UnlinkPlayerDrawable_459F00(drawable *Drawable) {
	if next := drawable.NextPlayerDrawable; next != nil {
		next.PreviousPlayerDrawable = drawable.PreviousPlayerDrawable
	}
	if previous := drawable.PreviousPlayerDrawable; previous != nil {
		previous.NextPlayerDrawable = drawable.NextPlayerDrawable
	} else {
		c.playerListHead_6D3DDC = drawable.NextPlayerDrawable
	}
}

// UnlinkDrawableSpatialCell_49A9B0 splices the drawable out and clears its
// reference to the owning cell head. GAME.EXE PE32 file offset 0x09A9B0.
func (c *clientDrawables) UnlinkDrawableSpatialCell_49A9B0(drawable *Drawable) {
	if previous := drawable.PreviousInSpatialCell; previous != nil {
		previous.NextInSpatialCell = drawable.NextInSpatialCell
	} else if drawable.SpatialCellHeadSlot != nil {
		*drawable.SpatialCellHeadSlot = drawable.NextInSpatialCell
	}
	if next := drawable.NextInSpatialCell; next != nil {
		next.PreviousInSpatialCell = drawable.PreviousInSpatialCell
	}
	drawable.SpatialCellHeadSlot = nil
}

// UpdateDrawableSpatialCell_49AA00 prepends the drawable to the cell given by
// signed coordinate division. GAME.EXE PE32 file offset 0x09AA00.
func (c *clientDrawables) UpdateDrawableSpatialCell_49AA00(drawable *Drawable) {
	position := drawable.Pos()
	column := position.X / DrawableSpatialCellSize
	row := position.Y / DrawableSpatialCellSize

	if drawable.SpatialCellHeadSlot != nil {
		c.UnlinkDrawableSpatialCell_49A9B0(drawable)
	}

	drawable.PreviousInSpatialCell = nil

	if column < 0 || column >= len(c.SpatialCells_7122AC) {
		return
	}
	columnCells := c.SpatialCells_7122AC[column]
	if row < 0 || row >= len(columnCells) {
		return
	}
	cellHeadSlot := &columnCells[row]
	oldCellHead := *cellHeadSlot
	drawable.NextInSpatialCell = oldCellHead
	if oldCellHead != nil {
		oldCellHead.PreviousInSpatialCell = drawable
	}
	*cellHeadSlot = drawable
	drawable.SpatialCellHeadSlot = cellHeadSlot
}

// ForEachDrawableInRect_49AB00 visits the cells intersected by the supplied
// bounds in row, column and linked-list order. Each end cell is inclusive.
// GAME.EXE PE32 file offset 0x09AB00.
func (c *clientDrawables) ForEachDrawableInRect_49AB00(worldBounds image.Rectangle, visit func(drawable *Drawable)) {
	if visit == nil {
		return
	}
	minColumn := worldBounds.Min.X / DrawableSpatialCellSize
	if minColumn < 0 {
		minColumn = 0
	}
	minRow := worldBounds.Min.Y / DrawableSpatialCellSize
	if minRow < 0 {
		minRow = 0
	}
	maxColumn := worldBounds.Max.X / DrawableSpatialCellSize
	if maxColumn >= c.SpatialGridSide_7122B0 {
		maxColumn = c.SpatialGridSide_7122B0 - 1
	}
	maxRow := worldBounds.Max.Y / DrawableSpatialCellSize
	if maxRow >= c.SpatialGridSide_7122B0 {
		maxRow = c.SpatialGridSide_7122B0 - 1
	}
	for row := minRow; row <= maxRow; row++ {
		for column := minColumn; column <= maxColumn; column++ {
			for drawable := c.SpatialCells_7122AC[column][row]; drawable != nil; drawable = drawable.NextSpatialDrawable() {
				visit(drawable)
			}
		}
	}
}

// findDrawableByCodeInNeighboringCells_49AD20 searches the 3x3 neighborhood
// in row-major order. The stored code includes all 32 bits.
func (c *clientDrawables) findDrawableByCodeInNeighboringCells_49AD20(point image.Point, code uint32) *Drawable {
	x := int(int32(point.X)) / DrawableSpatialCellSize
	y := int(int32(point.Y)) / DrawableSpatialCellSize
	last := c.SpatialGridSide_7122B0 - 1
	for row := max(0, y-1); row <= min(last, y+1); row++ {
		for col := max(0, x-1); col <= min(last, x+1); col++ {
			for dr := c.SpatialCells_7122AC[col][row]; dr != nil; dr = dr.NextSpatialDrawable() {
				if dr.NetCode32 == code {
					return dr
				}
			}
		}
	}
	return nil
}

// FindNearestVisibleDrawable_49ABF0 selects the first visible drawable at the
// shortest distance strictly inside the radius. GAME.EXE starts at PE32 file
// offset 0x09ABF0 and compares the wrapped distance and radius as signed DWORDs.
func (c *clientDrawables) FindNearestVisibleDrawable_49ABF0(worldPoint image.Point, radius int, visible func(*Drawable) bool) *Drawable {
	worldX, worldY, searchRadius := int32(worldPoint.X), int32(worldPoint.Y), int32(radius)
	worldBounds := image.Rectangle{
		Min: image.Pt(int(worldX-searchRadius), int(worldY-searchRadius)),
		Max: image.Pt(int(worldX+searchRadius), int(worldY+searchRadius)),
	}
	radiusSquared := searchRadius * searchRadius
	nearestDistanceSquared := int32(999_999_999) // Initial limit loaded by GAME.EXE 0049AC0A.
	var nearest *Drawable
	c.ForEachDrawableInRect_49AB00(worldBounds, func(candidate *Drawable) {
		if !visible(candidate) {
			return
		}
		position := candidate.Pos()
		deltaX, deltaY := worldX-int32(position.X), worldY-int32(position.Y)
		distanceSquared := deltaX*deltaX + deltaY*deltaY
		if distanceSquared < nearestDistanceSquared && distanceSquared < radiusSquared {
			nearestDistanceSquared = distanceSquared
			nearest = candidate
		}
	})
	return nearest
}

// DrawableUnion reserves enough aligned storage for the native door view,
// which holds four image handles. Numeric views keep their 20-byte prefix.
type DrawableUnion struct {
	_ [0]uintptr
	_ [unsafe.Sizeof(DrawableUnionDoor{})]byte
}

// DrawableUnionMonster holds the turn-delay state used by GAME.EXE 004BC180.
// The remaining bytes retain the shape of the shared payload.
type DrawableUnionMonster struct {
	AcceptedDirection        uint8  // PE32 drawable +0x1B0. Last accepted facing index. 004BC1EA restores it, 004BC1FE records a turn.
	DirectionPaddingByte     uint8  // PE32 drawable +0x1B1.
	DirectionPaddingWord     uint16 // PE32 drawable +0x1B2.
	LastDirectionChangeFrame uint32 // PE32 drawable +0x1B4. Game frame from 004BC1F2, subtracted at 004BC1DB.
	SharedPayloadWordAt1B8   uint32 // PE32 drawable +0x1B8.
	SharedPayloadWordAt1BC   uint32 // PE32 drawable +0x1BC.
	SharedPayloadHalfAt1C0   int16  // PE32 drawable +0x1C0.
	SharedPayloadHalfAt1C2   int16  // PE32 drawable +0x1C2.
}

type DrawableUnionNPC struct {
	CachedAttackAnimation uint32 // PE32 drawable +0x1B0. GAME.EXE 0049A4BB reads the selected punch or greatsword block frame sequence.
}

// DrawableUnionItem holds the item modifiers in their native slot order.
// The listed offsets are relative to the original PE32 Drawable.
type DrawableUnionItem struct {
	EffectivenessModifier unsafe.Pointer // 108, 432
	MaterialModifier      unsafe.Pointer // 109, 436
	FirstEnchantment      unsafe.Pointer // 110, 440
	SecondEnchantment     unsafe.Pointer // 111, 444
	CurrentCharges        int16          // PE32 drawable +0x1C0. A negative value hides the count.
	MaxCharges            int16          // PE32 drawable +0x1C2. Stored with the current count by 00467930.
}

// DrawableUnionEffect exposes the five PE32 words shared by drawable effect payloads.
type DrawableUnionEffect struct {
	WordAt1B0 uint32 // PE32 Drawable +0x1B0.
	WordAt1B4 uint32 // PE32 Drawable +0x1B4.
	WordAt1B8 uint32 // PE32 Drawable +0x1B8.
	WordAt1BC uint32 // PE32 Drawable +0x1BC.
	WordAt1C0 uint32 // PE32 Drawable +0x1C0.
}

// DrawableUnionSpark holds the shared spark trajectory and lifetime state.
// Each offset is relative to the PE32 Drawable.
type DrawableUnionSpark struct {
	PositionXFixed12 uint32 // PE32 +0x1B0. GAME.EXE 004B6995 advances the fixed-point X coordinate.
	PositionYFixed12 uint32 // PE32 +0x1B4. GAME.EXE 004B69B5 advances the fixed-point Y coordinate.
	Speed            uint32 // PE32 +0x1B8. GAME.EXE 004B697D loads the multiplier for the angle vector.
	StartFrame       uint32 // PE32 +0x1BC. GAME.EXE 004CD04B stores the spark's starting frame.
	ExpireFrame      uint32 // PE32 +0x1C0. GAME.EXE 004B677A reads the expiration frame.
}

// DrawableUnionVerticalMotion is the height state initialized by the Delta-Z
// packet and advanced by the meteor and fist callbacks.
type DrawableUnionVerticalMotion struct {
	LastUpdateFrame   uint32 // PE32 +0x1B0. GAME.EXE 004CCD9B saves the frame just integrated.
	HeightBits        uint32 // PE32 +0x1B4. GAME.EXE 004CCD35 writes the updated binary32 height.
	VerticalSpeedBits uint32 // PE32 +0x1B8. GAME.EXE 004CCD47 writes the updated binary32 vertical speed.
	BounceScaleBits   uint32 // PE32 +0x1BC. GAME.EXE 004CCDED multiplies rebound speed by this binary32 value.
}

// DrawableUnionTrail carries the end of a visible trail segment. For a trail
// emitter the same coordinates mark the last point from which it emitted.
type DrawableUnionTrail struct {
	AnchorX uint32 // PE32 +0x1B0. GAME.EXE 004B797B stores the arrow trail's endpoint X.
	AnchorY uint32 // PE32 +0x1B4. GAME.EXE 004B7984 stores the arrow trail's endpoint Y.
}

// DrawableUnionBoulder holds the motion sampled by the rolling animation.
type DrawableUnionBoulder struct {
	LastRollX            uint32 // PE32 +0x1B0. GAME.EXE 004B9C26 saves the last X used to advance the roll.
	LastRollY            uint32 // PE32 +0x1B4. GAME.EXE 004B9C2F saves the last Y used to advance the roll.
	RollFrame            uint32 // PE32 +0x1B8. GAME.EXE 004B9BD4 wraps the rolling frame at sixteen.
	OrientationFrameBase uint32 // PE32 +0x1BC. GAME.EXE 004B9BB6 selects the second frame bank for one orientation.
}

// DrawableUnionGlowOrb supplies the linear travel and fading glow callbacks.
type DrawableUnionGlowOrb struct {
	DestinationXY   uint32 // PE32 +0x1B0. GAME.EXE 004CA65D and 004CA66C read unsigned Y and X words.
	_               uint32 // PE32 +0x1B4.
	TravelSpeedWord uint32 // PE32 +0x1B8. GAME.EXE 004CA682 reads the high byte as the movement speed.
	RadiusAndFade   uint32 // PE32 +0x1BC. GAME.EXE 004B6D25 reads radius and 004B6DCA checks the fade interval.
}

// DrawableUnionRay is byte aligned because its three little-endian DWORDs
// begin immediately after the coordinate-mode byte.
type DrawableUnionRay struct {
	UsesNetCodes    byte    // PE32 +0x1B0. 0049C0F3 selects points and 0049C344 selects object codes.
	EffectParameter [4]byte // PE32 +0x1B1. 0049C368 stores the spell-specific level or direction.
	SourceEndpoint  [4]byte // PE32 +0x1B5. Packed X/Y words or the original object code.
	TargetEndpoint  [4]byte // PE32 +0x1B9. Packed X/Y words or the original object code.
}

// DrawableUnionManaBombOrb supplies the inward orbit around the charge center.
type DrawableUnionManaBombOrb struct {
	CenterXY        uint32 // PE32 +0x1B0. GAME.EXE 004CA741 loads the first center coordinate.
	SpawnXY         uint32 // PE32 +0x1B4. GAME.EXE 0049956A and 00499571 record the spawn coordinates.
	OrbitParameters uint32 // PE32 +0x1B8. GAME.EXE 004CA772 reads distance, with angle and reverse in the upper bytes.
	RadiusAndFade   uint32 // PE32 +0x1BC. GAME.EXE 004995C8 writes radius before the fade timers.
}

// DrawableUnionRainOrb supplies the falling orb's origin and vertical streak.
type DrawableUnionRainOrb struct {
	OriginX             uint32 // PE32 +0x1B0. GAME.EXE 004B737F reads the origin X for the outgoing orb.
	OriginY             uint32 // PE32 +0x1B4. GAME.EXE 004B7394 reads the origin Y.
	LastHeightAndRadius uint32 // PE32 +0x1B8. GAME.EXE 004B74E8 updates the low height word. Radius is the next byte.
}

type BubblePhase byte

const (
	BubbleGrowing   BubblePhase = 1
	BubbleShrinking BubblePhase = 2
	BubbleDecaying  BubblePhase = 3
)

// DrawableUnionBubble stores the bubble's colors and its two animation timers.
type DrawableUnionBubble struct {
	GlowColor      uint32      // PE32 +0x1B0. GAME.EXE 004B75DE loads the glow color.
	CenterColor    uint32      // PE32 +0x1B4. GAME.EXE 004B75F4 loads the center color.
	Radius         byte        // PE32 +0x1B8.
	Phase          BubblePhase // PE32 +0x1B9. 004B7567 starts decay.
	RadiusTimer    byte        // PE32 +0x1BA.
	RadiusInterval byte        // PE32 +0x1BB.
	HeightInterval byte        // PE32 +0x1BC.
	HeightTimer    byte        // PE32 +0x1BD.
	HeightStep     int8        // PE32 +0x1BE. 004B7699 reverses the signed step.
	_              byte        // PE32 +0x1BF.
}

// DrawableUnionVortex stores the vortex particle's colors and orbit state.
type DrawableUnionVortex struct {
	GlowColor  uint32 // PE32 +0x1B0. GAME.EXE 004BA064 loads the front glow color.
	PointColor uint32 // PE32 +0x1B4. GAME.EXE 004BA079 and 004BA16B load the front point and tail color.
	CenterX    int32  // PE32 +0x1B8. GAME.EXE 004B9FB1 loads the orbit center X.
	CenterY    int32  // PE32 +0x1BC. GAME.EXE 004B9FC9 loads the orbit center Y.
	Angle      byte   // PE32 +0x1C0.
	Spin       int8   // PE32 +0x1C1. GAME.EXE 004BA18D sign-extends the angular step.
	Radius     byte   // PE32 +0x1C2.
	Rise       byte   // PE32 +0x1C3.
}

type DrawableUnionCloudParticle struct {
	RiseStepWord uint32 // PE32 +0x1B0. GAME.EXE 004CE344 uses the low byte as the height increment.
}

// DrawableUnionPlateColors stores the two RGB colors for the pressure plate outline.
type DrawableUnionPlateColors struct {
	PrimaryRGBAndSecondaryRed uint32 // PE32 +0x1B0. GAME.EXE 004BBB38 through 004BBB56 test the first four channels.
	SecondaryGreenBlue        uint32 // PE32 +0x1B4. GAME.EXE 004BBB60 and 004BBB6A test the two remaining channels.
}

// DrawableUnionSummon is the pointer-bearing view used by SummonEffect.
// The original client stored Child in field 108 and packed Lifetime/ID into
// field 109. Keeping those values as typed fields lets Child grow to native
// pointer width without changing the numeric effect view's PE32 prefix.
type DrawableUnionSummon struct {
	Child    *Drawable
	Lifetime uint16
	ID       uint16
}

// DrawableUnionDoor holds the lock overlay state and image handles used by 004BC9E0.
type DrawableUnionDoor struct {
	LockOverlayState  uint8                 // PE32 drawable +0x1B0. State 1 shows the lock in Quest.
	LockKind          uint8                 // PE32 drawable +0x1B1. Kind 1 selects the silver lock.
	LockImagePadding  uint16                // PE32 drawable +0x1B2. Padding before the handle read at 004BCA30.
	SilverLockSEImage noxrender.ImageHandle // PE32 drawable +0x1B4.
	SilverLockSWImage noxrender.ImageHandle // PE32 drawable +0x1B8.
	GoldLockSWImage   noxrender.ImageHandle // PE32 drawable +0x1BC.
	GoldLockSEImage   noxrender.ImageHandle // PE32 drawable +0x1C0.
}

type Drawable struct {
	ImageAnchorAndBoundsFlag     uint32            // PE32 +0x000. X/Y anchors in bytes 0 and 1. 004C4E8E sets the upper WORD when bounds are valid.
	ImageBoundsSize              uint32            // PE32 +0x004. Width in the low WORD and height in the high WORD, stored by 004C4E9A and 004C4EA5.
	LastDrawnImage               unsafe.Pointer    // PE32 +0x008. Image handle stored by 004C4EA9 and read by 004AF8C0.
	WorldPosition                image.Point       `json:"PosVec"` // PE32 +0x00C. GAME.EXE 0049AAE0 and 0049AAE6 store the drawable's world X and Y.
	PositionUpdateFrame          uint32            // PE32 +0x014. Game frame of the position update stored by 0049AAEF.
	TeamVal                      server.ObjectTeam // 6, 24
	PreviousPositionX            uint32            // PE32 +0x020. Old world X saved by 0049AAA2.
	PreviousPositionY            uint32            // PE32 +0x024. Old world Y saved by 0049AAA6.
	PreviousPositionFrame        uint32            // PE32 +0x028. Old position update frame saved by 0049AAE3.
	Shape                        server.Shape      // PE32 +0x02C. Cursor shape at 00477185 and selection ring at 0047747D.
	ZSizeMin                     float32           // PE32 +0x060. Lower height bound used at 00477162 and 004BC0BA.
	ZSizeMax                     float32           // PE32 +0x064. Upper height bound used at 00477147 and 004BC0B7.
	Elevation                    uint16            // PE32 +0x068. Signed elevation bits from 004916BE and 00491712, sign-extended at 00498685 and 004BC0B3.
	SpriteZOffset                uint16            // PE32 +0x06A. Signed draw offset copied from the thing at 0044D114 and applied at 004C4855.
	TypeIDVal                    uint32            // PE32 +0x06C. Thing type index used by the glyph access check at 0057B42D.
	ObjClass                     object.Class      // PE32 +0x070. Class mask passed to the pickup check at 0057B4AA.
	ObjSubClass                  object.SubClass   // PE32 +0x074. Subclass mask passed at 0057B4A7.
	ObjFlags                     object.Flags      // PE32 +0x078. Hover checks the dead flag at 00477086.
	Buffs                        uint32            // PE32 +0x07C. GAME.EXE 004356CD reads the drawable's enchantment bitset.
	NetCode32                    uint32            // PE32 +0x080. Player network code used for the observer check at 004770F7.
	OnVisibleSightBoundary       uint32            // PE32 +0x084. Cleared by 0049727B, set for visible spans by 00496943 and read by 0049853A.
	LightFlags                   uint32            // PE32 +0x088. RGB color source copied from type +0x0F by 0044D171.
	LightIntensity               float32           // PE32 +0x08C. Binary32 intensity stored by 00484D70.
	LightRadius                  uint32            // PE32 +0x90. Signed world-pixel radius written by 00484CE0.
	LightIntensityFixed16        uint32            // PE32 +0x94. Signed 16.16 intensity written by 00484D70.
	LightColor                   noxrender.RGB     // PE32 +0x098 through +0x0A0. Signed RGB channels accumulated by 004695E0.
	LightDir                     uint16            // PE32 +0x0A4. Cone axis angle written by 00484C1F.
	LightPenumbra                uint16            // PE32 +0x0A6. Offset from the cone axis to either edge, written by 00484C4F.
	LightDirectionMode           uint32            // PE32 +0x0A8. DrawableLightRadialMode at 00469252 and DrawableLightConeMode at 00484C23.
	SubtractLight                uint32            // PE32 +0x0AC. 004693AD passes this word to the radial light accumulator.
	ColorLightHeader             uint32            // PE32 +0x0B0. Flags WORD followed by the first red and green bytes.
	colorLightColors             [5]uint32
	colorLightColorsAndIntensity [10]uint32
	colorLightCurveTail          [5]uint32
	ColorLightCurveDelays        uint32         // PE32 +0x104. Intensity and penumbra delays at +0x104 and +0x106.
	ColorLightTargetCode         uint32         // PE32 +0x108. Netcode used by 004CE8C0 to aim at a static drawable.
	ColorLightRotation           uint32         // PE32 +0x10C. Start angle and signed speed used by 004CE960.
	ColorLightRotationEnd        uint32         // PE32 +0x110. The low WORD is the bounded rotation end angle.
	AnimationState               uint32         // PE32 +0x114. Animation table index stored by GAME.EXE 0048EF48 and 00494E3E.
	XStatusFlags                 uint32         // PE32 +0x118. Received from opcode 0x65 at 0048FDFC. 004BBF20 reads animation state bits.
	MinimapMarkerReasons         uint8          // PE32 +0x11C. GAME.EXE 00459DE3 combines reasons, 00459E4B clears selected bits.
	MinimapPaddingByte           uint8          // PE32 +0x11D.
	MinimapPaddingWord           uint16         // PE32 +0x11E.
	LastNetworkUpdateFrame       uint32         // PE32 +0x120. Receive frame stored by 0048EEFC, 00494B94, 00494DD1, and 00494E54.
	ItemDurability               uint16         // PE32 +0x124. Updated by 004675E0.
	ItemMaxDurability            uint16         // PE32 +0x126. Updated by 004675E0.
	VerticalSpeed                int8           // PE32 +0x128. Signed vertical velocity stored by the ballistic update at 004CCD90.
	AnimationDirection           byte           // PE32 +0x129. Facing index in the nine-slot vector, stored by 0048EF19 and 0048EF23.
	Weight                       byte           // 74, 298
	AngleOrIdleState             byte           // PE32 +0x12B. Door or particle angle. 004BC4D7 reads the monster's idle look target.
	DrawFuncPtr                  unsafe.Pointer // PE32 +0x12C. Sprite draw callback checked at 004984BB, copied from the drawable type.
	DrawData                     unsafe.Pointer // PE32 +0x130. Registered draw record read at 004BC197 and 004BC704.
	AnimationFrame               uint32         // PE32 +0x134. Frame index written by GAME.EXE 0045ABAC.
	PreviousAnimationFrame       uint32         // PE32 +0x138. Previous index saved by 0045ABA6.
	AnimationStartFrame          uint32         // PE32 +0x13C. State clock started by 00494BD2, 00494E44, or 004BBF2B.
	LastActivationFrame          uint32         // PE32 +0x140. Set by 0045A3DE, refreshed by 0048E970, and checked at 0045A6C6.
	EffectReferenceX             uint32         // PE32 +0x144. Prediction origin (004CA540), arrow trail origin (004B7920/004B79D0), or UndeadKiller target (004B7A80).
	EffectReferenceY             uint32         // PE32 +0x148. Y coordinate of the effect reference point.
	NextOffscreenCleanup         *Drawable      // PE32 +0x14C. Linked by 0049BAB0.
	PreviousOffscreenCleanup     *Drawable      // PE32 +0x150. Linked by 0049BAB0.
	LastVisibleDrawFrame         uint32         // PE32 +0x154. Compared to the scene frame at 0049BB57.
	FloorStampPass               uint32         // PE32 offset 0x158. Pass marker checked before stamping sprites at 00476953.
	NextExpiringDrawable         *Drawable      // PE32 +0x15C. Saved before deletion by 0049BA86.
	PreviousExpiringDrawable     *Drawable      // PE32 +0x160. Read when inserting before a drawable at 0049B9D2.
	ExpiryFrame                  uint32         // PE32 +0x164. Absolute game frame stored by 0049B975, cleared by 0049BA58.
	NextSightOccluder            *Drawable      // PE32 offset 0x168.
	PreviousSightOccluder        *Drawable      // PE32 offset 0x16C.
	NextDrawable                 *Drawable      // PE32 offset 0x170.
	PreviousDrawable             *Drawable      // PE32 offset 0x174.
	NextUpdatingDrawable         *Drawable      // PE32 +0x178. Read by 0049BD58 before invoking the current callbacks.
	PreviousUpdatingDrawable     *Drawable      // PE32 +0x17C. Read by 0049BCDE when unlinking.
	InClientUpdateList           uint32         // PE32 +0x180. Set by 0049BCB9 and cleared by 0049BD0B or 0049BD2F.
	NextEvictableDrawable        *Drawable      // PE32 +0x184. Linked by 0045A110.
	PreviousEvictableDrawable    *Drawable      // PE32 +0x188. Linked by 0045A110.
	SpatialCellHeadSlot          **Drawable     // PE32 +0x18C. Address of the cell head slot stored by 0049AA87.
	NextInSpatialCell            *Drawable      // PE32 +0x190. Prior cell head linked as the next drawable by 0049AA53.
	PreviousInSpatialCell        *Drawable      // PE32 +0x194. Previous link in the cell, set by 0049AA69.
	NextMinimapDrawable          *Drawable      // PE32 +0x198. Traversed by 00459EC0.
	PreviousMinimapDrawable      *Drawable      // PE32 +0x19C. Read when unlinking at 00459E69.
	NextPlayerDrawable           *Drawable      // PE32 +0x1A0. Traversed by 0045A010.
	PreviousPlayerDrawable       *Drawable      // PE32 +0x1A4. Read when unlinking at 00459F1A.
	NextAmbientLoopDrawable      *Drawable      // PE32 +0x1A8. GAME.EXE 00459F4A links the source, 0045A0A8 reads the next one.
	PreviousAmbientLoopDrawable  *Drawable      // PE32 +0x1AC. GAME.EXE 00459F7E reads the previous source when unlinking.
	Union                        DrawableUnion  // PE32 +0x1B0. Callback-specific drawable payload.
	InventoryCopyTail            uint32         // PE32 +0x1C4. Sixth word of the item payload copied by GAME.EXE 00464A84 and 00465B20.
	EffectListHead               *DrawableFX    // PE32 +0x1C8. GAME.EXE 00496012 installs the attached effect at the head.
	SecondaryClientUpdateFuncPtr unsafe.Pointer // PE32 +0x1CC. Called by 0049BDB8 when the primary callback is absent or returns nonzero.
	ClientUpdateFuncPtr          unsafe.Pointer // PE32 +0x1D0. Read by 0049BD94 for the primary callback.
	PredictionVelocityXBits      uint32         // PE32 +0x1D4. Float32 bits stored by 0048F18E and read by 004CA540.
	PredictionVelocityYBits      uint32         // PE32 +0x1D8. Float32 bits stored by 0048F1A6 and read by 004CA540.
	PredictionDampingBits        uint32         // PE32 +0x1DC. Float32 bits stored by 0048F1C0 and read by 004CA540.
	FadingFromSight              uint32         // PE32 +0x1E0. 0047566E starts fading, 004C4AD8 selects fade alpha, and 004756A3 clears it on expiry.
	PreviouslyVisible            uint32         // PE32 +0x1E4. Set when in sight at 00475648 and checked before fading at 0047565E.
	HiddenByServer               uint32         // PE32 +0x1E8. Set by MSG_IN_SHADOWS at 0048F897, cleared on refresh at 0048EA5F.
	AmbientLoopSoundID           uint32         // PE32 +0x1EC. Copied from the thing by 0044D165 and read by 0045A9BC.
	ParticleEffectHandle         unsafe.Pointer // PE32 +0x1F0 holds the Go particle backlink. GAME.EXE used +0x1F0 for the ambient event pointer and +0x1B0 for the particle backlink.
	LegacyAmbientEventSerial     uint32         // PE32 +0x1F4. GAME.EXE 00452EA4 copies the ambient event serial.
	LegacyAmbientEventDefinition uint32         // PE32 +0x1F8. GAME.EXE 00452EAA copies the ambient event's sound definition address.
	EffectDirectionWord          uint32         // PE32 +0x1FC. 0048F175, 004995EE and 004998C8 write the direction in the low WORD.
	clientHandle                 uintptr        // EXT
}

func (s *Drawable) C() unsafe.Pointer {
	return unsafe.Pointer(s)
}

func (s *Drawable) Client() *Client {
	if s == nil {
		return nil
	}
	return getClient(s.clientHandle)
}

func (s *Drawable) UnionItem() *DrawableUnionItem {
	if !s.Class().HasAny(object.ClassFlag | object.ClassArmor | object.ClassWeapon | object.ClassWand) {
		panic("not an item")
	}
	return s.itemPayload()
}

func (s *Drawable) itemPayload() *DrawableUnionItem {
	return (*DrawableUnionItem)(unsafe.Pointer(&s.Union))
}

// CopyCarriedFlagAppearance_4B83DC copies the four modifier references and
// the trailing DWORD that GAME.EXE copies to the flag drawable.
func (s *Drawable) CopyCarriedFlagAppearance_4B83DC(equipment *server.EquipmentData) {
	item := s.itemPayload()
	item.EffectivenessModifier = equipment.ModifierEffects[0]
	item.MaterialModifier = equipment.ModifierEffects[1]
	item.FirstEnchantment = equipment.ModifierEffects[2]
	item.SecondEnchantment = equipment.ModifierEffects[3]
	item.CurrentCharges = int16(equipment.TrailingWord)
	item.MaxCharges = int16(equipment.TrailingWord >> 16)
}

func (s *Drawable) UnionMonster() *DrawableUnionMonster {
	return (*DrawableUnionMonster)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionNPC() *DrawableUnionNPC {
	return (*DrawableUnionNPC)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionEffect() *DrawableUnionEffect {
	return (*DrawableUnionEffect)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionSpark() *DrawableUnionSpark {
	return (*DrawableUnionSpark)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionVerticalMotion() *DrawableUnionVerticalMotion {
	return (*DrawableUnionVerticalMotion)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionTrail() *DrawableUnionTrail {
	return (*DrawableUnionTrail)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionBoulder() *DrawableUnionBoulder {
	return (*DrawableUnionBoulder)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionGlowOrb() *DrawableUnionGlowOrb {
	return (*DrawableUnionGlowOrb)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionRay() *DrawableUnionRay {
	return (*DrawableUnionRay)(unsafe.Pointer(&s.Union))
}

// SetGreenZapPayload_492074 stores point endpoints before the lifetime.
// The Quest variant writes the same packed fields at GAME.EXE 00493DA8.
func (s *Drawable) SetGreenZapPayload_492074(data *[10]byte) {
	ray := s.UnionRay()
	ray.UsesNetCodes = 0
	copy(ray.SourceEndpoint[:], data[:4])
	copy(ray.TargetEndpoint[:], data[4:8])
	binary.LittleEndian.PutUint32(ray.EffectParameter[:], uint32(binary.LittleEndian.Uint16(data[8:10])))
}

func (s *Drawable) UnionManaBombOrb() *DrawableUnionManaBombOrb {
	return (*DrawableUnionManaBombOrb)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionRainOrb() *DrawableUnionRainOrb {
	return (*DrawableUnionRainOrb)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionBubble() *DrawableUnionBubble {
	return (*DrawableUnionBubble)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionVortex() *DrawableUnionVortex {
	return (*DrawableUnionVortex)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionCloudParticle() *DrawableUnionCloudParticle {
	return (*DrawableUnionCloudParticle)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionPlateColors() *DrawableUnionPlateColors {
	return (*DrawableUnionPlateColors)(unsafe.Pointer(&s.Union))
}

// ColorLightKeyframeCountsWord exposes PE32 +0x1B0. GAME.EXE 004CE396
// through 004CE3AA read the counts for color, intensity, and penumbra.
func (s *Drawable) ColorLightKeyframeCountsWord() *uint32 {
	return &s.UnionEffect().WordAt1B0
}

// GeneratorTransitionFramesWord exposes PE32 +0x1B0. GAME.EXE 004BC739
// initializes the animation countdown that 004BC85A advances.
func (s *Drawable) GeneratorTransitionFramesWord() *uint32 {
	return &s.UnionEffect().WordAt1B0
}

// ShieldTargetNetCodeWord exposes PE32 +0x1B0. GAME.EXE 004B8026 reads
// the target code to resolve the shield's drawable.
func (s *Drawable) ShieldTargetNetCodeWord() *uint32 {
	return &s.UnionEffect().WordAt1B0
}

// BookEntryIDWord exposes PE32 +0x1B0. GAME.EXE 004BF502 reads the book entry
// and 004BF524 stores the request sentinel before asking for it.
func (s *Drawable) BookEntryIDWord() *uint32 {
	return &s.UnionEffect().WordAt1B0
}

// SetBookEntryIDFromPacket writes the low byte of the ID for MSG_INFO_BOOK_DATA.
func (s *Drawable) SetBookEntryIDFromPacket(entryID byte) {
	*(*byte)(unsafe.Pointer(s.BookEntryIDWord())) = entryID
}

func (s *Drawable) PrepareMonsterGeneratorStatus() unsafe.Pointer {
	if s == nil || s.DrawData == nil {
		return nil
	}
	data := unsafe.Slice((*byte)(s.DrawData), 33)
	*s.GeneratorTransitionFramesWord() = uint32(data[27]) * (uint32(data[32]) + 1)
	return s.DrawData
}

func (s *Drawable) UnionSummon() *DrawableUnionSummon {
	return (*DrawableUnionSummon)(unsafe.Pointer(&s.Union))
}

// ColorLightData exposes the contiguous 100-byte animation block at PE32
// drawable +0x0B0 through +0x113. The block starts at ColorLightHeader
// in the native layout.
// The packed array spans start at +0x0B4 (RGB), +0x0C8 (RGB and intensity),
// and +0x0F0 (intensity tail, penumbra, and RGB delay).
func (s *Drawable) ColorLightData() *[100]byte {
	if s == nil {
		return nil
	}
	return (*[100]byte)(unsafe.Pointer(&s.ColorLightHeader))
}

func (s *Drawable) UnionDoor() *DrawableUnionDoor {
	return (*DrawableUnionDoor)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) Next() *Drawable {
	if s == nil {
		return nil
	}
	return s.NextDrawable
}

// NextMinimapDrawable_459EC0 reads the link at drawable PE32 offset +0x198.
// GAME.EXE PE32 file offset 0x059EC0.
func (s *Drawable) NextMinimapDrawable_459EC0(drawable *Drawable) *Drawable {
	next := drawable.NextMinimapDrawable
	if drawable == next {
		panic("infinite loop!")
	}
	return next
}

func (s *Drawable) Pos() image.Point {
	return s.WorldPosition
}

func (s *Drawable) SetPos(p image.Point) {
	s.WorldPosition = p
}

// ScreenBoxCorners projects the outline used by GAME.EXE 004BB9D0 and
// 004BBB30. Each corner offset goes through the startup FISTP at 00419A70
// before signed-DWORD screen arithmetic.
func (s *Drawable) ScreenBoxCorners(viewport *noxrender.Viewport) (north, west, east, south image.Point) {
	center := viewport.ToScreenPos(s.WorldPosition)
	centerX, centerY := int32(center.X), int32(center.Y)
	project := func(x, y float32) image.Point {
		return image.Pt(
			int(centerX+server.X87TruncateSignedDWORD419A70(x)),
			int(centerY+server.X87TruncateSignedDWORD419A70(y)),
		)
	}
	box := &s.Shape.Box
	return project(box.NorthX, box.NorthY), project(box.WestX, box.WestY),
		project(box.EastX, box.EastY), project(box.SouthX, box.SouthY)
}

// ScreenBoxEdges returns the trigger and pressure plate edges in draw order.
func (s *Drawable) ScreenBoxEdges(viewport *noxrender.Viewport) [4][2]image.Point {
	north, west, east, south := s.ScreenBoxCorners(viewport)
	return [4][2]image.Point{{north, east}, {south, east}, {north, west}, {south, west}}
}

func (s *Drawable) PreviousPosition() image.Point {
	return image.Point{
		X: int(s.PreviousPositionX),
		Y: int(s.PreviousPositionY),
	}
}

func (s *Drawable) GetZSizeMax() float32 {
	return s.ZSizeMax
}

func (s *Drawable) Class() object.Class {
	return object.Class(s.ObjClass)
}

func (s *Drawable) SubClass() object.SubClass {
	return object.SubClass(s.ObjSubClass)
}

func (s *Drawable) Flags() object.Flags {
	return object.Flags(s.ObjFlags)
}

// HasEnchant tests the drawable's enchantment bit as GAME.EXE does at PE32 file offset 0x0356C0.
func (s *Drawable) HasEnchant(enchantment server.EnchantID) bool {
	if s == nil || enchantment >= 32 {
		return false
	}
	return s.Buffs&(1<<enchantment) != 0
}

func (s *Drawable) XStatus() uint {
	return uint(s.XStatusFlags)
}

func (s *Drawable) ThingTypeIndex() uint32 {
	return s.TypeIDVal
}

func (s *Drawable) RawNetCode() uint32 {
	return s.NetCode32
}

func (s *Drawable) NextSpatialDrawable() *Drawable {
	return s.NextInSpatialCell
}

// NextPlayerDrawable_45A010 reads the link at drawable PE32 offset +0x1A0.
// GAME.EXE PE32 file offset 0x05A010.
func (s *Drawable) NextPlayerDrawable_45A010() *Drawable {
	return s.NextPlayerDrawable
}

func (s *Drawable) TeamPtr() *server.ObjectTeam {
	if s == nil {
		return nil
	}
	return &s.TeamVal
}

func (s *Drawable) HasTeam() bool {
	if s == nil {
		return false
	}
	return s.TeamVal.Has()
}

// Z sign-extends the packed elevation word as GAME.EXE does at PE32 file offset 0x074D6D.
func (s *Drawable) Z() int {
	return int(int16(s.Elevation))
}

func (s *Drawable) SetActive() { // Nox_xxx_spriteSetActiveMB_45A990_drawable
	s.ObjFlags |= object.FlagActive
}

func (s *Drawable) CallDraw(vp *noxrender.Viewport) int {
	if s == nil || vp == nil || !drawableDrawFuncCallable(s.DrawFuncPtr) {
		return 0
	}
	return s.CallDrawUnchecked(vp)
}

// CallDrawUnchecked dispatches the raw callback slot for legacy callers with
// their own eligibility rules.
func (s *Drawable) CallDrawUnchecked(vp *noxrender.Viewport) int {
	if draw := drawFuncsGo[s.DrawFuncPtr]; draw != nil {
		return int(draw(vp, s))
	}
	return callForeignDrawableDraw(s.DrawFuncPtr, vp, s)
}

// HasEffect_496020 checks the attached list for the requested effect kind.
// GAME.EXE PE32 file offset 0x096020.
func (drawable *Drawable) HasEffect_496020(kind int) bool {
	for effect := drawable.EffectListHead; effect != nil; effect = effect.NextOnDrawable {
		if effect.Kind == uint32(kind) {
			return true
		}
	}
	return false
}

// SetAnimationFrame_45AB80 saves the previous index before changing frames.
// GAME.EXE at PE32 file offset 0x05AB80 skips idle monsters that look around.
func (drawable *Drawable) SetAnimationFrame_45AB80(frameIndex int) {
	if drawable.Class().Has(object.ClassMonster) && drawable.SubClass().AsMonster().Has(object.MonsterLookAround) &&
		drawable.AnimationState == uint32(things.MonsterAnimIdle) {
		return
	}
	drawable.PreviousAnimationFrame = drawable.AnimationFrame
	drawable.AnimationFrame = uint32(frameIndex)
}

// LinkType copies the thing definition into the drawable as in GAME.EXE
// 0044D0EA–0044D28C, within LinkDrawableThing_44D0C0.
func (s *Drawable) LinkType(typeID int, typ *ObjectType) {
	*s = Drawable{clientHandle: s.clientHandle}
	s.TypeIDVal = uint32(typeID)
	s.ImageAnchorAndBoundsFlag = uint32(typ.HalfWidth) | uint32(typ.HalfHeight)<<8
	s.SpriteZOffset = typ.SpriteZOffset
	s.ObjClass = typ.ObjClass
	s.ObjSubClass = typ.ObjSubClass
	s.ObjFlags = typ.ObjFlags
	s.XStatusFlags = typ.DefaultXStatusFlags
	s.Weight = typ.Weight
	s.DrawFuncPtr = typ.DrawFunc
	s.DrawData = typ.DrawData
	s.AnimationFrame = typ.InitialAnimationFrame
	s.ClientUpdateFuncPtr = typ.ClientUpdate
	s.AmbientLoopSoundID = typ.AmbientLoopSoundID
	s.LightFlags = uint32(typ.LightFlags)
	s.LightDirectionMode = typ.LightDirectionMode
	s.LightColor = typ.LightColor
	s.LightDir = typ.LightDir
	s.LightPenumbra = typ.LightPenumbra

	// GAME.EXE PE32 file offsets 0x04D1AC–0x04D1BB copy the kind and radius, then store its square.
	s.Shape.Kind = server.ShapeKind(uint8(typ.ShapeKind))
	s.Shape.SetCircleRadius(typ.ShapeRadius)
	s.Shape.Box.Width = typ.ShapeBoxWidth
	s.Shape.Box.Height = typ.ShapeBoxHeight
	if s.Shape.Kind == server.ShapeKindBox {
		s.Shape.Box.Calc()
	}

	s.ZSizeMin = typ.ZSizeMin
	s.ZSizeMax = typ.ZSizeMax
	// GAME.EXE 0044D1E8 takes the subtractive branch when x87 sets C0
	// for a negative or unordered intensity.
	intensity := typ.LightIntensity
	s.SubtractLight = 0
	if !(intensity >= 0) {
		bits := math.Float32bits(intensity) ^ 0x80000000
		if intensity != intensity {
			// FLD/FSTP at 0044D200 quiets a signaling NaN while retaining its payload.
			bits |= 0x00400000
		}
		intensity = math.Float32frombits(bits)
		s.SubtractLight = 1
	}
	s.LightIntensity = intensity
	// GAME.EXE 0044D239 skips the radius and color setup for zero and NaN.
	if intensity > 0 {
		s.SetLightIntensity(intensity)
		if s.LightFlags == lightColorSourceUnset {
			s.LightFlags = lightColorSourceDefaultWhite
			s.LightColor = noxrender.RGB{R: 255, G: 255, B: 255}
		}
	}
	if s.Class().HasAny(object.ClassFlag | object.ClassArmor | object.ClassWeapon | object.ClassWand) {
		d := s.UnionItem()
		d.EffectivenessModifier = nil
		d.MaterialModifier = nil
		d.FirstEnchantment = nil
		d.SecondEnchantment = nil
		d.CurrentCharges = -1
		d.MaxCharges = -1
	}
}

type debugObject struct {
	NetCode int          `json:"netcode"`
	Class   object.Class `json:"class"`
	Flags   object.Flags `json:"flags,omitempty"`
	Pos     image.Point  `json:"pos"`
}

func (s *Drawable) dump() *debugObject {
	if s == nil {
		return nil
	}
	return &debugObject{
		NetCode: int(s.NetCode32),
		Class:   s.Class(),
		Flags:   s.Flags(),
		Pos:     s.Pos(),
	}
}

func (s *Drawable) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.dump())
}
