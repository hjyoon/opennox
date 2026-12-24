package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	stagedMapWallOriginOffset_75AD90        = 0x75AD90 - 0x5D4594
	stagedMapBoundsOffset_75ADA0            = 0x75ADA0 - 0x5D4594
	stagedMapWallResetWordOffset_75ADC4     = 0x75ADC4 - 0x5D4594
	stagedMapObjectResetWordOffset_75ADCC   = 0x75ADCC - 0x5D4594
	stagedMapWaypointResetWordOffset_75ADD4 = 0x75ADD4 - 0x5D4594
	stagedMapFloorTileCountOffset_75ADDC    = 0x75ADDC - 0x5D4594
	stagedMapGroupResetWordOffset_75ADE4    = 0x75ADE4 - 0x5D4594
	stagedMapLoadSentinelOffset_75ADE8      = 0x75ADE8 - 0x5D4594
)

type stagedMapWallOriginPE32 struct {
	grid  [2]uint32  // 0075AD90 and 0075AD94, copied from the map wall header.
	world [2]float32 // 0075AD98 and 0075AD9C, converted using the wall grid step.
}

func stagedMapWallOrigin_75AD90() *stagedMapWallOriginPE32 {
	return memmap.PtrT[stagedMapWallOriginPE32](0x5D4594, stagedMapWallOriginOffset_75AD90)
}

// stagedMapBounds_75ADA0 holds the top, left, right and bottom coordinate pairs.
func stagedMapBounds_75ADA0() *ntype.MapRegionCorners {
	return memmap.PtrT[ntype.MapRegionCorners](0x5D4594, stagedMapBoundsOffset_75ADA0)
}

func resetStagedMapLoadSentinel_75ADE8() {
	// GAME.EXE 005028EC and 0050385E both store -1 in this word.
	*memmap.PtrUint32(0x5D4594, stagedMapLoadSentinelOffset_75ADE8) = math.MaxUint32
}

type mapStagingState struct {
	loadedArchiveIndex uint32              // GAME.EXE 0075AD8C. The loaded archive record index, reset at 005028E7.
	placementFlag      uint32              // GAME.EXE 0075AD88. 00503DFD sets this after the placement pipeline.
	archiveHandle      unsafe.Pointer      // GAME.EXE 0075ADF4. The open file handle stored at 00502DC6.
	archivePath        *mapgenPathBuffer   // GAME.EXE 0075ADF8. Archive path buffer allocated at 0050296E.
	stagingPath        *mapgenPathBuffer   // GAME.EXE 0075ADFC. Staging path buffer allocated at 0050298B.
	objectHead         *mapStagedObject    // GAME.EXE 0075ADC8. Head of staged objects, published at 005048D2.
	wallHead           *mapStagedWall      // GAME.EXE 0075ADC0. Head of staged walls, published at 005042C2.
	waypointHead       *mapStagedWaypoint  // GAME.EXE 0075ADD0. Head of staged waypoints, read during cleanup at 00503F73.
	tileHead           *mapStagedFloorTile // GAME.EXE 0075ADD8. Head of staged floor tiles, published at 005040F5.
}

type mapStagedObject = server.StagedMapObject
type mapStagedWall = server.StagedMapWall
type mapStagedWaypoint = server.StagedMapWaypoint

// Archive and list pointers are shared with the C ABI on cgo builds.
var mapStaging, _ = alloc.New(mapStagingState{})

func mapgenServerInWorld(world *server.Server) *server.Server {
	if world != nil {
		return world
	}
	return GetServer().S()
}

func mapgenHostInWorld(world *server.Server) Server {
	if world == nil {
		return GetServer()
	}
	if MapgenHostForWorld != nil {
		if host := MapgenHostForWorld(world); host != nil {
			return host
		}
	}
	if GetServer != nil {
		if host := GetServer(); host != nil && host.S() == world {
			return host
		}
	}
	return nil
}

func stagedObjectHeadInWorld(world *server.Server) **mapStagedObject {
	if world != nil {
		return &world.MapgenStaging.Objects
	}
	return &mapStaging.objectHead
}

func stagedWallHeadInWorld(world *server.Server) **mapStagedWall {
	if world != nil {
		return &world.MapgenStaging.Walls
	}
	return &mapStaging.wallHead
}

func stagedWaypointHeadInWorld(world *server.Server) **mapStagedWaypoint {
	if world != nil {
		return &world.MapgenStaging.Waypoints
	}
	return &mapStaging.waypointHead
}

