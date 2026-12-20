package legacy

import (
	"strings"
	"unsafe"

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

func mapgenPlaceObject(position *mapgenWorldPoint, selected uint32, extent *uint32, access mapgenObjectPlacementAccess) *server.Object {
	if selected == 0 || !access.fix(position, &mapgenWorldPoint{}) {
		return nil
	}
	obj := access.allocate(int32(selected))
	if obj == nil {
		return nil
	}
	return mapgenMoveObject(obj, position, extent, access)
}

func mapgenMoveObject(obj *server.Object, position *mapgenWorldPoint, extent *uint32, access mapgenObjectPlacementAccess) *server.Object {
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

func mapgenObjectPlacementProductionAccess() mapgenObjectPlacementAccess {
	return mapgenObjectPlacementAccess{
		fix: mapgenFixWorldCoords_4D3D90,
		allocate: func(index int32) *server.Object {
			return GetServer().S().NewObjectByTypeInd(int(index))
		},
		usesDoorXfer: func(obj *server.Object) bool {
			types := &GetServer().S().Types
			name := types.ByInd(int(obj.TypeInd)).ID()
			definition := types.ByID(name)
			return definition != nil && definition.Xfer == Get_nox_xxx_XFerDoor_4F4CB0()
		},
		create: func(obj *server.Object) {
			GetServer().CreateObjectAt(obj, nil, obj.WorldPosition)
		},
		clearPending: func() { GetServer().S().Objs.ObjectsClearPending() },
	}
}

func selectMapgenObjectType(name string) {
	selected := (*uint32)(unsafe.Pointer(&legacyAddressableWords.mapgenSelectedObjectTypeIndex_97CB90))
	mapgenSelectObjectType(name, selected, func() int32 {
		return int32(GetServer().S().Types.IndByID(name))
	})
}

func spawnMapgenObject(point *mapgenWorldPoint) *server.Object {
	extent := (*uint32)(unsafe.Pointer(&legacyAddressableWords.mapgenNextObjectExtent_97CB94))
	return mapgenPlaceObject(point, uint32(legacyAddressableWords.mapgenSelectedObjectTypeIndex_97CB90), extent, mapgenObjectPlacementProductionAccess())
}

func moveMapgenObject(object *server.Object, point *mapgenWorldPoint) *server.Object {
	extent := (*uint32)(unsafe.Pointer(&legacyAddressableWords.mapgenNextObjectExtent_97CB94))
	return mapgenMoveObject(object, point, extent, mapgenObjectPlacementProductionAccess())
}
