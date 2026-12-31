package legacy

import (
	"strings"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

type mapgenObjectPlacementAccess struct {
	fix          func(*mapgenWorldPoint, *mapgenWorldPoint) bool
	allocate     func(int32) *server.Object
	usesDoorXfer func(*server.Object) bool
	create       func(*server.Object)
	clearPending func()
}

func mapgenSelectObjectType(name string, selected *uint32, resolve func() int32) {
	if strings.EqualFold(name, "NONE") {
		*selected = 0
		return
	}
	*selected = uint32(resolve())
}

func placeSelectedMapgenObject_5279B0(position *mapgenWorldPoint, selected uint32, extent *uint32, access mapgenObjectPlacementAccess) *server.Object {
	if selected == 0 || !access.fix(position, &mapgenWorldPoint{}) {
		return nil
	}
	obj := access.allocate(int32(selected))
	if obj == nil {
		return nil
	}
	return moveMapgenObjectToPosition_527A10(obj, position, extent, access)
}

func moveMapgenObjectToPosition_527A10(obj *server.Object, position *mapgenWorldPoint, extent *uint32, access mapgenObjectPlacementAccess) *server.Object {
	var fixed mapgenWorldPoint
	if !access.fix(position, &fixed) || obj == nil {
		return obj
	}

	obj.Extent = *extent
	*extent++
	obj.WorldPosition = types.Pointf{X: fixed.x, Y: fixed.y}
	obj.ObjFlags |= object.FlagEnabled
	if access.usesDoorXfer(obj) {
		obj.WorldPosition.X = mapgenSnapDoorCoordinate(fixed.x)
		obj.WorldPosition.Y = mapgenSnapDoorCoordinate(fixed.y)
	}
	access.create(obj)
	access.clearPending()
	return obj
}

func mapgenSnapDoorCoordinate(value float32) float32 {
	scaled := mulFloat64TowardZero(float64(value), mapgenWallCoordinateScale)
	cell := x87TruncQwordLow(addFloat64TowardZero(scaled, 0.5))
	return storeFloat32TowardZero(float64(cell * 23))
}

func mapgenObjectPlacementProductionAccess(world *server.Server) mapgenObjectPlacementAccess {
	return mapgenObjectPlacementAccess{
		fix: mapgenFixWorldCoords_4D3D90,
		allocate: func(index int32) *server.Object {
			return mapgenServerInWorld(world).NewObjectByTypeInd(int(index))
		},
		usesDoorXfer: func(obj *server.Object) bool {
			types := &mapgenServerInWorld(world).Types
			name := types.ByInd(int(obj.TypeInd)).ID()
			definition := types.ByID(name)
			return definition != nil && definition.Xfer == Get_nox_xxx_XFerDoor_4F4CB0()
		},
		create: func(obj *server.Object) {
			serverHostInWorld(world).CreateObjectAt(obj, nil, obj.WorldPosition)
		},
		clearPending: func() { mapgenServerInWorld(world).Objs.ObjectsClearPending() },
	}
}

func resetMapgenPlacementInWorld(world *server.Server) {
	world.MapgenWorkspace.Placement = server.MapgenPlacementState{NextObjectExtent: 1, WaypointKind: 2}
}

func mapgenObjectPlacementWords(world *server.Server) (selected, nextExtent *uint32) {
	if world != nil {
		placement := &world.MapgenWorkspace.Placement
		return &placement.ObjectType, &placement.NextObjectExtent
	}
	state := mapgenTileState_97CB60()
	return &state.selectedObjectType, &state.nextObjectExtent
}

func selectMapgenObjectTypeByName_527940(name string, world *server.Server) {
	selected, _ := mapgenObjectPlacementWords(world)
	mapgenSelectObjectType(name, selected, func() int32 {
		return int32(mapgenServerInWorld(world).Types.IndByID(name))
	})
}

// 0052798E accepts the reported limit itself. This selects a number only,
// so the caller must still resolve an object definition before spawning.
func selectMapgenObjectTypeByIndex_527980(index int32, world *server.Server) bool {
	if index < 0 || int(index) > mapgenServerInWorld(world).Types.Count() {
		return false
	}
	selected, _ := mapgenObjectPlacementWords(world)
	*selected = uint32(index)
	return true
}

func spawnMapgenObject(point *mapgenWorldPoint, world *server.Server) *server.Object {
	selected, extent := mapgenObjectPlacementWords(world)
	return placeSelectedMapgenObject_5279B0(point, *selected, extent, mapgenObjectPlacementProductionAccess(world))
}

func moveMapgenObject(object *server.Object, point *mapgenWorldPoint, world *server.Server) *server.Object {
	_, extent := mapgenObjectPlacementWords(world)
	return moveMapgenObjectToPosition_527A10(object, point, extent, mapgenObjectPlacementProductionAccess(world))
}
