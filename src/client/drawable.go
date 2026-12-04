package client

import (
	"encoding/json"
	"image"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	Nox_drawable_2d_index_cap = 47
	Nox_drawable_2d_div       = 128
)

const (
	nox_drawable_list_1_cap = 8192
	nox_drawable_lists_cap  = 512

	noxDrawableWallsCap = 256
)

func (c *Client) InitDrawableLists() {
	c.DrawableQueue = make([]*Drawable, 0, nox_drawable_list_1_cap)
	c.PreWallDrawables = make([]*Drawable, 0, nox_drawable_lists_cap)
	c.PreFloorDrawables = make([]*Drawable, 0, nox_drawable_lists_cap)
	c.OverlayDrawables = make([]*Drawable, 0, nox_drawable_lists_cap)

	c.BackWalls = make([]*server.Wall, 0, noxDrawableWallsCap)
	c.FrontWalls = make([]*server.Wall, 0, noxDrawableWallsCap)
	c.DepthSortedWalls = make([]*server.Wall, 0, noxDrawableWallsCap)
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

func (c *Client) AppendDepthSortedWall(p *server.Wall) {
	c.DepthSortedWalls = append(c.DepthSortedWalls, p)
}

func (c *Client) DrawableLinkThing(dr *Drawable, typeID int) int {
	typ := c.Things.TypeByInd(typeID)
	if typ == nil {
		return 0
	}
	dr.LinkType(typeID, typ)
	if typ.Lifetime != 0 {
		c.Objs.TransparentDecay(dr, int(typ.Lifetime))
	}
	return 1
}

func (c *Client) Nox_xxx_updateSpritePosition_49AA90(dr *Drawable, x, y int) {
	dr.PreviousPositionX = uint32(dr.PosVec.X)
	dr.PreviousPositionY = uint32(dr.PosVec.Y)
	if x < 0 || x >= 5888 || y < 0 || y >= 5888 {
		x = 50
		y = 50
		if (dr.ObjFlags & 0x400000) == 0 {
			c.Objs.List34Add(dr)
		}
	}
	dr.PosVec.X = x
	dr.PosVec.Y = y
	dr.PreviousPositionFrame = dr.PositionUpdateFrame
	dr.PositionUpdateFrame = c.Server.Frame()
	c.Objs.AddIndex2D(dr)
}

func (c *Client) Nox_xxx_cliDestroyObj_45A9A0(dr *Drawable) {
	//c.Objs.Ext.Delete(dr)
	dr.ObjFlags &= 0xFFFFFFFB
}

type clientDrawables struct {
	c   *Client
	Ext clientDrawablesExt

	Alloc        alloc.ClassT[Drawable]
	Count        int
	List1        *Drawable
	List2        *Drawable
	list3        *Drawable
	List4        *Drawable
	list5        *Drawable
	playerList   *Drawable
	minimapList  *Drawable
	List6        *Drawable
	DeadlineList *Drawable
	List8        *Drawable
	Index2D      [][]*Drawable
	Index2DSize  int
	LoadError    bool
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
	c.initIndex2D()
	c.Ext.init(c)
}

func (c *clientDrawables) Free() {
	c.Ext.free()
	c.freeIndex2D()
	c.Alloc.Free()
	c.List1 = nil
	c.List2 = nil
	c.list3 = nil
	c.List4 = nil
	c.Count = 0
}

func (c *Client) Nox_xxx_spriteLoadError_4356E0() {
	c.Objs.LoadError = true
}

func (c *clientDrawables) initIndex2D() {
	c.Index2DSize = Nox_drawable_2d_index_cap
	c.Index2D = make([][]*Drawable, c.Index2DSize)
	for i := 0; i < c.Index2DSize; i++ {
		c.Index2D[i] = make([]*Drawable, c.Index2DSize)
	}
}

func (c *clientDrawables) freeIndex2D() {
	c.Index2D = nil
	c.Index2DSize = 0
}

func (c *clientDrawables) FirstList1() *Drawable {
	return c.List1
}

func (c *clientDrawables) AllList1() []*Drawable {
	var out []*Drawable
	for dr := c.List1; dr != nil; dr = dr.NextDrawable {
		out = append(out, dr)
	}
	return out
}

func (c *clientDrawables) FirstList2() *Drawable {
	return c.List2
}

func (c *clientDrawables) FirstList5() *Drawable {
	return c.list5
}

func (c *clientDrawables) FirstList8() *Drawable {
	return c.List8
}

func (c *clientDrawables) FirstMinimapList() *Drawable {
	return c.minimapList
}

func (c *clientDrawables) FirstPlayerList() *Drawable {
	return c.playerList
}

func (c *clientDrawables) List34Add(dr *Drawable) {
	dr.Field_98 = nil
	dr.Field_97 = c.list3
	if c.list3 != nil {
		c.list3.Field_98 = dr
	} else {
		c.List4 = dr
	}
	c.list3 = dr
	dr.ObjFlags |= 0x400000
}

func (c *clientDrawables) List34Delete(dr *Drawable) {
	if (dr.Flags() & 0x400000) == 0 {
		return
	}
	if dr2 := dr.Field_98; dr2 != nil {
		dr2.Field_97 = dr.Field_97
	} else {
		c.list3 = dr.Field_97
	}
	if dr2 := dr.Field_97; dr2 != nil {
		dr2.Field_98 = dr.Field_98
	} else {
		c.List4 = dr.Field_98
	}
	dr.ObjFlags &= 0xFFBFFFFF
}

func (c *clientDrawables) List5Add(dr *Drawable) {
	if dr.InClientUpdateList != 0 {
		return
	}
	dr.PreviousUpdatingDrawable = nil
	dr.NextUpdatingDrawable = c.list5
	if c.list5 != nil {
		c.list5.PreviousUpdatingDrawable = dr
	}
	c.list5 = dr
	dr.InClientUpdateList = 1
}

func (c *clientDrawables) List5Delete(dr *Drawable) {
	if dr.InClientUpdateList == 0 {
		return
	}
	if v2 := dr.PreviousUpdatingDrawable; v2 != nil {
		v2.NextUpdatingDrawable = dr.NextUpdatingDrawable
		if v3 := dr.NextUpdatingDrawable; v3 != nil {
			v3.PreviousUpdatingDrawable = dr.PreviousUpdatingDrawable
			dr.InClientUpdateList = 0
			return
		}
	} else {
		c.list5 = dr.NextUpdatingDrawable
		if v4 := dr.NextUpdatingDrawable; v4 != nil {
			v4.PreviousUpdatingDrawable = nil
		}
	}
	dr.InClientUpdateList = 0
}

func (c *clientDrawables) List6Add(dr *Drawable) {
	dr.Field_84 = nil
	dr.Field_83 = c.List6
	if c.List6 != nil {
		c.List6.Field_84 = dr
	}
	c.List6 = dr
	dr.ObjFlags |= 0x200000
}

func (c *clientDrawables) List6Delete(dr *Drawable) {
	if dr.Flags()&0x200000 == 0 {
		return
	}
	if v2 := dr.Field_84; v2 != nil {
		v2.Field_83 = dr.Field_83
	} else {
		c.List6 = dr.Field_83
	}
	if v3 := dr.Field_83; v3 != nil {
		v3.Field_84 = dr.Field_84
	}
	dr.ObjFlags &= 0xFFDFFFFF
}

func (c *clientDrawables) List8Add(dr *Drawable) {
	dr.NextAudioDrawable = c.List8
	dr.PreviousAudioDrawable = nil
	if c.List8 != nil {
		c.List8.PreviousAudioDrawable = dr
	}
	c.List8 = dr
}

func (c *clientDrawables) RemoveHealthBar(dr *Drawable, a2 uint8) {
	if dr.Flags()&0x80000000 == 0 {
		return
	}
	set := (^a2 & dr.MinimapReasons) == 0
	dr.MinimapReasons &= ^a2
	if !set {
		return
	}
	if v4 := dr.NextMinimapDrawable; v4 != nil {
		v4.PreviousMinimapDrawable = dr.PreviousMinimapDrawable
	}
	if v5 := dr.PreviousMinimapDrawable; v5 != nil {
		v5.NextMinimapDrawable = dr.NextMinimapDrawable
	} else {
		c.minimapList = dr.NextMinimapDrawable
	}
	dr.ObjFlags &^= 0x80000000
}

func (c *clientDrawables) MinimapAdd(dr *Drawable, a2 uint8) {
	if dr == nil {
		return
	}
	dr.MinimapReasons |= a2
	if dr.Flags()&0x80000000 != 0 {
		return
	}
	for it := c.FirstMinimapList(); it != nil; it = it.Nox_xxx_cliNextMinimapObj_459EC0(it) {
		// TODO: this happens when hosting a Solo map in Arena game mode and leads to an infinite loop, so we prevent it
		if dr == it {
			return
		}
	}
	v4 := c.minimapList
	dr.PreviousMinimapDrawable = nil
	dr.NextMinimapDrawable = v4
	if c.minimapList != nil {
		c.minimapList.PreviousMinimapDrawable = dr
	}
	c.minimapList = dr
	dr.ObjFlags |= 0x80000000
}

func (c *clientDrawables) DeadlineRemove(dr *Drawable) {
	if dr.Deadline == 0 {
		return
	}
	if v2 := dr.PreviousExpiringDrawable; v2 != nil {
		v2.NextExpiringDrawable = dr.NextExpiringDrawable
	} else {
		c.DeadlineList = dr.NextExpiringDrawable
	}
	if v3 := dr.NextExpiringDrawable; v3 != nil {
		v3.PreviousExpiringDrawable = dr.PreviousExpiringDrawable
	}
	dr.Deadline = 0
}

func (c *clientDrawables) TransparentDecay(dr *Drawable, lifetime int) {
	if dr.Deadline != 0 {
		c.DeadlineRemove(dr)
	}
	v2 := c.c.Server.Frame() + uint32(lifetime)
	dr.Deadline = v2
	if c.DeadlineList == nil {
		dr.NextExpiringDrawable = nil
		dr.PreviousExpiringDrawable = nil
		c.DeadlineList = dr
		return
	}

	var last *Drawable
	for it := c.DeadlineList; it != nil; it = it.NextExpiringDrawable {
		if it.Deadline >= v2 {
			dr.NextExpiringDrawable = it
			dr.PreviousExpiringDrawable = it.PreviousExpiringDrawable
			if v5 := it.PreviousExpiringDrawable; v5 != nil {
				v5.NextExpiringDrawable = dr
			} else {
				c.DeadlineList = dr
			}
			it.PreviousExpiringDrawable = dr
			return
		}
		last = it
	}
	last.NextExpiringDrawable = dr
	dr.NextExpiringDrawable = nil
	dr.PreviousExpiringDrawable = last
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
	for dr := c.List1; dr != nil; dr = dr.NextDrawable {
		if dr.Class()&0x20400000 != 0 && dr.NetCode32 == uint32(id) {
			return dr
		}
	}
	return nil
}

func (c *clientDrawables) ByNetCodeDynamic(id int) *Drawable {
	for dr := c.List1; dr != nil; dr = dr.NextDrawable {
		if dr.Class()&0x20400000 == 0 && dr.NetCode32 == uint32(id) {
			return dr
		}
	}
	return nil
}

func (c *clientDrawables) IsPlayer(dr *Drawable) bool {
	for pl := c.c.Server.Players.First(); pl != nil; pl = c.c.Server.Players.Next(pl) {
		if dr.NetCode32 == pl.NetCodeVal {
			return true
		}
	}
	return false
}

func (c *clientDrawables) PlayerListAdd(dr *Drawable) {
	dr.NextPlayer = c.playerList
	dr.PreviousPlayer = nil
	if c.playerList != nil {
		c.playerList.PreviousPlayer = dr
	}
	c.playerList = dr
}

func (c *clientDrawables) PlayerListDelete(dr *Drawable) {
	if v2 := dr.NextPlayer; v2 != nil {
		v2.PreviousPlayer = dr.PreviousPlayer
	}
	if v3 := dr.PreviousPlayer; v3 != nil {
		v3.NextPlayer = dr.NextPlayer
	} else {
		c.playerList = dr.NextPlayer
	}
}

func (c *clientDrawables) Index2DRemove(dr *Drawable, ext *DrawableExt) {
	if v := dr.PreviousInSpatialCell; v != nil {
		v.NextInSpatialCell = dr.NextInSpatialCell
	} else if ext.Field99 != nil {
		*ext.Field99 = dr.NextSpatialDrawable()
	}
	if v := dr.NextInSpatialCell; v != nil {
		v.PreviousInSpatialCell = dr.PreviousInSpatialCell
	}
	ext.Field99 = nil
}

func (c *clientDrawables) AddIndex2D(dr *Drawable) {
	pos := dr.Pos()
	xi := pos.X / Nox_drawable_2d_div
	yi := pos.Y / Nox_drawable_2d_div

	ext := dr.SetExt()
	if ext.Field99 != nil {
		c.Index2DRemove(dr, ext)
	}

	dr.PreviousInSpatialCell = nil

	if xi < 0 || xi >= len(c.Index2D) {
		return
	}
	index := c.Index2D[xi]
	if yi < 0 || yi >= len(index) {
		return
	}
	v4 := index[yi]
	dr.NextInSpatialCell = v4
	if v4 != nil {
		v4.PreviousInSpatialCell = dr
	}
	c.Index2D[xi][yi] = dr

	ext.Field99 = &c.Index2D[xi][yi]
}

func (c *clientDrawables) EachInRect(rect image.Rectangle, fnc func(dr *Drawable)) {
	if fnc == nil {
		return
	}
	xs := rect.Min.X / Nox_drawable_2d_div
	if xs < 0 {
		xs = 0
	}
	ys := rect.Min.Y / Nox_drawable_2d_div
	if ys < 0 {
		ys = 0
	}
	xe := rect.Max.X / Nox_drawable_2d_div
	if xe >= c.Index2DSize {
		xe = c.Index2DSize - 1
	}
	ye := rect.Max.Y / Nox_drawable_2d_div
	if ye >= c.Index2DSize {
		ye = c.Index2DSize - 1
	}
	for y := ys; y <= ye; y++ {
		for x := xs; x <= xe; x++ {
			for cur := c.Index2D[x][y]; cur != nil; cur = cur.NextSpatialDrawable() {
				fnc(cur)
			}
		}
	}
}

// DrawableUnion reserves enough aligned storage for the native door view,
// which holds four image handles. Numeric views keep their 20-byte prefix.
type DrawableUnion struct {
	_ [0]uintptr
	_ [unsafe.Sizeof(DrawableUnionDoor{})]byte
}

type DrawableUnionMonster struct {
	Field_108_0 uint8 // 108, 432
	Field_108_1 uint8 // 108, 433
	Field_108_2 uint16
	Field_109   uint32 // 109, 436
	Field_110   uint32 // 110, 440
	Field_111   uint32 // 111, 444
	Field_112_0 int16  // 112, 448
	Field_112_2 int16  // 112, 450
}

// DrawableUnionItem holds the item modifiers in their native slot order.
// The listed offsets are relative to the original PE32 Drawable.
type DrawableUnionItem struct {
	EffectivenessModifier unsafe.Pointer // 108, 432
	MaterialModifier      unsafe.Pointer // 109, 436
	FirstEnchantment      unsafe.Pointer // 110, 440
	SecondEnchantment     unsafe.Pointer // 111, 444
	Field_112_0           int16          // 112, 448
	Field_112_2           int16          // 112, 450
}

type DrawableUnionEffect struct {
	Field_108 uint32 // 108, 432
	Field_109 uint32 // 109, 436
	Field_110 uint32 // 110, 440
	Field_111 uint32 // 111, 444
	Field_112 uint32 // 112, 448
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

type DrawableUnionDoor struct {
	Field_108_0 uint8                 // 108, 432
	Field_108_1 uint8                 // 108, 433
	Field_108_2 uint16                // TODO: uint8?
	Field_109   noxrender.ImageHandle // 109, 436
	Field_110   noxrender.ImageHandle // 110, 440
	Field_111   noxrender.ImageHandle // 111, 444
	Field_112   noxrender.ImageHandle // 112, 448
}

type Drawable struct {
	Field_0                  uint32            // 0, 0
	Field_1                  uint32            // 1, 4
	Field_2                  unsafe.Pointer    // 2, 8
	PosVec                   image.Point       // 3, 12
	PositionUpdateFrame      uint32            // PE32 offset 0x014.
	TeamVal                  server.ObjectTeam // 6, 24
	PreviousPositionX        uint32            // PE32 offset 0x020.
	PreviousPositionY        uint32            // PE32 offset 0x024.
	PreviousPositionFrame    uint32            // PE32 offset 0x028.
	Shape                    server.Shape      // 11, 44
	ZSizeMin                 float32           // 24, 96
	ZSizeMax                 float32           // 25, 100
	ZVal                     uint16            // 26, 104
	ZVal2                    uint16            // 26, 106
	TypeIDVal                uint32            // 27, 108, thing ID? pointer? union?
	ObjClass                 object.Class      // 28, 112
	ObjSubClass              object.SubClass   // 29, 116
	ObjFlags                 object.Flags      // 30, 120
	Buffs                    uint32            // 31, 124
	NetCode32                uint32            // 32, 128, npc ID?
	SightEdgeVisible         uint32            // PE32 offset 0x084.
	LightFlags               uint32            // 34, 136, 0
	LightIntensity           float32           // 35, 140, 1
	LightIntensityRad        uint32            // 36, 144, 2
	LightIntensityU16        uint32            // 37, 148, 3
	LightColor               noxrender.RGB     // 38-40, 152-160, 4-6
	LightDir                 uint16            // 41, 164
	LightPenumbra            uint16            // 41, 166
	Field_42                 uint32            // 42, 168
	SubtractLight            uint32            // PE32 offset 0x0AC.
	Field_44                 uint32            // 44, 176
	data_45                  [5]uint32
	data_50                  [10]uint32
	data_60                  [5]uint32
	Field_65                 uint32         // 65, 260
	Field_66                 uint32         // 66, 264
	Field_67                 uint32         // 67, 268
	Field_68                 uint32         // 68, 272
	AnimInd                  uint32         // 69, 276
	XStatusFlags             uint32         // PE32 offset 280. Status flags received from opcode 0x65 at 0048FDFC.
	MinimapReasons           uint8          // PE32 offset 0x11C.
	Field_71_1               uint8          // 71, 285
	Field_71_2               uint16         // 71, 286
	LastNetworkUpdateFrame   uint32         // PE32 offset 0x120.
	Field_73_1               uint16         // 73, 292
	Field_73_2               uint16         // 73, 294
	VelZ                     int8           // 74, 296
	AnimDir                  byte           // 74, 297
	Weight                   byte           // 74, 298
	Field_74_4               byte           // 74, 299
	DrawFuncPtr              unsafe.Pointer // 75, 300, (*DrawFuncPtr)(uint32_t*, nox_drawable*) same as CObjectType->draw_func
	DrawData                 unsafe.Pointer // 76, 304
	AnimFrameSlave           uint32         // 77, 308
	Field_78                 uint32         // 78, 312
	AnimStart                uint32         // 79, 316
	Field_80                 uint32         // 80, 320
	Field_81                 uint32         // 81, 324
	Field_82                 uint32         // 82, 328
	Field_83                 *Drawable      // 83, 332
	Field_84                 *Drawable      // 84, 336
	LastVisibleDrawFrame     uint32         // PE32 offset 0x154.
	FloorStampPass           uint32         // PE32 offset 0x158. Pass marker checked before stamping sprites at 00476953.
	NextExpiringDrawable     *Drawable      // PE32 offset 0x15C.
	PreviousExpiringDrawable *Drawable      // PE32 offset 0x160.
	Deadline                 uint32         // 89, 356
	NextSightOccluder        *Drawable      // PE32 offset 0x168.
	PreviousSightOccluder    *Drawable      // PE32 offset 0x16C.
	NextDrawable             *Drawable      // PE32 offset 0x170.
	PreviousDrawable         *Drawable      // PE32 offset 0x174.
	NextUpdatingDrawable     *Drawable      // PE32 offset 0x178.
	PreviousUpdatingDrawable *Drawable      // PE32 offset 0x17C.
	InClientUpdateList       uint32         // 96, 384
	Field_97                 *Drawable      // 97, 388
	Field_98                 *Drawable      // 98, 392
	SpatialCellHeadSlot      **Drawable     // PE32 offset 0x18C.
	NextInSpatialCell        *Drawable      // PE32 offset 0x190.
	PreviousInSpatialCell    *Drawable      // PE32 offset 0x194.
	NextMinimapDrawable      *Drawable      // PE32 offset 0x198.
	PreviousMinimapDrawable  *Drawable      // PE32 offset 0x19C.
	NextPlayer               *Drawable      // PE32 offset 0x1A0.
	PreviousPlayer           *Drawable      // PE32 offset 0x1A4.
	NextAudioDrawable        *Drawable      // PE32 offset 0x1A8.
	PreviousAudioDrawable    *Drawable      // PE32 offset 0x1AC.
	Union                    DrawableUnion  // 108, 432
	Field_113                uint32         // 113, 452
	EffectListHead           *DrawableFX    // PE32 offset 456. Head of this drawable's effect list.
	Field_115                unsafe.Pointer // 115, 460
	ClientUpdateFuncPtr      unsafe.Pointer // 116, 464
	Field_117                uint32         // 117, 468
	Field_118                uint32         // 118, 472
	Field_119                uint32         // 119, 476
	FadingOut                uint32         // PE32 offset 0x1E0.
	WasVisible               uint32         // PE32 offset 0x1E4.
	HiddenByServer           uint32         // PE32 offset 0x1E8.
	AudioLoop                uint32         // 123, 492
	Field_124                unsafe.Pointer // 124, 496
	Field_125                uint32         // 125, 500
	Field_126                uint32         // 126, 504
	Field_127                uint32         // 127, 508
	clientHandle             uintptr        // EXT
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
	return (*DrawableUnionItem)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionMonster() *DrawableUnionMonster {
	return (*DrawableUnionMonster)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) UnionEffect() *DrawableUnionEffect {
	return (*DrawableUnionEffect)(unsafe.Pointer(&s.Union))
}

func (s *Drawable) PrepareMonsterGeneratorStatus() unsafe.Pointer {
	if s == nil || s.DrawData == nil {
		return nil
	}
	data := unsafe.Slice((*byte)(s.DrawData), 33)
	s.UnionEffect().Field_108 = uint32(data[27]) * (uint32(data[32]) + 1)
	return s.DrawData
}

func (s *Drawable) UnionSummon() *DrawableUnionSummon {
	return (*DrawableUnionSummon)(unsafe.Pointer(&s.Union))
}

// ColorLightData exposes the packed animation data stored from Field_44
// through Field_68. Those fields remain contiguous at native pointer width;
// callers must not derive this block from the old PE32 Drawable offsets.
func (s *Drawable) ColorLightData() *[100]byte {
	if s == nil {
		return nil
	}
	return (*[100]byte)(unsafe.Pointer(&s.Field_44))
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

func (s *Drawable) Nox_xxx_cliNextMinimapObj_459EC0(dr *Drawable) *Drawable {
	next := dr.NextMinimapDrawable
	if dr != nil && dr == next {
		panic("infinite loop!")
	}
	return next
}

func (s *Drawable) Pos() image.Point {
	return s.PosVec
}

func (s *Drawable) SetPos(p image.Point) {
	s.PosVec = p
}

func (s *Drawable) Point8() image.Point {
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

func (s *Drawable) HasEnchant(v server.EnchantID) bool { // nox_client_drawable_testBuff_4356C0
	if s == nil || v >= 32 {
		return false
	}
	return (uint(s.Buffs) & (1 << v)) != 0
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

func (s *Drawable) NextPlayerDrawable_45A010() *Drawable { // sub_45A010
	return s.NextPlayer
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

func (s *Drawable) Z() int {
	return int(s.ZVal)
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

func (s *Drawable) HasEffect_496020(kind int) bool {
	for effect := s.EffectListHead; effect != nil; effect = effect.NextOnDrawable {
		if effect.Kind == uint32(kind) {
			return true
		}
	}
	return false
}

func (s *Drawable) SetFrameMB(a2 int) { // Nox_xxx_spriteSetFrameMB_45AB80
	if !s.Class().Has(object.ClassMonster) || s.SubClass()&0x40000 == 0 || s.AnimInd != 8 {
		s.Field_78 = s.AnimFrameSlave
		s.AnimFrameSlave = uint32(a2)
	}
}

func (s *Drawable) LinkType(typeID int, typ *ObjectType) {
	*s = Drawable{clientHandle: s.clientHandle}
	s.TypeIDVal = uint32(typeID)
	s.Field_0 = uint32(typ.HWidth) | uint32(typ.HHeight)<<8
	s.ZVal2 = typ.Z // TODO: shouldn't it put this in dr.z?
	s.ObjClass = typ.ObjClass
	s.ObjSubClass = typ.ObjSubClass
	s.ObjFlags = typ.ObjFlags
	s.XStatusFlags = typ.DefaultXStatusFlags
	s.Weight = typ.Weight
	s.DrawFuncPtr = typ.DrawFunc
	s.DrawData = typ.DrawData
	s.AnimFrameSlave = typ.Field_60
	s.ClientUpdateFuncPtr = typ.ClientUpdate
	s.AudioLoop = typ.AudioLoop
	s.LightFlags = uint32(typ.LightFlags)
	s.Field_42 = typ.Field_10
	s.LightColor = typ.LightColor
	s.LightDir = typ.LightDir
	s.LightPenumbra = typ.LightPenumbra

	s.Shape.Kind = server.ShapeKind(typ.ShapeKind)
	s.Shape.Circle.R = typ.ShapeR
	s.Shape.Circle.R2 = typ.ShapeR * typ.ShapeR
	s.Shape.Box.W = typ.ShapeW
	s.Shape.Box.H = typ.ShapeH
	if s.Shape.Kind == server.ShapeKindBox {
		s.Shape.Box.Calc()
	}

	s.ZSizeMin = typ.ZSizeMin
	s.ZSizeMax = typ.ZSizeMax
	intens := typ.LightIntensity
	s.SubtractLight = 0
	if intens < 0 {
		intens = -intens
		s.SubtractLight = 1
	}
	s.LightIntensity = intens
	if intens != 0.0 {
		s.SetLightIntensity(intens)
		if s.LightFlags == 0 {
			s.LightFlags = 1
			s.LightColor = noxrender.RGB{R: 255, G: 255, B: 255}
		}
	}
	if s.Class().HasAny(object.ClassFlag | object.ClassArmor | object.ClassWeapon | object.ClassWand) {
		d := s.UnionItem()
		d.EffectivenessModifier = nil
		d.MaterialModifier = nil
		d.FirstEnchantment = nil
		d.SecondEnchantment = nil
		// TODO: or was it uint32?
		d.Field_112_0 = -1
		d.Field_112_2 = -1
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
