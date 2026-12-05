package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"math"
	"sort"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	WallGridSize   = 256
	wallsPerBucket = WallGridSize
)

type serverWalls struct {
	defs    [80]WallDef
	defsCnt int
	fast    struct {
		magicSysUse int
		invis       int
		invisBlock  int
	}

	head     *Wall
	freeList *Wall   // TODO: just allocate dynamically
	byPos    []*Wall // index is wallArrayInd
	indexY   []*Wall // TODO: replace the maps index with map[[2]int]*Wall when we can prove no access to NextInRow is made
	// Explicit high-address fixtures share one foreign owner. A separate
	// Windows mapping for every wall makes repeated world setup prohibitively slow.
	highStorage []Wall

	breakableList *BreakableWall

	NoWallSounds bool
}

func (s *serverWalls) ResetDefs() {
	s.defsCnt = 0
	s.fast.magicSysUse = -1
}

func (s *serverWalls) Defs() []WallDef {
	return s.defs[:s.defsCnt]
}

func (s *serverWalls) DefByInd(i int) *WallDef {
	if i < 0 || i >= s.defsCnt {
		return nil
	}
	return &s.defs[i]
}

func (s *serverWalls) ReadWall(file *binfile.MemFile) error {
	if s.defsCnt >= cap(s.defs) {
		return errors.New("too many wall definitions")
	}
	definition := &s.defs[s.defsCnt]
	file.Skip(4)
	name, _ := file.ReadString8()
	alloc.StrCopyZero(definition.NameBytes[:], name)
	definition.Flags = file.ReadU32()
	definition.Material = uint16(int16(file.ReadI32()))
	definition.ReservedMaterialWord = uint16(int16(file.ReadI32()))
	definition.ReservedBeforeHealth = file.ReadU8()
	definition.Health = file.ReadU8()
	brickCount := file.ReadU64Align()
	definition.BrickCount = uint8(int8(brickCount))
	definition.BrickNames = [8][64]byte{}
	for i := 0; i < int(definition.BrickCount); i++ {
		if i >= len(definition.BrickNames) {
			return errors.New("too many wall sub defs")
		}
		brickName, _ := file.ReadString8()
		alloc.StrCopyZero(definition.BrickNames[i][:], brickName)
	}
	openSound, _ := file.ReadString8()
	alloc.StrCopyZero(definition.OpenSoundName[:], openSound)
	closeSound, _ := file.ReadString8()
	alloc.StrCopyZero(definition.CloseSoundName[:], closeSound)
	breakSound, _ := file.ReadString8()
	alloc.StrCopyZero(definition.BreakSoundName[:], breakSound)
	definition.VariationPeriod = file.ReadU8()
	definition.Sprites = [4][15][16]unsafe.Pointer{}

	for dir := WallDirUp; dir <= WallDirLeftHalfArrowUp; dir++ {
		variationCount := file.ReadU64Align()
		for variation := 0; variation < int(variationCount); variation++ {
			for variant := 0; variant < 4; variant++ {
				definition.VariationCounts[variant][dir] = uint8(int8(variationCount))
				drawX := int(file.ReadI32())
				drawY := int(file.ReadI32())
				definition.DrawOffsets[variant][dir][variation] = image.Pt(drawX, drawY)
				if file.ReadI32() == -1 {
					file.Skip(1)
					file.SkipString8()
				}
			}
		}
	}
	if file.ReadU32() != 0x454E4420 { // "END "
		return errors.New("expected section end")
	}
	s.defsCnt++
	return nil
}

func (s *serverWalls) DefIndByName(name string) int {
	if s.defsCnt <= 0 {
		return -1
	}
	for i := 0; i < s.defsCnt; i++ {
		p := &s.defs[i]
		if p.Name() == name {
			return i
		}
	}
	return -1
}

func (s *serverWalls) cacheWallDefInd(p *int, typ string) int {
	if *p < 0 {
		*p = s.DefIndByName(typ)
	}
	return *p
}

func (s *serverWalls) MagicWallSystemUseOnlyInd() int {
	return s.cacheWallDefInd(&s.fast.magicSysUse, "MagicWallSystemUseOnly")
}

func (s *serverWalls) InvisibleWallSetInd() int {
	return s.cacheWallDefInd(&s.fast.invis, "InvisibleWallSet")
}

func (s *serverWalls) InvisibleBlockingWallSetInd() int {
	return s.cacheWallDefInd(&s.fast.invisBlock, "InvisibleBlockingWallSet")
}

func (s *serverWalls) IsSysUse(wl *Wall) bool {
	return int(wl.TileIndex) == s.MagicWallSystemUseOnlyInd()
}

func (s *serverWalls) IsInvisible(wl *Wall) bool {
	return int(wl.TileIndex) == s.InvisibleWallSetInd() || int(wl.TileIndex) == s.InvisibleBlockingWallSetInd()
}

func (s *serverWalls) ResetSprites() {
	for i := range s.defs {
		p := &s.defs[i]
		p.Sprites = [4][15][16]unsafe.Pointer{}
	}
}

func (s *serverWalls) Init() int {
	return s.init(false)
}

// InitHigh requests high foreign addresses for this wall-storage owner only.
func (s *serverWalls) InitHigh() int {
	return s.init(true)
}

func (s *serverWalls) init(highAddresses bool) int {
	s.byPos, _ = serverNativeMake(highAddresses, []*Wall{}, wallsPerBucket*WallGridSize)
	if s.byPos == nil {
		return 0
	}

	s.indexY, _ = serverNativeMake(highAddresses, []*Wall{}, WallGridSize)
	if s.indexY == nil {
		return 0
	}
	s.head = nil
	if highAddresses {
		s.highStorage, _ = alloc.MakeHigh([]Wall{}, wallsPerBucket*WallGridSize)
		for i := range s.highStorage {
			ptr := &s.highStorage[i]
			ptr.NextInList = s.freeList
			s.freeList = ptr
		}
	} else {
		for i := 0; i < wallsPerBucket*WallGridSize; i++ {
			ptr, _ := alloc.New(Wall{})
			if ptr == nil {
				return 0
			}
			ptr.NextInList = s.freeList
			s.freeList = ptr
		}
	}
	s.Reset()
	return 1
}

