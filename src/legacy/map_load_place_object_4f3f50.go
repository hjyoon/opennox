package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

type loadedMapObjectPlacementDeps_4F3F50[T comparable, W any] struct {
	checkMapGeneration     func() int32
	loadTypeIndex          func(T) uint16
	typeAllowedOnMap       func(uint16) int32
	loadInventoryHead      func(T) T
	loadInventorySuccessor func(T) T
	releaseObject          func(T)
	wallOrigin             func() W
	loadWallOriginX        func(W) uint32
	loadWallOriginY        func(W) uint32
	loadPositionX          func(T) float32
	loadPositionY          func(T) float32
	loadPlacementOriginX   func() int32
	loadPlacementOriginY   func() int32
	storePositionX         func(T, float32)
	storePositionY         func(T, float32)
	stageLoadedObject      func(T)
	checkMapEditor         func() int32
	typeNeedsServerObject  func(uint16) int32
	storeInventoryHead     func(T, T)
	createAtPosition       func(T, T, float32, float32, int32)
}

// GAME.EXE PE32 file offset 0xF3FC2. The wall origin is scaled in a DWORD
// before FILD reads it as signed. The original x87 mode is 53-bit precision
// toward zero, with one binary32 store at 004F3FD1 or 004F3FF3.
func translateMapCoordinateFromWallOrigin_4F3FC2(position float32, sourceCell uint32, destinationOrigin int32) float32 {
	wallOffset := int32(uint32(wall.GridStep) * sourceCell)
	translated := addX87Float32Memory(-float64(wallOffset), position)
	translated = addFloat64TowardZero(translated, float64(destinationOrigin))
	return storeFloat32TowardZero(addFloat64TowardZero(translated, -11.0))
}

// GAME.EXE frees rejected objects at 004F3F7A and 004F403D. The second path
// clears the inventory head before freeing the object.
func freeUnplacedMapObject_4F3F7A[T comparable, W any](
	object T,
	clearInventoryHead bool,
	deps loadedMapObjectPlacementDeps_4F3F50[T, W],
) {
	var zero T
	for item := deps.loadInventoryHead(object); item != zero; {
		nextItem := deps.loadInventorySuccessor(item)
		deps.releaseObject(item)
		item = nextItem
	}
	if clearInventoryHead {
		deps.storeInventoryHead(object, zero)
	}
	deps.releaseObject(object)
}

// placeLoadedMapObject_4F3F50 checks the object type, translates its position
// and stages or creates the object. GAME.EXE PE32 file offset 0xF3F50.
func placeLoadedMapObject_4F3F50[T comparable, W any](
	object, owner T,
	hasPlacementOrigin bool,
	deps loadedMapObjectPlacementDeps_4F3F50[T, W],
) int32 {
	if deps.checkMapGeneration() == 0 {
		if deps.typeAllowedOnMap(deps.loadTypeIndex(object)) == 0 {
			freeUnplacedMapObject_4F3F7A(object, false, deps)
			return 0
		}
	}

	if hasPlacementOrigin {
		wallOrigin := deps.wallOrigin()
		wallOriginX := deps.loadWallOriginX(wallOrigin)
		positionX := deps.loadPositionX(object)
		placementOriginX := deps.loadPlacementOriginX()
		deps.storePositionX(object, translateMapCoordinateFromWallOrigin_4F3FC2(positionX, wallOriginX, placementOriginX))

		wallOriginY := deps.loadWallOriginY(wallOrigin)
		positionY := deps.loadPositionY(object)
		placementOriginY := deps.loadPlacementOriginY()
		deps.storePositionY(object, translateMapCoordinateFromWallOrigin_4F3FC2(positionY, wallOriginY, placementOriginY))
	}

	if deps.checkMapGeneration() != 0 {
		deps.stageLoadedObject(object)
		return 1
	}
	if deps.checkMapEditor() != 1 {
		if deps.typeNeedsServerObject(deps.loadTypeIndex(object)) == 0 {
			freeUnplacedMapObject_4F3F7A(object, true, deps)
			return 0
		}
	}

	positionY := deps.loadPositionY(object)
	positionX := deps.loadPositionX(object)
	deps.createAtPosition(object, owner, positionX, positionY, 0)
	return 1
}

