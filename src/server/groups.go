package server

import (
	"image"
	"strings"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type ServerMapGroups struct {
	AllocGroup   alloc.ClassT[MapGroup]     // GAME.EXE 0083C888 stores the group allocator.
	AllocItem    alloc.ClassT[MapGroupItem] // GAME.EXE 0083C88C stores the item allocator.
	groups       *MapGroup                  // GAME.EXE 0083C890 stores the registered group list head.
	StagedGroups *MapGroupRef               // GAME.EXE 0075ADE0 stores the staged group reference list head.
}

func (s *ServerMapGroups) GetFirstMapGroup() *MapGroup { // nox_server_getFirstMapGroup_57C080
	return s.groups
}

func (s *ServerMapGroups) Init() {
	s.AllocGroup = alloc.NewClassT("ItemGroupInfo", MapGroup{}, 512)
	s.AllocItem = alloc.NewClassT("ItemGroupElement", MapGroupItem{}, 5000)
}

func (s *ServerMapGroups) Reset() {
	s.AllocItem.FreeAllObjects()
	s.AllocGroup.FreeAllObjects()
	s.groups = nil
}

func (s *ServerMapGroups) Free() {
	if s.AllocGroup.Class != nil {
		s.AllocGroup.Free()
	}
	if s.AllocItem.Class != nil {
		s.AllocItem.Free()
	}
	s.groups = nil
}

func (s *ServerMapGroups) allocMapGroup_57C330() *MapGroup {
	if !noxflags.HasGame(noxflags.GameHost | noxflags.GameMapEditor) {
		return nil
	}
	return s.AllocGroup.NewObject()
}

func (s *ServerMapGroups) RegisterMapGroup_57C3B0(group *MapGroup) {
	group.prev = nil
	group.next = s.groups
	if head := s.groups; head != nil {
		head.prev = group
	}
	s.groups = group
}

func (s *ServerMapGroups) NextMapGroupIndex() uint32 {
	var max uint32
	for it := s.GetFirstMapGroup(); it != nil; it = it.Next() {
		if it.GroupIndex+1 > max {
			max = it.GroupIndex + 1
		}
	}
	return max
}

func (s *ServerMapGroups) StageMapGroup_504600(name string, index uint32, kind uint8) {
	group := s.allocMapGroup_57C330()
	if group == nil {
		return
	}
	ref, _ := alloc.New(MapGroupRef{})
	ref.Group = group
	ref.Next = s.StagedGroups
	ref.Prev = nil
	if head := s.StagedGroups; head != nil {
		head.Prev = ref
	}
	s.StagedGroups = ref
	group.next = nil
	group.prev = nil
	group.Items = nil
	group.GroupIndex = index
	group.kind = kind
	alloc.StrCopyZero(group.name[:], name)
}

func (s *ServerMapGroups) AddMapGroupItem_57C130(words []uint32, groupIndex uint32) int32 {
	if words == nil {
		return 0
	}
	if s.groups == nil {
		return 0
	}
	var found *MapGroup
	for g := s.groups; g != nil; g = g.next {
		if g.GroupIndex == groupIndex {
			found = g
			break
		}
	}
	if found == nil {
		return 0
	}
	g := found
	it := s.AllocItem.NewObject()
	if it == nil {
		return 0
	}
	switch g.GroupType() {
	case MapGroupWalls:
		it.IndexOrWallXWord = words[0]
		it.WallYWord = words[1]
	case MapGroupObjects, MapGroupWaypoints, MapGroupGroups:
		it.IndexOrWallXWord = words[0]
	default:
		s.AllocItem.FreeObjectFirst(it)
		return 0
	}
	it.NextItem = g.Items
	it.PrevItem = nil
	if head := g.Items; head != nil {
		head.PrevItem = it
	}
	g.Items = it
	return 1
}

func (s *ServerMapGroups) AddStagedMapGroupItem_5046A0(words []uint32, groupIndex uint32) int {
	if words == nil {
		return 0
	}
	var found *MapGroupRef
	for ref := s.StagedGroups; ref != nil; ref = ref.Next {
		if ref.Group.GroupIndex == groupIndex {
			found = ref
			break
		}
	}
	if found == nil {
		return 0
	}
	ref := found
	item := s.AllocItem.NewObject()
	if item == nil {
		return 0
	}
	switch ref.Group.GroupType() {
	case MapGroupWalls:
		item.IndexOrWallXWord = words[0]
		item.WallYWord = words[1]
	case MapGroupObjects, MapGroupWaypoints, MapGroupGroups:
		item.IndexOrWallXWord = words[0]
	default:
		return 0
	}
	item.PrevItem = nil
	item.NextItem = ref.Group.Items
	if head := ref.Group.Items; head != nil {
		head.PrevItem = item
	}
	ref.Group.Items = item
	return 1
}

func (s *ServerMapGroups) MapLoadAddGroup57C0C0(name string, index uint32, kind byte) int32 {
	group := s.allocMapGroup_57C330()
	if group == nil {
		return 0
	}
	group.GroupIndex = index
	group.kind = kind
	alloc.StrCopyZero(group.name[:], name)
	group.Items = nil
	head := s.groups
	group.prev = nil
	group.next = head
	if s.groups != nil {
		s.groups.prev = group
	}
	s.groups = group
	return 1
}

func (s *ServerMapGroups) GroupByIndex_57C0A0(index int) *MapGroup {
	for p := s.GetFirstMapGroup(); p != nil; p = p.Next() {
		if p.Index() == uint32(index) {
			return p
		}
	}
	return nil
}

// MapGroupType determines the group's type recursively.
func (s *ServerMapGroups) MapGroupType(g *MapGroup) MapGroupKind {
	if g.GroupType() == MapGroupObjects {
		return g.GroupType()
	}
	it := g
	for it.GroupType() != MapGroupWaypoints && it.GroupType() != MapGroupWalls {
		if it.GroupType() != MapGroupGroups || it == nil {
			return 0
		}
		it = s.GroupByIndex_57C0A0(int(it.Items.IndexOrWallXWord))
		if it.GroupType() == MapGroupObjects {
			return it.GroupType()
		}
	}
	return it.GroupType()
}

func (s *ServerMapGroups) GroupByID(id string, typ MapGroupKind) *MapGroup {
	for p := s.GetFirstMapGroup(); p != nil; p = p.Next() {
		if s.MapGroupType(p) != typ {
			continue
		}
		id2 := p.ID()
		if id == id2 || strings.HasSuffix(id2, ":"+id) {
			return p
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

func (it *MapGroupItem) IndexOrWallX() int {
	return int(it.IndexOrWallXWord)
}

func (it *MapGroupItem) WallGridY() int {
	return int(it.WallYWord)
}

func (it *MapGroupItem) Next() *MapGroupItem {
	return it.NextItem
}

type MapGroup struct {
	kind       byte // PE32 +0x00. Group kind stored at 0057C0E4.
	_          [3]byte
	GroupIndex uint32        // PE32 +0x04. Group index stored at 0057C0DA.
	name       [76]byte      // PE32 +0x08. Name copied at 0057C0E6 into the 76-byte field.
	Items      *MapGroupItem // PE32 +0x54. Item list head initialized at 0057C0EF.
	next       *MapGroup     // PE32 +0x58. Next registered group stored at 0057C103.
	prev       *MapGroup     // PE32 +0x5C. Previous registered group stored at 0057C112.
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
	return alloc.GoStringS(g.name[:])
}

func (g *MapGroup) SetID(v string) {
	alloc.StrCopyZero(g.name[:], v)
}

func (g *MapGroup) Next() *MapGroup {
	if g == nil {
		return nil
	}
	return g.next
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