func stagedFloorTileHeadInWorld(world *server.Server) **mapStagedFloorTile {
	if world != nil {
		return &world.MapgenStaging.Tiles
	}
	return &mapStaging.tileHead
}

func stagedMapBoundsInWorld(world *server.Server) *ntype.MapRegionCorners {
	if world != nil {
		return &world.MapgenStaging.Bounds
	}
	return stagedMapBounds_75ADA0()
}

func stagedMapSourceWallOriginInWorld(world *server.Server) *mapWallGridOriginPE32 {
	if world != nil && world.MapgenStaging.HasSourceOrigin {
		cells := world.MapgenStaging.SourceWallCells
		return &mapWallGridOriginPE32{column: cells[0], row: cells[1]}
	}
	return mapWallGridOrigin_426A70()
}

func stagedPlacementFlagInWorld(world *server.Server) *uint32 {
	if world != nil {
		return &world.MapgenStaging.PlacementFlag
	}
	return &mapStaging.placementFlag
}

// ResetMapStaging_5028E0 clears the staging slots and lazily creates the two
// path buffers. GAME.EXE PE32 file offset 0x1028E0.
func ResetMapStaging_5028E0(groups *server.ServerMapGroups) {
	mapStaging.loadedArchiveIndex = math.MaxUint32
	resetStagedMapLoadSentinel_75ADE8()
	mapStaging.placementFlag = 0
	mapStaging.objectHead = nil
	*memmap.PtrUint32(0x5D4594, stagedMapObjectResetWordOffset_75ADCC) = 0
	mapStaging.wallHead = nil
	*memmap.PtrUint32(0x5D4594, stagedMapWallResetWordOffset_75ADC4) = 0
	mapStaging.tileHead = nil
	*memmap.PtrUint32(0x5D4594, stagedMapFloorTileCountOffset_75ADDC) = 0
	mapStaging.waypointHead = nil
	*memmap.PtrUint32(0x5D4594, stagedMapWaypointResetWordOffset_75ADD4) = 0
	groups.StagedGroups = nil
	*memmap.PtrUint32(0x5D4594, stagedMapGroupResetWordOffset_75ADE4) = 0
	*stagedMapWallOrigin_75AD90() = stagedMapWallOriginPE32{}
	*stagedMapBounds_75ADA0() = ntype.MapRegionCorners{}
	ensureMapgenArchivePaths()
}

func ensureMapgenArchivePaths() {
	if mapStaging.archivePath == nil {
		mapStaging.archivePath, _ = alloc.New(mapgenPathBuffer{})
	}
	if mapStaging.stagingPath == nil {
		mapStaging.stagingPath, _ = alloc.New(mapgenPathBuffer{})
	}
}

func resetMapStagingInWorld(world *server.Server) {
	stage := &world.MapgenStaging
	*stage = server.MapgenStaging{SelectedIndex: stage.SelectedIndex, Selected: stage.Selected}
	world.MapGroups.StagedGroups = nil
}

// FreeMapStaging_503F40 visits each list in the original order. GAME.EXE
// PE32 file offset 0x103F40. Ownership is read again for each entry.
func FreeMapStaging_503F40(srv *server.Server) {
	freeMapStaging_503F40(srv, nil)
}

func FreeMapStagingInWorld_503F40(world *server.Server) {
	freeMapStaging_503F40(world, world)
}

func freeMapStaging_503F40(srv, world *server.Server) {
	objects := stagedObjectHeadInWorld(world)
	placement := stagedPlacementFlagInWorld(world)
	ownsPayloads := func() bool { return *placement == 0 }
	for node := *objects; node != nil; {
		next := node.Next
		if ownsPayloads() {
			srv.Objs.FreeObject(node.Object)
		}
		game4SupportFree(unsafe.Pointer(node))
		node = next
	}
	*objects = nil

	freeMapgenWaypointListInWorld_503F73(ownsPayloads, world)
	freeMapgenTileListInWorld_503F40(world)
	freeMapgenWallListInWorld_503FE2(ownsPayloads, world)
	if world != nil {
		releaseStagedMapGroups(&srv.MapGroups, ownsPayloads)
		resetMapStagingInWorld(world)
		return
	}
	freeMapgenStagedGroups_504024(&srv.MapGroups, ownsPayloads)
	ResetMapStaging_5028E0(&srv.MapGroups)
}

// freeMapgenStagedGroups_504024 releases the payloads still owned by staging.
// GAME.EXE reads the placement state and the next reference for each group.
func freeMapgenStagedGroups_504024(groups *server.ServerMapGroups, ownsPayloads func() bool) {
	releaseStagedMapGroups(groups, ownsPayloads)
	*memmap.PtrUint32(0x5D4594, stagedMapGroupResetWordOffset_75ADE4) = 0
	groups.StagedGroups = nil
}

