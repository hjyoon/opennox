package server

import (
	"image"
	"strings"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type ServerMapGroups struct {
	AllocGroup     alloc.ClassT[MapGroup]     // GAME.EXE 0083C888 stores the group allocator.
	AllocItem      alloc.ClassT[MapGroupItem] // GAME.EXE 0083C88C stores the item allocator.
	registeredHead *MapGroup                  // GAME.EXE 0083C890 stores the registered group list head.
	StagedGroups   *MapGroupRef               // GAME.EXE 0075ADE0 stores the staged group reference list head.
}

// GetFirstMapGroup returns the first registered group at GAME.EXE 0057C080.
func (s *ServerMapGroups) GetFirstMapGroup() *MapGroup {
	return s.registeredHead
}

// Init creates the group and member pools at GAME.EXE 0057BFB0.
func (s *ServerMapGroups) Init() {
	s.AllocGroup = alloc.NewClassT("ItemGroupInfo", MapGroup{}, 512)
	s.AllocItem = alloc.NewClassT("ItemGroupElement", MapGroupItem{}, 5000)
}

// Reset empties the registered groups and resets their pools at GAME.EXE 0057C000.
func (s *ServerMapGroups) Reset() {
	s.AllocItem.FreeAllObjects()
	s.AllocGroup.FreeAllObjects()
	s.registeredHead = nil
}

// Free releases both pools at GAME.EXE 0057C030.
func (s *ServerMapGroups) Free() {
	if s.AllocGroup.Class != nil {
		s.AllocGroup.Free()
		s.AllocGroup.Class = nil // 0057C04B clears the released pool.
	}
	if s.AllocItem.Class != nil {
		s.AllocItem.Free()
		s.AllocItem.Class = nil // 0057C063 clears the released pool.
	}
	s.registeredHead = nil
}

func (s *ServerMapGroups) allocMapGroup_57C330() *MapGroup {
	if !noxflags.HasGame(noxflags.GameHost | noxflags.GameMapEditor) {
		return nil
	}
	return s.AllocGroup.NewObject()
}

func (s *ServerMapGroups) RegisterMapGroup_57C3B0(group *MapGroup) {
	group.previousRegisteredGroup = nil
	group.nextRegisteredGroup = s.registeredHead
	if head := s.registeredHead; head != nil {
		head.previousRegisteredGroup = group
	}
	s.registeredHead = group
}

// NextMapGroupIndex follows the unsigned index comparisons at 0057BF8F.
// If an index wraps to zero, the subsequent groups participate again.
func (s *ServerMapGroups) NextMapGroupIndex() uint32 {
	var nextIndex uint32
	for group := s.GetFirstMapGroup(); group != nil; group = group.Next() {
		if group.GroupIndex >= nextIndex {
			nextIndex = group.GroupIndex + 1
		}
	}
	return nextIndex
}

// StageMapGroup_504600 puts a generated group in the area template list.
// GAME.EXE PE32 file offset 0x104600.
func (s *ServerMapGroups) StageMapGroup_504600(name string, index uint32, kind uint8) {
	ref := new(MapGroupRef)
	group := s.allocMapGroup_57C330()
	if group == nil {
		return
	}
	ref.Group = group
	ref.Next = s.StagedGroups
	if head := s.StagedGroups; head != nil {
		head.Prev = ref
	}
	s.StagedGroups = ref
	group.nextRegisteredGroup = nil
	group.previousRegisteredGroup = nil
	group.Items = nil
	group.GroupIndex = index
	group.kind = kind
	group.SetID(name)
}

// AddMapGroupItem_57C130 prepends a member to the specified registered group.
// GAME.EXE PE32 file offset 0x17C130.
func (s *ServerMapGroups) AddMapGroupItem_57C130(words []uint32, groupIndex uint32) int32 {
	return s.addRegisteredGroupItem(words, groupIndex, s.AllocItem.NewObject, s.AllocItem.FreeObjectFirst)
}

func (s *ServerMapGroups) addRegisteredGroupItem(words []uint32, groupIndex uint32, allocate func() *MapGroupItem, release func(*MapGroupItem)) int32 {
	if words == nil {
		return 0
	}
	group := s.GroupByIndex_57C0A0(int(int32(groupIndex)))
	if group == nil {
		return 0
	}
	kind := group.GroupType() // GAME.EXE 0057C16B saves the kind before allocation.
	member := allocate()
	if member == nil {
		return 0
	}
	if !member.assignMapGroupWords(kind, words) {
		release(member)
		return 0
	}
	group.prependMember(member)
	return 1
}

// AddStagedMapGroupItem_5046A0 adds a member to the matching staged group.
// GAME.EXE PE32 file offset 0x1046A0.
func (s *ServerMapGroups) AddStagedMapGroupItem_5046A0(words []uint32, groupIndex uint32) int {
	return s.addStagedGroupItem(words, groupIndex, s.AllocItem.NewObject)
}

func (s *ServerMapGroups) addStagedGroupItem(words []uint32, groupIndex uint32, allocate func() *MapGroupItem) int {
	if words == nil {
		return 0
	}
	for ref := s.StagedGroups; ref != nil; ref = ref.Next {
		if ref.Group.GroupIndex != groupIndex {
			continue
		}
		member := allocate()
		if member == nil {
			return 0
		}
		// GAME.EXE 005046CA reloads the group through the matched reference.
		group := ref.Group
		if !member.assignMapGroupWords(group.GroupType(), words) {
			return 0
		}
		group.prependMember(member)
		return 1
	}
	return 0
}

func (member *MapGroupItem) assignMapGroupWords(kind MapGroupKind, words []uint32) bool {
	switch kind {
	case MapGroupWalls:
		member.IndexOrWallXWord = words[0]
		member.WallYWord = words[1]
	case MapGroupObjects, MapGroupWaypoints, MapGroupGroups:
		member.IndexOrWallXWord = words[0]
	default:
		return false
	}
	return true
}

func (group *MapGroup) prependMember(member *MapGroupItem) {
	member.PrevItem = nil
	member.NextItem = group.Items
	if first := group.Items; first != nil {
		first.PrevItem = member
	}
	group.Items = member
}

// MapLoadAddGroup57C0C0 creates a registered group from a map record.
// GAME.EXE PE32 file offset 0x17C0C0.
func (s *ServerMapGroups) MapLoadAddGroup57C0C0(name string, index uint32, kind byte) int32 {
	group := s.allocMapGroup_57C330()
	if group == nil {
		return 0
	}
	group.GroupIndex = index
	group.kind = kind
	clear(group.scriptName[:])
	group.SetID(name)
	group.Items = nil
	s.RegisterMapGroup_57C3B0(group)
	return 1
}

// GroupByIndex_57C0A0 searches the registered list by its PE32 index word.
func (s *ServerMapGroups) GroupByIndex_57C0A0(index int) *MapGroup {
	for group := s.GetFirstMapGroup(); group != nil; group = group.Next() {
		if group.Index() == uint32(index) {
			return group
		}
	}
	return nil
}

// MapGroupType follows the first member of each nested group at GAME.EXE
// 0057C2D0. A missing first member follows the original script lookup fault.
func (s *ServerMapGroups) MapGroupType(group *MapGroup) MapGroupKind {
	for {
		switch kind := group.GroupType(); kind {
		case MapGroupObjects, MapGroupWaypoints, MapGroupWalls:
			return kind
		case MapGroupGroups:
			group = s.GroupByIndex_57C0A0(group.Items.IndexOrWallX())
		default:
			// The original reports "Undefined" and returns kind zero.
			return MapGroupObjects
		}
	}
}

// GroupByID selects the first registered group whose resolved kind and
// script name match at GAME.EXE 0057C280, PE32 file offset 0x17C280.
func (s *ServerMapGroups) GroupByID(query string, expectedKind MapGroupKind) *MapGroup {
	for group := s.GetFirstMapGroup(); group != nil; group = group.Next() {
		if s.MapGroupType(group) == expectedKind && sameScriptName_4DA3F0(group.ID(), query) {
			return group
		}
	}
	return nil
}

type MapGroupKind byte

const (
	MapGroupObjects   = MapGroupKind(0)
	MapGroupWaypoints = MapGroupKind(1)
	MapGroupWalls     = MapGroupKind(2)
	MapGroupGroups    = MapGroupKind(3)
)

// MapGroupRef is a Go-owned staging link. Groups and members use their native-layout pools.
type MapGroupRef struct {
	Group *MapGroup    // PE32 +0x00. Group pointer stored at 00504620.
	Next  *MapGroupRef // PE32 +0x04. Next staged reference stored at 00504631.
	Prev  *MapGroupRef // PE32 +0x08. Previous staged reference stored at 0050463D.
}

type MapGroupItem struct {
	IndexOrWallXWord uint32        // PE32 +0x00. 005046E7 writes the wall grid X. 005046F7 writes the member index for other group kinds.
	WallYWord        uint32        // PE32 +0x04. Wall grid Y stored at 005046EC.
	NextItem         *MapGroupItem // PE32 +0x08. Next item stored at 00504705.
	PrevItem         *MapGroupItem // PE32 +0x0C. Previous item cleared at 005046F9 for a new list head.
}

func (it *MapGroupItem) C() unsafe.Pointer {
	return unsafe.Pointer(it)
}

// IndexOrWallX widens the PE32 member word as a signed coordinate or script ID.
func (member *MapGroupItem) IndexOrWallX() int {
	return int(int32(member.IndexOrWallXWord))
}

func (member *MapGroupItem) WallGridY() int {
	return int(int32(member.WallYWord))
}

func (it *MapGroupItem) Next() *MapGroupItem {
	return it.NextItem
}

type MapGroup struct {
	kind                    byte // PE32 +0x00. Group kind stored at 0057C0E4.
	_                       [3]byte
	GroupIndex              uint32        // PE32 +0x04. Group index stored at 0057C0DA.
	scriptName              [76]byte      // PE32 +0x08. Script name copied at 0057C0E6.
	Items                   *MapGroupItem // PE32 +0x54. Item list head initialized at 0057C0EF.
	nextRegisteredGroup     *MapGroup     // PE32 +0x58. Next registered group stored at 0057C103.
	previousRegisteredGroup *MapGroup     // PE32 +0x5C. Previous registered group stored at 0057C112.
}

func (g *MapGroup) C() unsafe.Pointer {
	return unsafe.Pointer(g)
}

// GroupType gets the group type (non-recursively).
func (g *MapGroup) GroupType() MapGroupKind {
	return MapGroupKind(g.kind)
}

func (g *MapGroup) Index() uint32 {
	return g.GroupIndex
}

func (g *MapGroup) ID() string {
	return alloc.GoStringS(g.scriptName[:])
}

func (g *MapGroup) SetID(name string) {
	name, _, _ = strings.Cut(name, "\x00")
	alloc.StrCopyZero(g.scriptName[:], name)
}

// Next reads the registered-group successor at GAME.EXE 0057C090.
func (g *MapGroup) Next() *MapGroup {
	if g == nil {
		return nil
	}
	return g.nextRegisteredGroup
}

func (g *MapGroup) First() *MapGroupItem {
	if g == nil {
		return nil
	}
	return g.Items
}

func EachObject(s *Server, g *MapGroup, fnc func(obj *Object) bool) {
	if g == nil {
		return
	}
	switch g.GroupType() {
	case MapGroupObjects:
		for it := g.First(); it != nil; it = it.Next() {
			if obj := s.Objs.GetObjectByInd(it.IndexOrWallX()); obj != nil {
				if !fnc(obj) {
					return
				}
			}
		}
	}
}

// EachObjectRecursive is the early-stop helper for modern callers. Use
// ForEachGroup502670 when the original no-stop callback contract is required.
func EachObjectRecursive(s *Server, g *MapGroup, fnc func(obj *Object) bool) bool {
	if g == nil {
		return true // just skip this group
	}
	switch g.GroupType() {
	case MapGroupObjects:
		for it := g.First(); it != nil; it = it.Next() {
			if obj := s.Objs.GetObjectByInd(it.IndexOrWallX()); obj != nil {
				if !fnc(obj) {
					return false
				}
			}
		}
	case MapGroupGroups:
		for it := g.First(); it != nil; it = it.Next() {
			if !EachObjectRecursive(s, s.MapGroups.GroupByIndex_57C0A0(it.IndexOrWallX()), fnc) {
				return false
			}
		}
	}
	return true
}

func EachWaypointRecursive(s *Server, g *MapGroup, fnc func(wp *Waypoint) bool) bool {
	if g == nil {
		return true
	}
	switch g.GroupType() {
	case MapGroupWaypoints:
		for it := g.First(); it != nil; it = it.Next() {
			if wp := s.WPs.ByInd(it.IndexOrWallX()); wp != nil {
				if !fnc(wp) {
					return false
				}
			}
		}
	case MapGroupGroups:
		for it := g.First(); it != nil; it = it.Next() {
			if !EachWaypointRecursive(s, s.MapGroups.GroupByIndex_57C0A0(it.IndexOrWallX()), fnc) {
				return false
			}
		}
	}
	return true
}

func EachWallRecursive(s *Server, g *MapGroup, fnc func(w *Wall) bool) bool {
	if g == nil {
		return true
	}
	switch g.GroupType() {
	case MapGroupWalls:
		for it := g.First(); it != nil; it = it.Next() {
			if w := s.Walls.GetWallAtGrid(image.Pt(it.IndexOrWallX(), it.WallGridY())); w != nil {
				if !fnc(w) {
					return false
				}
			}
		}
	case MapGroupGroups:
		for it := g.First(); it != nil; it = it.Next() {
			if !EachWallRecursive(s, s.MapGroups.GroupByIndex_57C0A0(it.IndexOrWallX()), fnc) {
				return false
			}
		}
	}
	return true
}