func (s *serverWalls) Reset() {
	for i := 0; i < wallsPerBucket*WallGridSize; i++ {
		ptr := s.byPos[i]
		if ptr == nil {
			s.byPos[i] = nil
			continue
		}

		var next *Wall
		prev := s.freeList
		for it := ptr; it != nil; it = next {
			next = it.NextInBucket
			it.NextInList = prev
			s.freeList = it
			prev = it
		}
		s.byPos[i] = nil
	}
	s.head = nil
	for i := 0; i < WallGridSize; i++ {
		s.indexY[i] = nil
	}
}

func (s *serverWalls) Free() {
	if s.highStorage != nil {
		alloc.FreeSlice(s.highStorage)
		s.highStorage = nil
		s.head = nil
	} else {
		for i := 0; i < wallsPerBucket*WallGridSize; i++ {
			var next *Wall
			for ptr := s.byPos[i]; ptr != nil; ptr = next {
				next = ptr.NextInBucket
				alloc.Free(ptr)
			}
		}
		var next *Wall
		for ptr := s.freeList; ptr != nil; ptr = next {
			next = ptr.NextInList
			alloc.Free(ptr)
		}
	}
	s.freeList = nil

	alloc.FreeSlice(s.byPos)
	s.byPos = nil

	alloc.FreeSlice(s.indexY)
	s.indexY = nil
}

func wallArrayInd(pos image.Point) (uint16, bool) {
	if pos.X < 0 || pos.X >= WallGridSize || pos.Y < 0 || pos.Y >= WallGridSize {
		return 0, false
	}
	return (uint16(pos.Y) + (uint16(pos.X) << 8)) & 0x1FFF, true
}

// GetWallAtGrid looks up a wall on the even cells, as at GAME.EXE 00410580.
func (s *serverWalls) GetWallAtGrid(pos image.Point) *Wall {
	if (byte(pos.X)+byte(pos.Y))&0x1 != 0 {
		return nil
	}
	ind, ok := wallArrayInd(pos)
	if !ok {
		return nil
	}
	for it := s.byPos[ind]; it != nil; it = it.NextInBucket {
		if pos == it.GridPos() && !it.WallFlags.HasAny(wall.FlagDoor|wall.FlagBroken) {
			return it
		}
	}
	return nil
}

// GetWallAtGridIncludingDoors_4105E0 looks up intact walls and doors on either cell parity.
func (s *serverWalls) GetWallAtGridIncludingDoors_4105E0(pos image.Point) *Wall {
	ind, ok := wallArrayInd(pos)
	if !ok {
		return nil
	}
	for it := s.byPos[ind]; it != nil; it = it.NextInBucket {
		if pos == it.GridPos() && !it.WallFlags.Has(wall.FlagBroken) {
			return it
		}
	}
	return nil
}

// Deprecated: Use GetWallAtGridIncludingDoors_4105E0.
func (s *serverWalls) GetWallAtGrid2(pos image.Point) *Wall {
	return s.GetWallAtGridIncludingDoors_4105E0(pos)
}

func (s *serverWalls) GetWallAtGridRaw(pos image.Point) *Wall {
	ind, ok := wallArrayInd(pos)
	if !ok {
		return nil
	}
	for it := s.byPos[ind]; it != nil; it = it.NextInBucket {
		if pos == it.GridPos() {
			return it
		}
	}
	return nil
}

func (s *serverWalls) GetWallAt(pos types.Pointf) *Wall {
	return s.GetWallAtGrid(wall.PosToGrid(pos))
}

func (s *serverWalls) IndexByY(y int) *Wall {
	if y < 0 || y >= WallGridSize {
		return nil
	}
	return s.indexY[y]
}

// EachMapWallInGridRect visits the walls selected by GetWallAtGrid in row
// order. The rectangle's maximum coordinates are exclusive.
func (s *serverWalls) EachMapWallInGridRect(r image.Rectangle, fnc func(*Wall)) {
	r = r.Intersect(image.Rect(0, 0, WallGridSize, WallGridSize))
	for y := r.Min.Y; y < r.Max.Y; y++ {
		it := s.indexY[y]
		for it != nil && int(it.GridX) < r.Min.X {
			it = it.NextInRow
		}
		for it != nil && int(it.GridX) < r.Max.X {
			x := it.GridX
			var w *Wall
			// Equal coordinates are appended to the row in creation order.
			// GetWallAtGrid selects the newest wall that passes its flags.
			for ; it != nil && it.GridX == x; it = it.NextInRow {
				if !it.WallFlags.HasAny(wall.FlagDoor | wall.FlagBroken) {
					w = it
				}
			}
			if w != nil && (int(x)+y)&1 == 0 {
				fnc(w)
			}
		}
	}
}

func (s *serverWalls) EachMapWall_410640(fnc func(it *Wall) bool) {
	var next *Wall
	for it := s.head; it != nil; it = next {
		next = it.NextInList
		if !it.WallFlags.HasAny(wall.FlagDoor | wall.FlagBroken) {
			if !fnc(it) {
				return
			}
		}
	}
}

func (s *serverWalls) EachWallRaw(fnc func(it *Wall) bool) {
	var next *Wall
	for it := s.head; it != nil; it = next {
		next = it.NextInList
		if !fnc(it) {
			return
		}
	}
}

func (s *serverWalls) All() []*Wall {
	var out []*Wall
	for it := s.head; it != nil; it = it.NextInList {
		out = append(out, it)
	}
	return out
}

