package server

import (
	"encoding/json"
	"image"
	"strings"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/internal/thingbin"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	WaypointFlagEnabled    uint32 = 0x00000001 // GAME.EXE 005126E2 and 005127A2.
	WaypointFlagInMapIndex uint32 = 0x00000002 // GAME.EXE 005179B6 and 00517A74.
	WaypointFlagGenerated  uint32 = 0x01000000 // GAME.EXE 00579E84 and 00579E9B.
	WaypointLinkTeleport   byte   = 0x80       // GAME.EXE 00579F79 and 00579FDC.
)

type serverWaypoints struct {
	List                            *Waypoint // GAME.EXE 0083C7FC, published map waypoints.
	Pending                         *Waypoint // GAME.EXE 0083C800, waypoints pending resolution and publication.
	teleportWaypointCount_83C804    int
	nearestWaypointDistance_81B184  float32
	nearestWaypoint_81B198          *Waypoint
	waypointSearchGeneration_81B1A4 uint32
}

// First reads the published list at GAME.EXE 00579860, PE32 file offset 0x179860.
func (s *serverWaypoints) First() *Waypoint {
	return s.List
}

func (s *serverWaypoints) All() []*Waypoint {
	var out []*Waypoint
	for w := s.First(); w != nil; w = w.Next() {
		out = append(out, w)
	}
	return out
}

// NextWaypointIndex_5798C0 advances past each published index, with DWORD wrap.
// GAME.EXE PE32 file offset 0x1798C0.
func (s *serverWaypoints) NextWaypointIndex_5798C0() uint32 {
	nextIndex := uint32(1)
	for waypoint := s.First(); waypoint != nil; waypoint = waypoint.Next() {
		if nextIndex <= waypoint.Index {
			nextIndex = waypoint.Index + 1
		}
	}
	return nextIndex
}

// RebuildWaypointLinkFlags_579A30 combines outgoing and incoming link masks.
// GAME.EXE PE32 file offset 0x179A30.
func (s *serverWaypoints) RebuildWaypointLinkFlags_579A30() {
	for waypoint := s.First(); waypoint != nil; waypoint = waypoint.Next() {
		waypoint.LinkFlags = 0
		for _, link := range waypoint.Links[:waypoint.LinkCount] {
			waypoint.LinkFlags |= link.LinkFlags
		}
		for source := s.First(); source != nil; source = source.Next() {
			for _, link := range source.Links[:source.LinkCount] {
				if link.Waypoint == waypoint {
					waypoint.LinkFlags |= link.LinkFlags
				}
			}
		}
	}
}

// FindWaypointNear_579AD0 selects a waypoint within ten world units.
// GAME.EXE PE32 file offset 0x179AD0. The best squared distance spills to
// binary32 at 00579B0C after a precision-53 comparison.
func (s *serverWaypoints) FindWaypointNear_579AD0(pos types.Pointf) *Waypoint {
	var nearest *Waypoint
	bestDistanceSquared := float32(100)
	for waypoint := s.First(); waypoint != nil; waypoint = waypoint.Next() {
		distanceSquared := pointDistanceSquared53(waypoint.WorldPosition, pos)
		// 00579B07 tests x87 C0, set by both less-than and unordered results.
		if !(distanceSquared >= float64(bestDistanceSquared)) {
			bestDistanceSquared = legacycrt.Float32TowardZero(distanceSquared)
			nearest = waypoint
		}
	}
	return nearest
}

// AllocatePendingWaypoint_579970 prepends a waypoint decoded from a map section.
// GAME.EXE PE32 file offset 0x179970.
func (s *serverWaypoints) AllocatePendingWaypoint_579970(waypointIndex int, pos types.Pointf) *Waypoint {
	waypoint, _ := alloc.New(Waypoint{})
	waypoint.Index = uint32(waypointIndex)
	waypoint.WorldPosition = pos
	waypoint.Flags |= WaypointFlagEnabled
	waypoint.WpNext = s.Pending
	s.Pending = waypoint
	return waypoint
}

