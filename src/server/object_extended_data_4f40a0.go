package server

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	objectExtendedDataFlagsMask4F40A0     = uint32(0x11408162)
	objectExtendedDataXStatusMask4F40A0   = uint8(0x5e)
	objectExtendedDataMapBuildMask_4F40A0 = uint32(noxflags.GameMapEditor | noxflags.GameMapGeneration)
	objectExtendedDataHostMask4F40A0      = uint32(noxflags.GameHost)
)

// MapDrawableLightDataSize is the width of the PE32 drawable light block.
const MapDrawableLightDataSize = 140

// MapScriptCallbackNameSlot selects a name in the PE32 extended map record.
type MapScriptCallbackNameSlot uint8

// Slots follow the PE32 ExtendedMapData prefix, before the drawable light
// block at +0x980. The event numbers use a different order.
const (
	MapScriptNamePickup MapScriptCallbackNameSlot = iota
	MapScriptNameHoleCollision
	MapScriptNameTriggerActivate
	MapScriptNameTriggerDeactivate
	MapScriptNameTriggerCollision
	MapScriptNameMonsterEnemySighted
	MapScriptNameMonsterLookingForEnemy
	MapScriptNameMonsterDeath
	MapScriptNameMonsterChangeFocus
	MapScriptNameMonsterIsHit
	MapScriptNameMonsterRetreat
	MapScriptNameMonsterCollision
	MapScriptNameMonsterHearEnemy
	MapScriptNameMonsterEndOfWaypoint
	MapScriptNameMonsterLostEnemy
	MapScriptNameGeneratorDamage
	MapScriptNameGeneratorDeath
	MapScriptNameGeneratorCollision
	MapScriptNameGeneratorSpawn
	mapScriptNameSlotCount
)

// MapScriptCallbackNameSize includes room for the C-string terminator.
const MapScriptCallbackNameSize = 128

// MapScriptCallbackName holds one fixed-width name in a map record.
type MapScriptCallbackName [MapScriptCallbackNameSize]byte

// MapScriptCallbackNames holds the callback names before the drawable light data.
type MapScriptCallbackNames [mapScriptNameSlotCount]MapScriptCallbackName

// Entry returns a nil name context when the object has no extended map data.
func (names *MapScriptCallbackNames) Entry(slot MapScriptCallbackNameSlot) *MapScriptCallbackName {
	if names == nil {
		return nil
	}
	return &names[slot]
}

type objectExtendedMapData struct {
	scriptNames   MapScriptCallbackNames
	drawableLight [MapDrawableLightDataSize]byte // GAME.EXE 004F5C8C.
}

var (
	_ [extendedMapDataSize_4E375F]byte = [unsafe.Sizeof(objectExtendedMapData{})]byte{}
	_ [0x980]byte                      = [unsafe.Offsetof(objectExtendedMapData{}.drawableLight)]byte{}
)

// MapScriptCallbackNames returns the name table from the object's current map record.
func (obj *Object) MapScriptCallbackNames() *MapScriptCallbackNames {
	return (*MapScriptCallbackNames)(obj.ExtendedMapData)
}

func (obj *Object) SetExtendedMapDrawableLight(light *[MapDrawableLightDataSize]byte) {
	(*objectExtendedMapData)(obj.ExtendedMapData).drawableLight = *light
}

// extendedMapObjectRecordDeps_4F40A0 represents the original checks at
// native pointer widths. A non-null ID pointer requires the extended record.
type extendedMapObjectRecordDeps_4F40A0[O comparable, T any, S comparable] struct {
	loadIDPointerPresent   func(O) bool
	loadInventoryHead      func(O) O
	loadFirstOwnedObject   func(O) O
	loadTeamID             func(O) uint8
	loadTypeIndex          func(O) uint16
	lookupType             func(uint16) T
	loadTypeFlags          func(T) uint32
	loadObjectFlags        func(O) uint32
	loadTypeXStatusFlags   func(T) uint32
	loadObjectXStatusFlags func(O) uint32
	gameFlags              func(uint32) int32
	loadExtendedMapData    func(O) S
	stringLength           func(S) uintptr
	loadScriptPickupFunc   func(O) int32
}