func (s *serverWalls) EachInGridRect(r image.Rectangle, fnc func(wl *Wall) bool) {
	r = r.Canon()
	for y := r.Min.Y; y <= r.Max.Y; y++ {
		for x := r.Min.X; x <= r.Max.X; x++ {
			if wl := s.GetWallAtGridRaw(image.Pt(x, y)); wl != nil {
				if !fnc(wl) {
					return
				}
			}
		}
	}
}

func (s *serverWalls) EachInGridCircle(p image.Point, r int, fnc func(wl *Wall) bool) {
	r2 := r * r
	s.EachInGridRect(image.Rect(p.X-r, p.Y-r, p.X+r, p.Y+r), func(wl *Wall) bool {
		dp := wl.GridPos().Sub(p)
		if dp.X*dp.X+dp.Y*dp.Y > r2 {
			return true
		}
		return fnc(wl)
	})
}

func (s *serverWalls) EachInRect(r types.Rectf, fnc func(wl *Wall) bool) {
	r = r.Canon()
	ri := image.Rectangle{
		Min: image.Point{
			X: int(math.Floor(float64(r.Min.X) / wall.GridStep)),
			Y: int(math.Floor(float64(r.Min.Y) / wall.GridStep)),
		},
		Max: image.Point{
			X: int(math.Ceil(float64(r.Max.X) / wall.GridStep)),
			Y: int(math.Ceil(float64(r.Max.Y) / wall.GridStep)),
		},
	}
	s.EachInGridRect(ri, fnc)
}

func (s *serverWalls) EachInCircle(p types.Pointf, r float32, fnc func(wl *Wall) bool) {
	r2 := r * r
	rect := types.Rectf{
		Min: types.Pointf{
			X: p.X - r,
			Y: p.Y - r,
		},
		Max: types.Pointf{
			X: p.X + r,
			Y: p.Y + r,
		},
	}
	s.EachInRect(rect, func(wl *Wall) bool {
		dp := wl.Pos().Sub(p)
		if dp.X*dp.X+dp.Y*dp.Y > r2 {
			return true
		}
		return fnc(wl)
	})
}

func (s *serverWalls) GetWallNear(pos types.Pointf) *Wall {
	if w := s.GetWallAt(pos); w != nil {
		return w
	}
	// TODO: a better way
	pi := wall.PosToGrid(pos)
	try := []image.Point{
		{X: pi.X + 1, Y: pi.Y},
		{X: pi.X - 1, Y: pi.Y},
		{X: pi.X, Y: pi.Y + 1},
		{X: pi.X, Y: pi.Y - 1},
		{X: pi.X + 1, Y: pi.Y + 1},
		{X: pi.X + 1, Y: pi.Y - 1},
		{X: pi.X - 1, Y: pi.Y + 1},
		{X: pi.X - 1, Y: pi.Y - 1},
	}
	sort.Slice(try, func(i, j int) bool {
		p1, p2 := wall.GridToPos(try[i]), wall.GridToPos(try[j])
		d1 := p1.Sub(pos).Len()
		d2 := p2.Sub(pos).Len()
		return d1 < d2
	})
	for _, p := range try {
		if w := s.GetWallAtGrid(p); w != nil {
			return w
		}
	}
	return nil
}

func (s *serverWalls) addByPos(wl *Wall, pos image.Point) {
	ind, ok := wallArrayInd(pos)
	if !ok {
		panic("adding wall outside of the grid")
	}
	wl.NextInBucket = s.byPos[ind]
	s.byPos[ind] = wl
}

func (s *serverWalls) add(wl *Wall) {
	wl.NextInList = s.head
	s.head = wl
}

func (s *serverWalls) addByY(wl *Wall, y int) {
	var prev *Wall
	for it := s.indexY[y]; it != nil; it = it.NextInRow {
		if wl.GridX < it.GridX {
			if prev != nil {
				prev.NextInRow = wl
			} else {
				s.indexY[y] = wl
			}
			wl.NextInRow = it
			return
		}
		prev = it
	}
	if prev != nil {
		prev.NextInRow = wl
	} else {
		s.indexY[y] = wl
	}
	wl.NextInRow = nil
}

func (s *serverWalls) getFree() *Wall {
	wl := s.freeList
	if wl == nil {
		return nil
	}
	s.freeList = wl.NextInList
	return wl
}

func (s *serverWalls) CreateAtGrid(pos image.Point) *Wall {
	if pos.X < 0 || pos.X >= WallGridSize || pos.Y < 0 || pos.Y >= WallGridSize {
		return nil
	}
	if wl := s.GetWallAtGrid(pos); wl != nil {
		return wl
	}
	wl := s.getFree()
	if wl == nil {
		return nil
	}
	*wl = Wall{
		GridX: byte(pos.X),
		GridY: byte(pos.Y),
	}
	s.add(wl)
	s.addByPos(wl, pos)
	s.addByY(wl, pos.Y)
	return wl
}

func (s *serverWalls) findByPos(pos image.Point) (cur, prev *Wall) {
	ind, ok := wallArrayInd(pos)
	if !ok {
		return nil, nil
	}
	for it := s.byPos[ind]; it != nil; it = it.NextInBucket {
		if it.GridX == byte(pos.X) && it.GridY == byte(pos.Y) {
			return it, prev
		}
		prev = it
	}
	return nil, prev
}

func (s *serverWalls) deleteByPos(pos image.Point) (*Wall, bool) {
	wl, prev := s.findByPos(pos)
	if wl == nil {
		return nil, false
	}
	if prev != nil {
		prev.NextInBucket = wl.NextInBucket
	} else {
		if ind, ok := wallArrayInd(pos); ok {
			s.byPos[ind] = wl.NextInBucket
		}
	}
	return wl, true
}

