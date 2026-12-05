package server

import (
	"encoding/json"
	"image"
	"strings"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type serverWaypoints struct {
	List                            *Waypoint
	Pending                         *Waypoint
	teleportWaypointCount_83C804    int
	nearestWaypointDistance_81B184  float32
	nearestWaypoint_81B198          *Waypoint
	waypointSearchGeneration_81B1A4 uint32
}

func (s *serverWaypoints) First() *Waypoint { // nox_xxx_waypointGetList_579860
	return s.List
}

func (s *serverWaypoints) All() []*Waypoint {
	var out []*Waypoint
	for w := s.First(); w != nil; w = w.Next() {
		out = append(out, w)
	}
	return out
}

func (s *serverWaypoints) NextWaypointIndex_5798C0() uint32 {
	nextInd := uint32(1)
	for it := s.List; it != nil; it = it.WpNext {
		if nextInd <= it.Index {
			nextInd = it.Index + 1
		}
	}
	return nextInd
}

func (s *serverWaypoints) RebuildWaypointLinkFlags_579A30() {
	for wp := s.List; wp != nil; wp = wp.WpNext {
		wp.LinkFlags = 0
		for i := 0; i < int(wp.LinkCount); i++ {
			pt := &wp.Links[i]
			wp.LinkFlags |= pt.LinkFlags
		}
		for wp2 := s.List; wp2 != nil; wp2 = wp2.WpNext {
			for i := 0; i < int(wp2.LinkCount); i++ {
				pt := &wp2.Links[i]
				if pt.Waypoint == wp {
					wp.LinkFlags |= pt.LinkFlags
				}
			}
		}
	}
}

func (s *serverWaypoints) FindWaypointNear_579AD0(pos types.Pointf) *Waypoint {
	var out *Waypoint
	min := float32(100.0)
	for it := s.List; it != nil; it = it.WpNext {
		dx := float64(it.WorldPosition.X - pos.X)
		dy := float64(it.WorldPosition.Y - pos.Y)
		dd := dy*dy + dx*dx
		if dd < float64(min) {
			min = float32(dd)
			out = it
		}
	}
	return out
}

func (s *serverWaypoints) AllocatePendingWaypoint_579970(ind int, pos types.Pointf) *Waypoint {
	wp, _ := alloc.New(Waypoint{})
	wp.Index = uint32(ind)
	wp.WorldPosition = pos
	wp.Flags |= 0x1
	wp.WpNext = s.Pending
	s.Pending = wp
	return wp
}

func (s *serverWaypoints) FirstPendingWaypoint_579890() *Waypoint {
	return s.Pending
}

func (s *serverWaypoints) ByInd(waypointIndex int) *Waypoint { // GAME.EXE 00579C40.
	for it := s.List; it != nil; it = it.WpNext {
		if it.Index == uint32(waypointIndex) {
			return it
		}
	}
	return nil
}

func (s *serverWaypoints) ByID(id string) *Waypoint {
	for w := s.List; w != nil; w = w.WpNext {
		if w.EqualID(id) {
			return w
		}
	}
	return nil
}

func (s *serverWaypoints) PendingByInd(waypointIndex int) *Waypoint { // GAME.EXE 00579C80.
	for it := s.Pending; it != nil; it = it.WpNext {
		if it.Index == uint32(waypointIndex) {
			return it
		}
	}
	return nil
}

func (s *serverWaypoints) PendingByOriginalIndex(id uint32) *Waypoint {
	for it := s.Pending; it != nil; it = it.WpNext {
		if it.OriginalIndex == id {
			return it
		}
	}
	return nil
}

func (s *serverWaypoints) RenumberAndLinkPendingWaypoints_579D20() {
	ind := s.NextWaypointIndex_5798C0()
	for it := s.Pending; it != nil; it = it.WpNext {
		it.OriginalIndex = it.Index
		it.Index = ind
		ind++
	}
	for it := s.Pending; it != nil; it = it.WpNext {
		j := 0
		for i := 0; i < int(it.LinkCount); i++ {
			pt := &it.Links[j]
			pt.Waypoint = s.PendingByOriginalIndex(it.PendingLinkIndices[i])
			if pt.Waypoint != nil {
				j++
			}
		}
		it.LinkCount = uint8(j)
	}
}

func (s *serverWaypoints) ResolvePendingWaypointLinks_579CA0() int32 {
	for it := s.Pending; it != nil; it = it.WpNext {
		it.OriginalIndex = it.Index
	}
	for it := s.Pending; it != nil; it = it.WpNext {
		if int32(it.LinkCount) != 0 {
			for i := 0; i < int(it.LinkCount); i++ {
				pt := &it.Links[i]
				pt.Waypoint = s.PendingByOriginalIndex(it.PendingLinkIndices[i])
				if pt.Waypoint == nil {
					return 0
				}
			}
		}
	}
	return 1
}

type WaypointSub struct {
	Waypoint  *Waypoint
	LinkFlags byte // PE32 +0x04. Per-link mask combined at 00579A5C.
	_         [3]byte
}

type Waypoint struct {
	Index                uint32          // 0, 0
	OriginalIndex        uint32          // PE32 +0x004. 00579CAB preserves the source index for link lookup.
	WorldPosition        types.Pointf    `json:"PosVec"` // PE32 +0x08. The map index reads X and Y at file offsets 0x1179C3 and 0x1179D2.
	NameBuf              [76]byte        // 4, 16
	Links                [32]WaypointSub // PE32 +0x05C. Links begin at the base used by 00579CD3.
	PendingLinkIndices   [32]uint32      // PE32 +0x15C. Source waypoint indexes are read at 00579CDC during link resolution.
	LinkCount            byte            // PE32 +0x1DC. Link count read by 00579CC7.
	LinkFlags            byte            // PE32 +0x1DD. 00579A30 combines the masks of incoming and outgoing links.
	_                    [2]byte
	Flags                uint32    // 480
	WpNext               *Waypoint // 484
	WpPrev               *Waypoint // 488
	KeyX                 uint16    // 492
	KeyY                 uint16    // 494
	BucketNext           *Waypoint // PE32 +0x1F0. Next waypoint in the spatial bucket, written at 00517A2A.
	BucketPrev           *Waypoint // PE32 +0x1F4. Previous waypoint in the spatial bucket, written at 00517A02.
	PathVisitGeneration  uint32    // PE32 +0x1F8. 00548036 stamps a visited node.
	PathParentPE32       uint32    // PE32 +0x1FC. 00548020 stores the node's predecessor.
	PathFrontierNextPE32 uint32    // PE32 +0x200. 00548026 links the next node in the breadth layer.
}

func (w *Waypoint) C() unsafe.Pointer {
	return unsafe.Pointer(w)
}

func (w *Waypoint) ID() string {
	return w.Name()
}

func (w *Waypoint) SetID(id string) {
	w.SetName(id)
}

func (w *Waypoint) Name() string {
	if w == nil {
		return ""
	}
	return alloc.GoStringS(w.NameBuf[:])
}

func (w *Waypoint) SetName(name string) {
	alloc.StrCopyZero(w.NameBuf[:], name)
}

func (w *Waypoint) EqualID(id2 string) bool {
	id := w.ID()
	if id == "" {
		return false
	}
	return id == id2 || strings.HasSuffix(id, ":"+id2)
}

func (w *Waypoint) Next() *Waypoint { // sub_5798A0
	return w.WpNext
}

func (w *Waypoint) Ind() int {
	return int(w.Index)
}

func (w *Waypoint) ScriptID() int {
	return int(w.Index)
}

func (w *Waypoint) WaypointScriptID() int {
	return int(w.Index)
}

func (w *Waypoint) String() string {
	return "Waypoint(" + w.ID() + ")"
}

func (w *Waypoint) IsEnabled() bool {
	return w != nil && w.Flags&0x1 != 0
}

func (w *Waypoint) Enable(enable bool) {
	if enable {
		w.Flags |= 0x1
	} else {
		w.Flags &^= 0x1
	}
}

func (w *Waypoint) Toggle() bool {
	w.Flags ^= 0x1
	return w.IsEnabled()
}

func (w *Waypoint) Pos() types.Pointf {
	if w == nil {
		return types.Pointf{}
	}
	return w.WorldPosition
}

func (w *Waypoint) SetPos(p types.Pointf) {
	w.WorldPosition = p
}

func (w *Waypoint) HasAnyLinkFlag_579EE0(mask byte) bool { // sub_579EE0
	return mask&w.LinkFlags != 0
}

type debugWaypoint struct {
	Ind       int          `json:"ind"`
	ID        string       `json:"id,omitempty"`
	ScriptID  int          `json:"script_id,omitempty"`
	Pos       types.Pointf `json:"pos"`
	Flags     uint32       `json:"flags,omitempty"`
	LinkFlags byte         `json:"flags2,omitempty"`
}

func (w *Waypoint) dump() *debugWaypoint {
	if w == nil {
		return nil
	}
	return &debugWaypoint{
		Ind:       w.Ind(),
		ID:        w.ID(),
		ScriptID:  w.ScriptID(),
		Pos:       w.Pos(),
		Flags:     w.Flags,
		LinkFlags: w.LinkFlags,
	}
}

func (w *Waypoint) MarshalJSON() ([]byte, error) {
	return json.Marshal(w.dump())
}

func (s *Server) NewWaypoint(pos types.Pointf) *Waypoint {
	wp, _ := alloc.New(Waypoint{})
	index := s.WPs.NextWaypointIndex_5798C0()
	flags := int32(wp.Flags)
	wp.Index = index
	wp.WorldPosition = pos
	wp.Flags = uint32(flags | 1)
	wp.WpNext = s.WPs.List
	if s.WPs.List != nil {
		s.WPs.List.WpPrev = wp
	}
	s.WPs.List = wp
	if noxflags.HasGame(1) {
		s.Map.RegisterWaypointInMap_5179B0(wp)
	}
	return wp
}

func (s *Server) StageWaypoint_579E90(wp *Waypoint) {
	wp.Flags |= 0x1000000
	wp.WpNext = s.WPs.Pending
	if s.WPs.Pending != nil {
		s.WPs.Pending.WpPrev = wp
	}
	s.WPs.Pending = wp
	if noxflags.HasGame(1) {
		s.Map.RegisterWaypointInMap_5179B0(wp)
	}
}

func (s *Server) FindNearestVisibleWaypoint_518460(pos types.Pointf, linkMask byte, scanLinks bool) *Waypoint {
	s.WPs.waypointSearchGeneration_81B1A4++
	s.WPs.nearestWaypointDistance_81B184 = 1000.0
	var found *Waypoint
	for r := float32(0.0); r < 1000.0; {
		x1 := RoundCoord(pos.X - r)
		y1 := RoundCoord(pos.Y - r)
		x2 := RoundCoord(pos.X + r)
		y2 := RoundCoord(pos.Y + r)
		s.WPs.nearestWaypoint_81B198 = nil
		s.scanVisibleWaypoints_518550(image.Rect(x1, y1, x2, y2), pos, linkMask, scanLinks)
		if s.WPs.nearestWaypoint_81B198 != nil {
			found = s.WPs.nearestWaypoint_81B198
			r = s.WPs.nearestWaypointDistance_81B184
		} else {
			if found != nil {
				return found
			}
			r += 85.0
		}
	}
	return found
}

func (s *Server) scanVisibleWaypoints_518550(rect image.Rectangle, pos types.Pointf, linkMask byte, scanLinks bool) {
	s.Map.VisitWaypointsInSearchRect_518550(rect, linkMask, scanLinks, &s.WPs.waypointSearchGeneration_81B1A4, func(it *Waypoint) {
		if dist := pos.Sub(it.Pos()).Len(); dist < float64(s.WPs.nearestWaypointDistance_81B184) {
			if s.MapTraceRayAt(pos, it.Pos(), nil, nil, MapTraceIncludeDoors) {
				s.WPs.nearestWaypoint_81B198 = it
				s.WPs.nearestWaypointDistance_81B184 = float32(dist)
			}
		}
	})
}

func (s *Server) SelectTeleportWaypoint_579F00(out *types.Pointf, unit *Object) int {
	var flag *Object
	if noxflags.HasGame(noxflags.GameModeCTF) && unit != nil {
		for it := s.Objs.First(); it != nil; it = it.Next() {
			if it.Class().Has(object.ClassFlag) && !unit.TeamPtr().SameAs(it.TeamPtr()) {
				flag = it
				break
			}
		}
	}
	s.WPs.teleportWaypointCount_83C804 = 0
	for wp := s.WPs.First(); wp != nil; wp = wp.WpNext {
		if wp.HasAnyLinkFlag_579EE0(0x80) && wp.Flags&1 != 0 {
			s.WPs.teleportWaypointCount_83C804++
		}
	}
	if s.WPs.teleportWaypointCount_83C804 == 0 {
		return 0
	}
	selectedIndex := s.Rand.Logic.IntClamp(0, s.WPs.teleportWaypointCount_83C804-1)
	for wp := s.WPs.First(); wp != nil; wp = wp.WpNext {
		if !wp.HasAnyLinkFlag_579EE0(0x80) {
			continue
		}
		if (wp.Flags & 1) == 0 {
			continue
		}
		if noxflags.HasGame(noxflags.GameModeCTF) && flag != nil && unit != nil {
			flagPosition := (*types.Pointf)(flag.UpdateData)
			if s.MapTraceRayAt(*flagPosition, wp.WorldPosition, nil, nil, MapTraceIncludeDoors|MapTraceIgnoreNearbyWindows) {
				continue
			}
		}
		if selectedIndex == 0 {
			*out = wp.WorldPosition
			return 1
		}
		selectedIndex--
	}
	return 0
}

func (s *Server) Nox_xxx_waypointDeleteAll_579DD0() {
	var next *Waypoint
	for it := s.WPs.First(); it != nil; it = next {
		next = it.WpNext
		if noxflags.HasGame(1) {
			s.Map.UnregisterWaypointFromMap_517A70(it)
		}
		alloc.Free(it)
	}
	s.WPs.List = nil
	s.WPs.Pending = nil
	s.WPs.teleportWaypointCount_83C804 = 0
}

func (s *Server) PublishPendingWaypoints_5799C0() {
	var next *Waypoint
	for it := s.WPs.Pending; it != nil; it = next {
		next = it.WpNext
		if it.Flags&0x1000000 != 0 {
			// The published list owns the payload after a transfer. The
			// temporary list still owns its container. Adopt a CRT payload
			// or keep the existing native allocation.
			alloc.AdoptCAllocation(unsafe.Pointer(it), unsafe.Sizeof(*it))
		}
		it.WpNext = s.WPs.List
		if s.WPs.List != nil {
			s.WPs.List.WpPrev = it
		}
		s.WPs.List = it
		if noxflags.HasGame(1) {
			s.Map.RegisterWaypointInMap_5179B0(it)
		}
	}
	s.WPs.Pending = nil
	s.WPs.RebuildWaypointLinkFlags_579A30()
}