// needsExtendedMapObjectRecord_4F40A0 returns the original 0/-1 flag.
// GAME.EXE PE32 file offset 0xF40A0.
func needsExtendedMapObjectRecord_4F40A0[O comparable, T any, S comparable](
	object O,
	deps extendedMapObjectRecordDeps_4F40A0[O, T, S],
) int8 {
	var zeroObject O
	if object == zeroObject {
		return 0
	}
	if deps.loadIDPointerPresent(object) {
		return -1
	}
	if deps.loadInventoryHead(object) != zeroObject {
		return -1
	}
	if deps.loadFirstOwnedObject(object) != zeroObject {
		return -1
	}
	if deps.loadTeamID(object) != 0 {
		return -1
	}

	typeIndex := deps.loadTypeIndex(object)
	typ := deps.lookupType(typeIndex)
	typeFlags := deps.loadTypeFlags(typ)
	objectFlags := deps.loadObjectFlags(object)
	if (typeFlags^objectFlags)&objectExtendedDataFlagsMask4F40A0 != 0 {
		return -1
	}
	typeXStatusFlags := deps.loadTypeXStatusFlags(typ)
	objectXStatusFlags := deps.loadObjectXStatusFlags(object)
	if (uint8(typeXStatusFlags)^uint8(objectXStatusFlags))&objectExtendedDataXStatusMask4F40A0 != 0 {
		return -1
	}

	if deps.gameFlags(objectExtendedDataMapBuildMask_4F40A0) != 0 {
		text := deps.loadExtendedMapData(object)
		var zeroText S
		if text != zeroText && deps.stringLength(text) != 0 {
			return -1
		}
		return 0
	}
	if deps.gameFlags(objectExtendedDataHostMask4F40A0) == 0 {
		return 0
	}
	if deps.loadScriptPickupFunc(object) != -1 {
		return -1
	}
	return 0
}

// ObjectNeedsExtendedMapData_4F40A0 returns the signed byte used by the
// object map writer at GAME.EXE 004F4689 (PE32 file offset 0xF4689).
func (s *Server) ObjectNeedsExtendedMapData_4F40A0(object *Object) int8 {
	return needsExtendedMapObjectRecord_4F40A0(object,
		extendedMapObjectRecordDeps_4F40A0[*Object, *ObjectType, unsafe.Pointer]{
			loadIDPointerPresent: func(object *Object) bool {
				return object.IDPtr != nil
			},
			loadInventoryHead: func(object *Object) *Object {
				return object.InvFirstItem
			},
			loadFirstOwnedObject: func(object *Object) *Object {
				return object.OwnedFirst
			},
			loadTeamID: func(object *Object) uint8 {
				return uint8(object.TeamVal.ID)
			},
			loadTypeIndex: func(object *Object) uint16 {
				return object.TypeInd
			},
			lookupType: func(typeIndex uint16) *ObjectType {
				return s.Types.ByInd(int(typeIndex))
			},
			loadTypeFlags: func(typ *ObjectType) uint32 {
				return uint32(typ.Flags())
			},
			loadObjectFlags: func(object *Object) uint32 {
				return uint32(object.ObjFlags)
			},
			loadTypeXStatusFlags: func(typ *ObjectType) uint32 {
				return typ.DefaultXStatusFlags
			},
			loadObjectXStatusFlags: func(object *Object) uint32 {
				return object.XStatusFlags
			},
			gameFlags: func(mask uint32) int32 {
				if noxflags.HasGame(noxflags.GameFlag(mask)) {
					return 1
				}
				return 0
			},
			loadExtendedMapData: func(object *Object) unsafe.Pointer {
				return object.ExtendedMapData
			},
			stringLength: func(text unsafe.Pointer) uintptr {
				return uintptr(len(alloc.GoString((*byte)(text))))
			},
			loadScriptPickupFunc: func(object *Object) int32 {
				return object.ScriptPickup.Func
			},
		})
}