func (s *serverWalls) deleteByY(w *Wall) {
	for link := &s.indexY[w.GridY]; *link != nil; link = &(*link).NextInRow {
		if *link == w {
			*link = w.NextInRow
			return
		}
	}
}

func (s *serverWalls) find(wl *Wall) (cur, prev *Wall) {
	for it := s.head; it != nil; it = it.NextInList {
		if it == wl {
			return it, prev
		}
		prev = it
	}
	return nil, prev
}

func (s *serverWalls) delete(wl *Wall) {
	if _, prev := s.find(wl); prev != nil {
		prev.NextInList = wl.NextInList
	} else {
		s.head = wl.NextInList
	}
}

func (s *serverWalls) DeleteAtGrid(pos image.Point) {
	wl, ok := s.deleteByPos(pos)
	if !ok {
		return
	}
	s.delete(wl)
	s.deleteByY(wl)
	wl.NextInList = s.freeList
	s.freeList = wl
}

func (s *serverWalls) AddBreakable(wl *Wall) {
	p, _ := alloc.New(BreakableWall{})
	p.Wall = wl
	p.NextBreakable = s.breakableList
	s.breakableList = p
}

func (s *serverWalls) ClearBreakable() {
	it := s.breakableList
	for it != nil {
		next := it.NextBreakable
		alloc.Free(it)
		it = next
	}
	s.breakableList = nil
}

func (s *serverWalls) FirstBreakable() *BreakableWall {
	return s.breakableList
}

func (s *serverWalls) BreakByID(id uint16) {
	for it := s.FirstBreakable(); it != nil; it = it.Next() {
		wl := it.Wall
		if wl.ReplicationID == id {
			wl.WallFlags |= wall.FlagBroken
			return
		}
	}
}

func ParseWallDir(name string) (WallDir, bool) {
	for i, v := range wallDirNames {
		if v == name {
			return WallDir(i), true
		}
	}
	return 0, false
}

type WallDir byte

func (d WallDir) String() string {
	if int(d) >= len(wallDirNames) {
		return fmt.Sprintf("WallDir(%d)", int(d))
	}
	return wallDirNames[d]
}

const (
	WallDirUp = WallDir(iota)
	WallDirDown
	WallDirCross
	WallDirTNorthWest
	WallDirTNorthEast
	WallDirTSouthEast
	WallDirTSouthWest
	WallDirArrowDown
	WallDirArrowLeft
	WallDirArrowUp
	WallDirArrowRight
	WallDirWindowUp
	WallDirWindowDown
	WallDirRightHalfArrowUp
	WallDirLeftHalfArrowUp
)

var wallDirNames = []string{
	"UP", "DOWN", "CROSS", "TNORTHWEST", "TNORTHEAST",
	"TSOUTHEAST", "TSOUTHWEST", "ARROWDOWN", "ARROWLEFT", "ARROWUP",
	"ARROWRIGHT", "WINDOWUP", "WINDOWDOWN", "RIGHTHALFARROWUP", "LEFTHALFARROWUP",
}

const (
	// WallDefBlocksSight selects sight occluders at GAME.EXE 004962BA.
	WallDefBlocksSight uint32 = 0x01
	// wallDefSkipRayTrace bypasses wall intersections at GAME.EXE 0057CAB1.
	wallDefSkipRayTrace uint32 = 0x02
	// WallDefOmitFromRenderQueue skips this definition at GAME.EXE 00475B50.
	WallDefOmitFromRenderQueue uint32 = 0x04
)

// WallDef uses the GAME.EXE record at 00865C20 with a PE32 stride of 12332 bytes.
type WallDef struct {
	NameBytes                  [32]byte                  // PE32 offset 0.
	Flags                      uint32                    // PE32 offset 32.
	Material                   uint16                    // PE32 offset 36.
	ReservedMaterialWord       uint16                    // PE32 +0x26. GAME.EXE 004109DC retains the low word from WALL.
	ReservedBeforeHealth       byte                      // PE32 +0x28. GAME.EXE 00410A00 reads the byte before health.
	Health                     byte                      // PE32 offset 41.
	BrickCount                 byte                      // PE32 offset 42.
	BrickNames                 [8][64]byte               // PE32 offset 43.
	OpenSoundName              [64]byte                  // PE32 offset 555.
	CloseSoundName             [64]byte                  // PE32 offset 619.
	BreakSoundName             [64]byte                  // PE32 offset 683.
	reservedAfterSoundNames0   byte                      // PE32 +0x2EB. The WALL parser leaves it intact.
	reservedAfterSoundNames1   byte                      // PE32 +0x2EC. The WALL parser leaves it intact.
	VariationPeriod            byte                      // PE32 offset 749. X-axis variation period read at 00410E12.
	reservedBeforeDrawOffsets0 byte                      // PE32 +0x2EE. The WALL parser leaves it intact.
	reservedBeforeDrawOffsets1 byte                      // PE32 +0x2EF. The WALL parser leaves it intact.
	DrawOffsets                [4][15][16]image.Point    // PE32 offset 752.
	Sprites                    [4][15][16]unsafe.Pointer // PE32 offset 8432.
	VariationCounts            [4][15]byte               // PE32 offset 12272.
}

func (w *WallDef) Name() string {
	return alloc.GoStringS(w.NameBytes[:])
}

func (w *WallDef) BrickObject(i int) string {
	name := "Brick0"
	if s := alloc.GoStringS(w.BrickNames[i][:]); s != "" {
		name = s
	}
	return name
}

func (w *WallDef) BreakSound() string {
	name := "WallDestroyed"
	if s := alloc.GoStringS(w.BreakSoundName[:]); s != "" {
		name = s
	}
	return name
}

func (w *WallDef) OpenSound() string {
	name := "SecretWallOpen"
	if s := alloc.GoStringS(w.OpenSoundName[:]); s != "" {
		name = s
	}
	return name
}