func placeLoadedMapObjectRuntime_4F3F50(
	object, owner *server.Object,
	placementOrigin *ntype.Point32,
) int32 {
	return PlaceLoadedMapObjectInWorld_4F3F50(object, owner, placementOrigin, nil)
}

func PlaceLoadedMapObjectInWorld_4F3F50(object, owner *server.Object, placementOrigin *ntype.Point32, world *server.Server) int32 {
	return placeLoadedMapObject_4F3F50(object, owner, placementOrigin != nil, loadedMapObjectPlacementDeps_4F3F50[*server.Object, *mapWallGridOriginPE32]{
		checkMapGeneration: func() int32 {
			return int32(bool2int(noxflags.HasGame(noxflags.GameMapGeneration)))
		},
		loadTypeIndex: func(object *server.Object) uint16 {
			return object.TypeInd
		},
		typeAllowedOnMap: func(typeIndex uint16) int32 {
			return int32(bool2int(mapgenServerInWorld(world).Types.ByInd(int(typeIndex)).Allowed()))
		},
		loadInventoryHead: func(object *server.Object) *server.Object {
			return object.InvFirstItem
		},
		loadInventorySuccessor: func(item *server.Object) *server.Object {
			return item.InvNextItem
		},
		releaseObject: func(object *server.Object) {
			mapgenServerInWorld(world).Objs.FreeObject(object)
		},
		wallOrigin: func() *mapWallGridOriginPE32 {
			if noxflags.HasGame(noxflags.GameMapGeneration) {
				return stagedMapSourceWallOriginInWorld(world)
			}
			return mapWallGridOriginInWorld_426A70(world)
		},
		loadWallOriginX: func(wallOrigin *mapWallGridOriginPE32) uint32 {
			return wallOrigin.Column
		},
		loadWallOriginY: func(wallOrigin *mapWallGridOriginPE32) uint32 {
			return wallOrigin.Row
		},
		loadPositionX: func(object *server.Object) float32 {
			return object.WorldPosition.X
		},
		loadPositionY: func(object *server.Object) float32 {
			return object.WorldPosition.Y
		},
		loadPlacementOriginX: func() int32 {
			return placementOrigin.X
		},
		loadPlacementOriginY: func() int32 {
			return placementOrigin.Y
		},
		storePositionX: func(object *server.Object, value float32) {
			object.WorldPosition.X = value
		},
		storePositionY: func(object *server.Object, value float32) {
			object.WorldPosition.Y = value
		},
		stageLoadedObject: func(object *server.Object) {
			mapObjectListAddInWorld_5048A0(object, world)
		},
		checkMapEditor: func() int32 {
			return int32(bool2int(noxflags.HasGame(noxflags.GameMapEditor)))
		},
		typeNeedsServerObject: func(typeIndex uint16) int32 {
			return int32(ObjectTypeNeedsServerInstance_4E3AD0(int(typeIndex)))
		},
		storeInventoryHead: func(object, first *server.Object) {
			object.InvFirstItem = first
		},
		createAtPosition: func(object, owner *server.Object, x, y float32, _ int32) {
			var ownerObject server.Obj
			if owner != nil {
				ownerObject = owner
			}
			mapgenHostInWorld(world).CreateObjectAt(object, ownerObject, types.Pointf{X: x, Y: y})
		},
	})
}

// PlaceLoadedMapObject_4F3F50 stages or creates an object from a map record.
func PlaceLoadedMapObject_4F3F50(object, owner *server.Object, placementOrigin *ntype.Point32) int32 {
	return placeLoadedMapObjectRuntime_4F3F50(object, owner, placementOrigin)
}

// Deprecated: Use PlaceLoadedMapObject_4F3F50.
func Nox_xxx_servMapLoadPlaceObj_4F3F50(object, owner *server.Object, placementOrigin *ntype.Point32) int32 {
	return PlaceLoadedMapObject_4F3F50(object, owner, placementOrigin)
}