func releaseStagedMapGroups(groups *server.ServerMapGroups, ownsPayloads func() bool) {
	for ref := groups.StagedGroups; ref != nil; {
		owns := ownsPayloads()
		next := ref.Next
		if owns {
			for item := ref.Group.Items; item != nil; {
				nextItem := item.NextItem
				groups.AllocItem.FreeObjectFirst(item)
				item = nextItem
			}
			groups.AllocGroup.FreeObjectFirst(ref.Group)
		}
		ref = next
	}
}

func mapObjectListAdd5048A0(object *server.Object) *mapStagedObject {
	return mapObjectListAddInWorld_5048A0(object, nil)
}

func mapObjectListAddInWorld_5048A0(object *server.Object, world *server.Server) *mapStagedObject {
	node := (*mapStagedObject)(game4SupportAllocate(1, unsafe.Sizeof(mapStagedObject{})))
	if node == nil {
		return nil
	}
	head := stagedObjectHeadInWorld(world)
	node.Previous, node.Object, node.Next = nil, object, *head
	if node.Next != nil {
		node.Next.Previous = node
	}
	*head = node
	object.ObjPrev = nil
	if node.Next != nil {
		object.ObjNext = node.Next.Object
		node.Next.Object.ObjPrev = object
	} else {
		object.ObjNext = nil
	}
	return node
}

func MapObjectListNodeObject5048A0(node unsafe.Pointer) *server.Object {
	return (*mapStagedObject)(node).Object
}

func MapObjectListNodeNext5048A0(node unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer((*mapStagedObject)(node).Next)
}

func FreeMapObjectListNode5048A0(node unsafe.Pointer) {
	game4SupportFree(node)
}

func mapStageWall504290(x, y int8) *mapStagedWall {
	return mapStageWallInWorld_504290(x, y, nil)
}

func mapStageWallInWorld_504290(x, y int8, world *server.Server) *mapStagedWall {
	node := (*mapStagedWall)(game4SupportAllocate(1, unsafe.Sizeof(mapStagedWall{})))
	if node == nil {
		return nil
	}
	node.Wall = (*server.Wall)(game4SupportAllocate(1, unsafe.Sizeof(server.Wall{})))
	if node.Wall == nil {
		game4SupportFree(unsafe.Pointer(node))
		return nil
	}
	node.Wall.GridX, node.Wall.GridY = byte(x), byte(y)
	// Publish only a node with an allocated wall.
	node.Previous = nil
	head := stagedWallHeadInWorld(world)
	node.Next = *head
	if node.Next != nil {
		node.Next.Previous = node
	}
	*head = node
	return node
}

func mapStagedWallAt5042F0(x, y int32) *mapStagedWall {
	return mapStagedWallAtInWorld_5042F0(x, y, nil)
}

func mapStagedWallAtInWorld_5042F0(x, y int32, world *server.Server) *mapStagedWall {
	for node := *stagedWallHeadInWorld(world); node != nil; node = node.Next {
		if int32(node.Wall.GridX) == x && int32(node.Wall.GridY) == y {
			return node
		}
	}
	return nil
}

func mapStageWaypoint5044B0(index int32, pos types.Pointf, allocate func() *server.Waypoint) *mapStagedWaypoint {
	return mapStageWaypointInWorld_5044B0(index, pos, allocate, nil)
}

func mapStageWaypointInWorld_5044B0(index int32, pos types.Pointf, allocate func() *server.Waypoint, world *server.Server) *mapStagedWaypoint {
	node := (*mapStagedWaypoint)(game4SupportAllocate(1, unsafe.Sizeof(mapStagedWaypoint{})))
	if node == nil {
		return nil
	}
	node.Waypoint = allocate()
	if node.Waypoint == nil {
		game4SupportFree(unsafe.Pointer(node))
		return nil
	}
	node.Previous = nil
	head := stagedWaypointHeadInWorld(world)
	node.Next = *head
	if node.Next != nil {
		node.Next.Previous = node
	}
	*head = node
	node.Waypoint.Index = uint32(index)
	node.Waypoint.WorldPosition = pos
	node.Waypoint.WpPrev = nil
	if node.Next != nil {
		node.Waypoint.WpNext = node.Next.Waypoint
		node.Next.Waypoint.WpPrev = node.Waypoint
	} else {
		node.Waypoint.WpNext = nil
	}
	return node
}