func (w *WallDef) CloseSound() string {
	name := "SecretWallClose"
	if s := alloc.GoStringS(w.CloseSoundName[:]); s != "" {
		name = s
	}
	return name
}

func (w *WallDef) Variations(direction int, variant int) byte {
	return w.VariationCounts[variant][direction]
}

func (w *WallDef) Sprite(direction int, variation int, variant int) unsafe.Pointer {
	return w.Sprites[variant][direction][variation]
}

func (w *WallDef) DrawOffset(direction int, variation int, variant int) image.Point {
	return w.DrawOffsets[variant][direction][variation]
}

type BreakableWall struct {
	NextBreakable *BreakableWall
	Wall          *Wall
}

func (wl *BreakableWall) Next() *BreakableWall {
	if wl == nil {
		return nil
	}
	return wl.NextBreakable
}

const (
	SecretWallFlagOpensOnTouch byte = 0x02 // GAME.EXE 0054813E checks this before opening on contact.
	SecretWallFlagAutoReturn   byte = 0x04 // GAME.EXE 0051B64C and 0051B6D4 enable the dwell timer.
	SecretWallFlagDefaultOpen  byte = 0x08 // GAME.EXE 0051B654 and 0051B6D8 select the open return state.
)

const (
	SecretWallClosed  byte = 1 // GAME.EXE 0051B634 reaches this when sliding shut completes.
	SecretWallClosing byte = 2 // GAME.EXE 0051B62A decreases the slide progress.
	SecretWallOpen    byte = 3 // GAME.EXE 0051B612 reaches this when opening completes.
	SecretWallOpening byte = 4 // GAME.EXE 0051B604 increases the slide progress.

	SecretWallFullyOpenProgress byte = 23 // GAME.EXE 0051B60B marks the end of the opening slide.
	SecretWallBlockingProgress  byte = 11 // GAME.EXE 0057B612 tests the slide for wall queries.
)

// SecretWall has the original 32-byte PE32 layout and uses native-width pointers.
type SecretWall struct {
	Next                   *SecretWall // PE32 offset 0x00.
	GridX                  int32       `json:"X"` // PE32 +0x04. GAME.EXE 0051B753 loads the grid column.
	GridY                  int32       `json:"Y"` // PE32 +0x08. GAME.EXE 0051B765 loads the grid row.
	Wall                   *Wall       // PE32 offset 0x0C.
	DwellSeconds           uint32      `json:"OpenWait"` // PE32 +0x10. GAME.EXE 0051B60F reads the hold duration in seconds.
	Flags                  byte        // PE32 +0x14. GAME.EXE 0051B649 reads the automatic return flags.
	State                  byte        // PE32 +0x15. GAME.EXE 0051B5ED selects the movement branch.
	SlideProgress          byte        `json:"OpenDelay"` // PE32 +0x16. GAME.EXE 0051B601 and 0051B627 read the current slide.
	_                      byte        // PE32 offset 0x17.
	DwellFramesRemaining   uint32      `json:"LastOpen"` // PE32 +0x18. GAME.EXE 0051B65F and 0051B6E1 decrement the dwell timer.
	OpenStateRecipientMask uint32      // PE32 offset 0x1C. Open state per recipient, read at 0051967C.
}

func (w *SecretWall) NextWall() *SecretWall {
	if w == nil {
		return nil
	}
	return w.Next
}

// WallFlagDrawThisPass marks walls accepted by the sight pass. GAME.EXE
// 00473C39 tests this bit at PE32 Wall+0x04.
const WallFlagDrawThisPass = wall.Flag1

type Wall struct {
	Direction          byte           // PE32 offset 0.
	TileIndex          byte           // PE32 offset 1.
	Variation          byte           // PE32 offset 2.
	SightSegments      byte           // PE32 offset 3. Visible wall segments for the renderer.
	WallFlags          wall.Flags     // PE32 offset 4.
	GridX              byte           // PE32 offset 5.
	GridY              byte           // PE32 offset 6.
	Health             byte           // PE32 offset 7.
	AudioZoneWord      uint16         // PE32 offset 8. The low byte is the polygon's audio zone.
	ReplicationID      uint16         // PE32 offset 10. Breakable and secret wall ID in network updates.
	Explored           uint32         // PE32 offset 12. Recorded in saved maps and the minimap.
	NextInBucket       *Wall          // PE32 offset 16. Collision cells are indexed by a coordinate hash.
	NextInList         *Wall          // PE32 offset 20. Link shared by the active and free lists.
	NextInRow          *Wall          // PE32 offset 24. Rows are sorted by X coordinate.
	ServerAttachment   unsafe.Pointer // PE32 offset 28. Door object or secret wall record.
	ClientDoorDrawable unsafe.Pointer // PE32 offset 32. Client door drawable.
}

func (w *Wall) C() unsafe.Pointer {
	return unsafe.Pointer(w)
}

func (w *Wall) String() string {
	if w == nil {
		return "Wall(nil)"
	}
	pos := w.GridPos()
	return fmt.Sprintf("Wall(%d, %d)", pos.X, pos.Y)
}

func (w *Wall) WallScriptID() int {
	p := w.GridPos()
	return (p.X << 16) | p.Y
}

func (w *Wall) GridPos() image.Point {
	x := int(w.GridX)
	y := int(w.GridY)
	return image.Point{
		X: x,
		Y: y,
	}
}

func (w *Wall) ScriptID() int {
	p := w.GridPos()
	return (p.X << 16) | p.Y
}

func (w *Wall) Pos() types.Pointf {
	p := w.GridPos()
	return wall.GridToPos(p)
}

// IsEnabled checks if the wall is closed.
func (w *Wall) IsEnabled() bool {
	secret := w.Secret()
	if secret == nil {
		return false
	}
	return secret.State == SecretWallClosed || secret.State == SecretWallClosing
}