// FirstPendingWaypoint_579890 reads the pending list at PE32 file offset 0x179890.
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
	for waypoint := s.First(); waypoint != nil; waypoint = waypoint.Next() {
		if waypoint.EqualID(id) {
			return waypoint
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

// PendingByOriginalIndex resolves a saved index at GAME.EXE 00579C60.
func (s *serverWaypoints) PendingByOriginalIndex(originalIndex uint32) *Waypoint {
	for waypoint := s.FirstPendingWaypoint_579890(); waypoint != nil; waypoint = waypoint.Next() {
		if waypoint.OriginalIndex == originalIndex {
			return waypoint
		}
	}
	return nil
}

// RenumberAndLinkPendingWaypoints_579D20 assigns generated waypoints fresh
// indices and resolves internal links. GAME.EXE PE32 file offset 0x179D20.
func (s *serverWaypoints) RenumberAndLinkPendingWaypoints_579D20() {
	nextIndex := s.NextWaypointIndex_5798C0()
	for waypoint := s.FirstPendingWaypoint_579890(); waypoint != nil; waypoint = waypoint.Next() {
		waypoint.OriginalIndex = waypoint.Index
		waypoint.Index = nextIndex
		nextIndex++
	}
	for waypoint := s.FirstPendingWaypoint_579890(); waypoint != nil; waypoint = waypoint.Next() {
		resolvedCount := 0
		for _, targetIndex := range waypoint.PendingLinkIndices[:waypoint.LinkCount] {
			link := &waypoint.Links[resolvedCount]
			// 00579D7A compacts the pointers and retains the masks in their slots.
			link.Waypoint = s.PendingByOriginalIndex(targetIndex)
			if link.Waypoint != nil {
				resolvedCount++
			}
		}
		waypoint.LinkCount = uint8(resolvedCount)
	}
}

// ResolvePendingWaypointLinks_579CA0 keeps original indices for a loaded map.
// GAME.EXE PE32 file offset 0x179CA0. An unresolved destination stops the pass.
func (s *serverWaypoints) ResolvePendingWaypointLinks_579CA0() int32 {
	for waypoint := s.FirstPendingWaypoint_579890(); waypoint != nil; waypoint = waypoint.Next() {
		waypoint.OriginalIndex = waypoint.Index
	}
	for waypoint := s.FirstPendingWaypoint_579890(); waypoint != nil; waypoint = waypoint.Next() {
		for slot, targetIndex := range waypoint.PendingLinkIndices[:waypoint.LinkCount] {
			destination := s.PendingByOriginalIndex(targetIndex)
			waypoint.Links[slot].Waypoint = destination
			if destination == nil {
				return 0
			}
		}
	}
	return 1
}

type WaypointSub struct {
	Waypoint  *Waypoint // PE32 +0x00. Destination pointer written at 00579CE7.
	LinkFlags byte      // PE32 +0x04. Per-link mask combined at 00579A5C.
	_         [3]byte
}

type Waypoint struct {
	Index                uint32          // PE32 +0x000. Published index compared at 00579C4D.
	OriginalIndex        uint32          // PE32 +0x004. 00579CAB preserves the source index for link lookup.
	WorldPosition        types.Pointf    `json:"PosVec"` // PE32 +0x08. The map index reads X and Y at file offsets 0x1179C3 and 0x1179D2.
	NameBuf              [76]byte        // PE32 +0x010. NUL-terminated script name at 00579E41.
	Links                [32]WaypointSub // PE32 +0x05C. Links begin at the base used by 00579CD3.
	PendingLinkIndices   [32]uint32      // PE32 +0x15C. Source waypoint indexes are read at 00579CDC during link resolution.
	LinkCount            byte            // PE32 +0x1DC. Link count read by 00579CC7.
	LinkFlags            byte            // PE32 +0x1DD. 00579A30 combines the masks of incoming and outgoing links.
	_                    [2]byte
	Flags                uint32    // PE32 +0x1E0. Enabled, spatial-index and generation flags.
	WpNext               *Waypoint // PE32 +0x1E4. Next in the published or pending list.
	WpPrev               *Waypoint // PE32 +0x1E8. Previous in the list, set at 005799E6.
	BucketColumn         uint16    // PE32 +0x1EC. Spatial bucket column used at 00517A95.
	BucketRow            uint16    // PE32 +0x1EE. Spatial bucket row used at 00517A9C.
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
	name, _, _ = strings.Cut(name, "\x00")
	alloc.StrCopyZero(w.NameBuf[:], name)
}

// EqualID compares the names at GAME.EXE 004DA3F0, called by 00579E46.
// A colon splits the first namespace from the case-sensitive waypoint name.
func (w *Waypoint) EqualID(query string) bool {
	if w == nil {
		return false
	}
	query, _, _ = strings.Cut(query, "\x00")
	storedNamespace, storedName, storedQualified := strings.Cut(w.Name(), ":")
	queryNamespace, queryName, queryQualified := strings.Cut(query, ":")
	if !storedQualified {
		storedName = storedNamespace
	}
	if !queryQualified {
		queryName = queryNamespace
	}
	return storedName == queryName &&
		(!storedQualified || !queryQualified || thingbin.TypeNameKey(storedNamespace) == thingbin.TypeNameKey(queryNamespace))
}

// Next reads the waypoint list successor at GAME.EXE 00579870 and 005798A0.
func (w *Waypoint) Next() *Waypoint {
	if w == nil {
		return nil
	}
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
	return w != nil && w.Flags&WaypointFlagEnabled != 0
}

func (w *Waypoint) Enable(enable bool) {
	if enable {
		w.Flags |= WaypointFlagEnabled
	} else {
		w.Flags &^= WaypointFlagEnabled
	}
}

func (w *Waypoint) Toggle() bool {
	w.Flags ^= WaypointFlagEnabled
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

// NewWaypoint prepends a new, enabled waypoint to the published list.
// GAME.EXE 005798F0, PE32 file offset 0x1798F0.
func (s *Server) NewWaypoint(pos types.Pointf) *Waypoint {
	waypoint, _ := alloc.New(Waypoint{})
	waypoint.Index = s.WPs.NextWaypointIndex_5798C0()
	waypoint.WorldPosition = pos
	waypoint.Flags |= WaypointFlagEnabled
	waypoint.WpNext = s.WPs.List
	if waypoint.WpNext != nil {
		waypoint.WpNext.WpPrev = waypoint
	}
	s.WPs.List = waypoint
	if noxflags.HasGame(noxflags.GameHost) {
		s.Map.RegisterWaypointInMap_5179B0(waypoint)
	}
	return waypoint
}

// StageWaypoint_579E90 links a generated waypoint into the pending list.
// GAME.EXE PE32 file offset 0x179E90.
func (s *Server) StageWaypoint_579E90(waypoint *Waypoint) {
	waypoint.Flags |= WaypointFlagGenerated
	waypoint.WpNext = s.WPs.Pending
	if waypoint.WpNext != nil {
		waypoint.WpNext.WpPrev = waypoint
	}
	s.WPs.Pending = waypoint
	if noxflags.HasGame(noxflags.GameHost) {
		s.Map.RegisterWaypointInMap_5179B0(waypoint)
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
		if wp.HasAnyLinkFlag_579EE0(WaypointLinkTeleport) && wp.IsEnabled() {
			s.WPs.teleportWaypointCount_83C804++
		}
	}
	if s.WPs.teleportWaypointCount_83C804 == 0 {
		return 0
	}
	selectedIndex := s.Rand.Logic.IntClamp(0, s.WPs.teleportWaypointCount_83C804-1)
	for wp := s.WPs.First(); wp != nil; wp = wp.WpNext {
		if !wp.HasAnyLinkFlag_579EE0(WaypointLinkTeleport) {
			continue
		}
		if !wp.IsEnabled() {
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

// DeleteMapWaypoints_579DD0 releases the published waypoints and clears list heads.
// GAME.EXE PE32 file offset 0x179DD0.
func (s *Server) DeleteMapWaypoints_579DD0() {
	for waypoint := s.WPs.First(); waypoint != nil; {
		next := waypoint.Next()
		if noxflags.HasGame(noxflags.GameHost) {
			s.Map.UnregisterWaypointFromMap_517A70(waypoint)
		}
		alloc.Free(waypoint)
		waypoint = next
	}
	s.WPs.List = nil
	s.WPs.Pending = nil
	s.WPs.teleportWaypointCount_83C804 = 0
}

// PublishPendingWaypoints_5799C0 prepends each pending waypoint in turn and
// rebuilds the link masks. GAME.EXE PE32 file offset 0x1799C0.
func (s *Server) PublishPendingWaypoints_5799C0() {
	for waypoint := s.WPs.FirstPendingWaypoint_579890(); waypoint != nil; {
		nextPending := waypoint.Next()
		if waypoint.Flags&WaypointFlagGenerated != 0 {
			// The published list owns the payload after a transfer. The
			// temporary list still owns its container. Adopt a CRT payload
			// or keep the existing native allocation.
			alloc.AdoptCAllocation(unsafe.Pointer(waypoint), unsafe.Sizeof(*waypoint))
		}
		waypoint.WpNext = s.WPs.List
		if waypoint.WpNext != nil {
			waypoint.WpNext.WpPrev = waypoint
		}
		s.WPs.List = waypoint
		if noxflags.HasGame(noxflags.GameHost) {
			s.Map.RegisterWaypointInMap_5179B0(waypoint)
		}
		waypoint = nextPending
	}
	s.WPs.Pending = nil
	s.WPs.RebuildWaypointLinkFlags_579A30()
}