func FreeMapgenWaypointList503F40(freePayloads bool) {
	freeMapgenWaypointList_503F73(func() bool { return freePayloads })
}

func freeMapgenWaypointList_503F73(freePayloads func() bool) {
	freeMapgenWaypointListInWorld_503F73(freePayloads, nil)
}

func freeMapgenWaypointListInWorld_503F73(freePayloads func() bool, world *server.Server) {
	head := stagedWaypointHeadInWorld(world)
	for node := *head; node != nil; {
		next := node.Next
		if freePayloads() && node.Waypoint != nil {
			game4SupportFree(unsafe.Pointer(node.Waypoint))
		}
		game4SupportFree(unsafe.Pointer(node))
		node = next
	}
	*head = nil
}

func FreeMapgenWallList503F40(freePayloads bool) {
	freeMapgenWallList_503FE2(func() bool { return freePayloads })
}

func freeMapgenWallList_503FE2(freePayloads func() bool) {
	freeMapgenWallListInWorld_503FE2(freePayloads, nil)
}

func freeMapgenWallListInWorld_503FE2(freePayloads func() bool, world *server.Server) {
	head := stagedWallHeadInWorld(world)
	for node := *head; node != nil; {
		next := node.Next
		if node.Wall != nil {
			if freePayloads() && node.Wall.WallFlags&wall.FlagSecret != 0 {
				game4SupportFree(node.Wall.ServerAttachment)
			}
			game4SupportFree(unsafe.Pointer(node.Wall))
		}
		game4SupportFree(unsafe.Pointer(node))
		node = next
	}
	*head = nil
}

// adjustMapWaypointPosition_50651D relocates the waypoint from the saved wall
// origin. GAME.EXE PE32 file offset 0x10651D, with binary32 stores at 00506552
// and 00506577.
func adjustMapWaypointPosition_50651D(region *ntype.MapRegionCorners, pos *types.Pointf) {
	adjustMapWaypointPositionInWorld_50651D(region, pos, nil)
}

func adjustMapWaypointPositionInWorld_50651D(region *ntype.MapRegionCorners, pos *types.Pointf, world *server.Server) {
	sourceOrigin := stagedMapSourceWallOriginInWorld(world)
	destinationBounds := MapRegionBoundsForCorners_428170(region)
	pos.X = translateMapCoordinateFromWallOrigin_4F3FC2(pos.X, sourceOrigin.column, destinationBounds.Min.X)
	pos.Y = translateMapCoordinateFromWallOrigin_4F3FC2(pos.Y, sourceOrigin.row, destinationBounds.Min.Y)
}

func GetLoadedMapgenArchiveIndex_75AD8C() uint32 {
	return mapStaging.loadedArchiveIndex
}

func SetLoadedMapgenArchiveIndex_75AD8C(index uint32) {
	mapStaging.loadedArchiveIndex = index
}

func GetMapStagingPlacementFlag_75AD88() int {
	return int(mapStaging.placementFlag)
}

func SetMapStagingPlacementFlag_75AD88(flag int) {
	mapStaging.placementFlag = uint32(flag)
}

func GetMapgenArchivePathBuffer_75ADF8() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.archivePath)
}

func SetMapgenArchivePathBuffer_75ADF8(path unsafe.Pointer) {
	mapStaging.archivePath = (*mapgenPathBuffer)(path)
}

func GetMapgenStagingPathBuffer_75ADFC() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.stagingPath)
}

func SetMapgenStagingPathBuffer_75ADFC(path unsafe.Pointer) {
	mapStaging.stagingPath = (*mapgenPathBuffer)(path)
}

func GetStagedMapObjectHead_75ADC8() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.objectHead)
}

func SetStagedMapObjectHead_75ADC8(head unsafe.Pointer) {
	mapStaging.objectHead = (*mapStagedObject)(head)
}

func GetStagedMapWallHead_75ADC0() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.wallHead)
}

func SetStagedMapWallHead_75ADC0(head unsafe.Pointer) {
	mapStaging.wallHead = (*mapStagedWall)(head)
}

func GetStagedMapWaypointHead_75ADD0() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.waypointHead)
}

func SetStagedMapWaypointHead_75ADD0(head unsafe.Pointer) {
	mapStaging.waypointHead = (*mapStagedWaypoint)(head)
}

func GetStagedMapFloorTileHead_75ADD8() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.tileHead)
}

func SetStagedMapFloorTileHead_75ADD8(head unsafe.Pointer) {
	mapStaging.tileHead = (*mapStagedFloorTile)(head)
}