func (w *Wall) Flags() wall.Flags {
	if w == nil {
		return 0
	}
	return w.WallFlags
}

func (w *Wall) Door() *Object {
	if !w.WallFlags.Has(wall.FlagDoor) {
		return nil
	}
	return (*Object)(w.ServerAttachment)
}

func (w *Wall) Secret() *SecretWall {
	if w == nil || !w.WallFlags.Has(wall.FlagSecret) || w.ServerAttachment == nil {
		return nil
	}
	return (*SecretWall)(w.ServerAttachment)
}

func (w *Wall) AttachSecret(secret *SecretWall, id uint16) {
	if w == nil {
		return
	}
	w.WallFlags |= wall.FlagSecret
	w.ReplicationID = id
	w.ServerAttachment = unsafe.Pointer(secret)
}

func (w *Wall) SetData(data unsafe.Pointer) {
	if w == nil {
		return
	}
	w.ServerAttachment = data
}

func (w *Wall) AttachDoor(obj *Object) {
	if w == nil {
		return
	}
	w.WallFlags |= wall.FlagDoor
	w.ServerAttachment = unsafe.Pointer(obj)
}

func (w *Wall) AttachClientDoor(drawable unsafe.Pointer, tile byte) {
	if w == nil {
		return
	}
	w.WallFlags |= wall.FlagDoor
	w.ClientDoorDrawable = drawable
	w.AudioZoneWord = (w.AudioZoneWord & 0xff00) | uint16(tile)
}

type debugWall struct {
	GridPos       image.Point  `json:"grid"`
	Pos           types.Pointf `json:"pos"`
	ScriptID      int          `json:"script_id"`
	Dir           byte         `json:"dir"`
	Tile          byte         `json:"tile"`
	Flags         wall.Flags   `json:"flags,omitempty"`
	Health        byte         `json:"health"`
	Door          *debugObject `json:"door,omitempty"`
	Variation     byte         `json:"Field2"`
	SightSegments byte         `json:"Field3"`
	AudioZoneWord uint16       `json:"Field8"`
	ReplicationID uint16       `json:"Field10"`
	Explored      uint32       `json:"Field12"`
}

func (w *Wall) dump() *debugWall {
	if w == nil {
		return nil
	}
	var door *debugObject
	if w.WallFlags.Has(wall.FlagDoor) {
		door = ((*Object)(w.ServerAttachment)).dump()
	}
	return &debugWall{
		ScriptID:      w.ScriptID(),
		Dir:           w.Direction,
		Tile:          w.TileIndex,
		Variation:     w.Variation,
		SightSegments: w.SightSegments,
		Flags:         w.WallFlags,
		GridPos:       w.GridPos(),
		Pos:           w.Pos(),
		Health:        w.Health,
		AudioZoneWord: w.AudioZoneWord,
		ReplicationID: w.ReplicationID,
		Explored:      w.Explored,
		Door:          door,
	}
}

func (w *Wall) MarshalJSON() ([]byte, error) {
	return json.Marshal(w.dump())
}

func (s *serverDoors) SetKeyHolder(v *Object) {
	if v != nil {
		s.keyHolder = v
		s.keyHolderSet = true
	} else {
		s.keyHolderSet = false
	}
}

const (
	wallDirectionIncludeDoors   = 0x10 // GAME.EXE 0057B540 enables door direction checks.
	WallDirectionIncludeWindows = 0x40 // GAME.EXE 0057B5FA enables directions for windows.
)

func (s *Server) WallDirectionAt_57B500(pos image.Point, flags byte) int8 {
	if pos.X < 0 || pos.X >= WallGridSize || pos.Y < 0 || pos.Y >= WallGridSize {
		return -1
	}
	wallTile := s.Walls.GetWallAtGridIncludingDoors_4105E0(pos)
	if wallTile == nil {
		return -1
	}
	if !wallTile.WallFlags.Has(wall.FlagDoor) {
		secret := wallTile.Secret()
		if flags&WallDirectionIncludeWindows == 0 && wallTile.WallFlags.Has(wall.FlagWindow) || secret != nil && secret.SlideProgress > SecretWallBlockingProgress {
			return -1
		}
		return int8(wallTile.Direction)
	}
	if flags&wallDirectionIncludeDoors == 0 {
		return -1
	}
	obj := asObjectP(wallTile.ServerAttachment)
	if obj == nil {
		return -1
	}
	doorUpdate := obj.UpdateData // TODO: which one? door?
	if flags&0x8 != 0 {
		if *(*uint8)(unsafe.Add(doorUpdate, 1)) == 0 {
			return -1
		}
		if s.Doors.keyHolderSet && s.DoorCheckKey(s.Doors.keyHolder, obj) != nil {
			s.Doors.keyHolderSet = false
			return -1
		}
	}
	if int32(int8(flags)) >= 0 && obj.SubClass().Has(0x4) {
		return -1
	}
	currentAngle := *(*uint32)(unsafe.Add(doorUpdate, 12))
	if currentAngle != *(*uint32)(unsafe.Add(doorUpdate, 4)) {
		return -1
	}
	doorOffset := DoorSize(byte(currentAngle))
	if doorOffset.X > 0 && doorOffset.Y > 0 {
		return 1
	} else if doorOffset.X < 0 && doorOffset.Y < 0 {
		return 1
	} else if doorOffset.X < 0 && doorOffset.Y > 0 {
		return 0
	} else if doorOffset.X > 0 && doorOffset.Y < 0 {
		return 0
	}
	return -1
}

func (s *Server) MapTraceRayThroughNearbyWindows_5374B0(start, end types.Pointf) bool {
	return s.MapTraceRay(start, end, MapTraceIncludeDoors|MapTraceIgnoreNearbyWindows)
}

// Deprecated: Use MapTraceRayThroughNearbyWindows_5374B0.
func (s *Server) MapTraceRay9(start, end types.Pointf) bool {
	return s.MapTraceRayThroughNearbyWindows_5374B0(start, end)
}

func (s *Server) MapTraceRay(p1, p2 types.Pointf, flags MapTraceFlags) bool {
	return s.MapTraceRayAt(p1, p2, nil, nil, flags)
}

func (s *Server) MapTraceRayAt(start, end types.Pointf, outPos *types.Pointf, outGrid *image.Point, flags MapTraceFlags) bool {
	startGridX := int(start.X / common.GridStep)
	startGridY := int(start.Y / common.GridStep)
	if startGridX < 0 || startGridX >= 256 || startGridY < 0 || startGridY >= 256 {
		return false
	}
	endGridX := int(end.X / common.GridStep)
	endGridY := int(end.Y / common.GridStep)
	if startGridX == endGridX {
		step := +1
		if end.Y < start.Y {
			step = -1
		}
		if startGridY == endGridY+step {
			return true
		}
		for yi := startGridY; yi != endGridY+step; yi += step {
			cell := image.Pt(startGridX, yi)
			if intersections := s.traceWallCell_57C9A0(cell, start, end, flags); len(intersections) != 0 {
				if outPos != nil {
					*outPos = intersections[0]
				}
				if outGrid != nil {
					*outGrid = cell
				}
				return false
			}
		}
		return true
	}
	if startGridY == endGridY {
		step := +1
		if end.X < start.X {
			step = -1
		}
		if startGridX == endGridX+step {
			return true
		}
		for xi := startGridX; xi != endGridX+step; xi += step {
			cell := image.Pt(xi, startGridY)
			if intersections := s.traceWallCell_57C9A0(cell, start, end, flags); len(intersections) != 0 {
				if outPos != nil {
					*outPos = intersections[0]
				}
				if outGrid != nil {
					*outGrid = cell
				}
				return false
			}
		}
		return true
	}
	dx := end.X - start.X
	dy := end.Y - start.Y
	if math.Abs(float64(dy)) >= math.Abs(float64(dx)) {
		x1 := start.X
		x2 := end.X
		mulX := float32(+1.0)
		if x1 >= x2 {
			x1, x2 = x2, x1
			mulX = -1.0
		}
		stepY := +1.0
		if start.Y >= end.Y {
			stepY = -1.0
		}
		slope := dy / dx
		var xnext float32
		for x := start.X; mulX*x <= mulX*end.X; x = xnext + 0.1*mulX {
			xi := int(math.Trunc(float64(x / common.GridStep)))
			xmin := float32(xi+0) * common.GridStep
			xmax := float32(xi+1) * common.GridStep
			if mulX <= 0 {
				xmax, xmin = xmin, xmax
			}
			xnext = xmax
			y1 := start.Y + (xmin-start.X)*slope
			if (stepY > 0 && y1 < start.Y) || (stepY < 0 && y1 > start.Y) {
				y1 = start.Y
			}
			y2 := start.Y + (xmax-start.X)*slope
			if (stepY > 0 && y2 > end.Y) || (stepY < 0 && y2 < end.Y) {
				y2 = end.Y
			}
			firstGridY := int(math.Trunc(float64(y1/common.GridStep)) - stepY)
			lastGridY := int(math.Trunc(float64(y2/common.GridStep)) + stepY)
			cellStep := 1
			if firstGridY >= lastGridY {
				cellStep = -1
			}
			for yi := firstGridY; yi != lastGridY+cellStep; yi += cellStep {
				cell := image.Pt(xi, yi)
				if intersections := s.traceWallCell_57C9A0(cell, start, end, flags); len(intersections) != 0 {
					if outPos != nil {
						*outPos = intersections[0]
					}
					if outGrid != nil {
						*outGrid = cell
					}
					return false
				}
			}
		}
		return true
	} else {
		y1 := start.Y
		y2 := end.Y
		mulY := float32(+1.0)
		if start.Y >= end.Y {
			y1, y2 = y2, y1
			mulY = -1.0
		}
		stepX := +1.0
		if start.X >= end.X {
			stepX = -1.0
		}
		slope := dx / dy
		var ynext float32
		for y := start.Y; mulY*y <= mulY*end.Y; y = ynext + 0.1*mulY {
			yi := int(math.Trunc(float64(y / common.GridStep)))
			ymin := float32(yi+0) * common.GridStep
			ymax := float32(yi+1) * common.GridStep
			if mulY <= 0 {
				ymin, ymax = ymax, ymin
			}
			ynext = ymax
			x1 := start.X + (ymin-start.Y)*slope
			if (stepX > 0 && x1 < start.X) || (stepX < 0 && x1 > start.X) {
				x1 = start.X
			}
			x2 := start.X + (ymax-start.Y)*slope
			if (stepX > 0 && x2 > end.X) || (stepX < 0 && x2 < end.X) {
				x2 = end.X
			}
			firstGridX := int(math.Trunc(float64(x1/common.GridStep)) - stepX)
			lastGridX := int(math.Trunc(float64(x2/common.GridStep)) + stepX)
			cellStep := 1
			if firstGridX >= lastGridX {
				cellStep = -1
			}
			for xi := firstGridX; xi != lastGridX+cellStep; xi += cellStep {
				cell := image.Pt(xi, yi)
				if out := s.traceWallCell_57C9A0(cell, start, end, flags); len(out) != 0 {
					if outPos != nil {
						*outPos = out[0]
					}
					if outGrid != nil {
						*outGrid = cell
					}
					return false
				}
			}
		}
		return true
	}
}

func (s *Server) traceWallCell_57C9A0(cell image.Point, start, end types.Pointf, flags MapTraceFlags) []types.Pointf {
	if cell.X < 0 || cell.X >= WallGridSize || cell.Y < 0 || cell.Y >= WallGridSize {
		return nil
	}
	if flags.Has(MapTraceIgnoreNearbyWindows) {
		const nearbyWindowDistance = 60 // GAME.EXE 0057CA13 compares the squared distance at 005840F8.
		cellCenterDX := float32(cell.X)*common.GridStep + common.GridStep/2.0 - start.X
		cellCenterDY := float32(cell.Y)*common.GridStep + common.GridStep/2.0 - start.Y
		if cellCenterDY*cellCenterDY+cellCenterDX*cellCenterDX < nearbyWindowDistance*nearbyWindowDistance {
			flags |= MapTraceIgnoreWindows
		}
	}
	// The trace's ignore-windows bit is inverted for the 0057B500 direction query.
	directionFlags := byte(^flags&MapTraceIgnoreWindows) << 4
	includeDoors := flags.Has(MapTraceIncludeDoors)
	if includeDoors {
		directionFlags |= wallDirectionIncludeDoors
	}
	direction := s.WallDirectionAt_57B500(cell, directionFlags)
	if direction == -1 {
		return nil
	}
	var tile *Wall
	if includeDoors {
		tile = s.Walls.GetWallAtGridIncludingDoors_4105E0(cell)
	} else {
		tile = s.Walls.GetWallAtGrid(cell)
	}
	if tile == nil {
		return nil
	}
	if secret := tile.Secret(); flags.Has(MapTraceIgnoreTouchActivatedSecrets) && secret != nil && secret.Flags&SecretWallFlagOpensOnTouch != 0 {
		return nil
	}
	definitionFlags := s.Walls.DefByInd(int(tile.TileIndex)).Flags
	if definitionFlags&wallDefSkipRayTrace != 0 || flags.Has(MapTraceSightBlockingWallsOnly) && definitionFlags&WallDefBlocksSight == 0 {
		return nil
	}
	minX := start.X
	maxX := end.X
	if start.X >= end.X {
		minX, maxX = maxX, minX
	}
	minY := start.Y
	maxY := end.Y
	if start.Y >= end.Y {
		minY, maxY = maxY, minY
	}
	cellOrigin := types.Pointf{
		X: float32(common.GridStep * cell.X),
		Y: float32(common.GridStep * cell.Y),
	}
	var left types.Pointf
	if direction != 0 {
		left = intersectPositiveWallDiagonal_57CD30(start, end, cellOrigin)
	}
	var right types.Pointf
	if direction != 1 {
		right = intersectNegativeWallDiagonal_57CD70(start, end, cellOrigin.Add(types.Pointf{X: common.GridStep}))
	}
	var intersections []types.Pointf
	if segment := wallRaySegments_5D37B8[2*int(direction)+0]; segment.Present != 0 &&
		cellOrigin.X+segment.MinXOffset <= left.X &&
		cellOrigin.X+segment.MaxXOffset >= left.X &&
		left.X >= minX && left.X <= maxX &&
		left.Y >= minY && left.Y <= maxY {
		intersections = append(intersections, left)
	}
	if segment := wallRaySegments_5D37B8[2*int(direction)+1]; segment.Present != 0 &&
		cellOrigin.X+segment.MinXOffset <= right.X &&
		cellOrigin.X+segment.MaxXOffset >= right.X &&
		right.X >= minX && right.X <= maxX &&
		right.Y >= minY && right.Y <= maxY {
		intersections = append(intersections, right)
	}
	if len(intersections) == 2 {
		dxl := start.X - left.X
		dxr := start.X - right.X
		dyl := start.Y - left.Y
		dyr := start.Y - right.Y
		if dyr*dyr+dxr*dxr < dyl*dyl+dxl*dxl {
			intersections[0], intersections[1] = intersections[1], intersections[0]
		}
	}
	return intersections
}

// The original table at 005D37B8 has two 12-byte diagonal ranges per wall direction.
var wallRaySegments_5D37B8 = []struct {
	Present    byte
	MinXOffset float32
	MaxXOffset float32
}{
	{Present: 0, MinXOffset: 0, MaxXOffset: 0},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 0, MinXOffset: 0, MaxXOffset: 0},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 11.5},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 11.5, MaxXOffset: 23},
	{Present: 1, MinXOffset: 11.5, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 11.5},
	{Present: 1, MinXOffset: 0, MaxXOffset: 11.5},
	{Present: 1, MinXOffset: 11.5, MaxXOffset: 23},
	{Present: 1, MinXOffset: 11.5, MaxXOffset: 23},
	{Present: 1, MinXOffset: 11.5, MaxXOffset: 23},
	{Present: 1, MinXOffset: 11.5, MaxXOffset: 23},
	{Present: 1, MinXOffset: 0, MaxXOffset: 11.5},
	{Present: 1, MinXOffset: 0, MaxXOffset: 11.5},
	{Present: 1, MinXOffset: 0, MaxXOffset: 11.5},
}

func intersectPositiveWallDiagonal_57CD30(start, end, anchor types.Pointf) types.Pointf {
	dx := end.X - start.X
	dy := end.Y - start.Y
	distanceAlongDiagonal := ((anchor.Y-start.Y)*dx - (anchor.X-start.X)*dy) / (dy - dx)
	return anchor.Add(types.Pointf{X: distanceAlongDiagonal, Y: distanceAlongDiagonal})
}

func intersectNegativeWallDiagonal_57CD70(start, end, anchor types.Pointf) types.Pointf {
	dx := end.X - start.X
	dy := end.Y - start.Y
	distanceAlongDiagonal := ((anchor.Y-start.Y)*dx - (anchor.X-start.X)*dy) / (-dy - dx)
	return anchor.Add(types.Pointf{X: -distanceAlongDiagonal, Y: distanceAlongDiagonal})
}
