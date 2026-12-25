package legacy

import (
	"unsafe"

	objectlib "github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func mapObjectIDTransferRuntimeDeps_4F4713(cf *cryptfile.CryptFile) mapObjectIDTransferDeps[*server.Object, unsafe.Pointer] {
	return mapObjectIDTransferDeps[*server.Object, unsafe.Pointer]{
		readMode: func() int32 {
			if cf.ReadOnly() {
				return 1
			}
			return 0
		},
		loadIDPointer: func(object *server.Object) unsafe.Pointer {
			return object.IDPtr
		},
		stringLength: func(pointer unsafe.Pointer) uintptr {
			return uintptr(len(alloc.GoString((*byte)(pointer))))
		},
		transferByte: func(value uint8) uint8 {
			return transferMapByte_426AC0(cf, value)
		},
		allocateID: func(size uint16) unsafe.Pointer {
			pointer, _ := alloc.Calloc(1, uintptr(size))
			return pointer
		},
		storeIDPointer: (*server.Object).AdoptMapID,
		transferIDBytes: func(pointer unsafe.Pointer, length uint8) {
			_, _ = cf.ReadWrite(unsafe.Slice((*byte)(pointer), int(length)))
		},
		terminateID: func(pointer unsafe.Pointer, length uint8) {
			*(*byte)(unsafe.Add(pointer, uintptr(length))) = 0
		},
	}
}

func transferMapObjectRecordRuntime_4F4530(
	cf *cryptfile.CryptFile,
	object *server.Object,
	objectRecordVersion int32,
) int32 {
	return transferMapObjectRecord_4F4530(object, objectRecordVersion,
		mapObjectRecordDeps_4F4530[*server.Object, unsafe.Pointer, *server.MapScriptCallbackName]{
			mapObjectIDTransferDeps: mapObjectIDTransferRuntimeDeps_4F4713(cf),
			loadStateFrame: func(object *server.Object) uint32 {
				return object.StateFrame
			},
			transferUint16: func(value uint16) uint16 {
				return transferMapUint16_426AC0(cf, value)
			},
			transferLegacyRecord: func(object *server.Object, baseRecordVersion, objectRecordVersion int32) int32 {
				return transferLegacyMapObjectRecordRuntime_4F4170(cf, object, baseRecordVersion, objectRecordVersion)
			},
			storeStateFrame: func(object *server.Object, value uint32) {
				object.StateFrame = value
			},
			transferExtent: func(object *server.Object) {
				object.Extent = transferMapUint32_426AC0(cf, object.Extent)
			},
			transferScriptID: func(object *server.Object) {
				object.ScriptIDVal = transferMapInt32_426AC0(cf, object.ScriptIDVal)
			},
			loadScriptID: func(object *server.Object) int32 {
				return object.ScriptIDVal
			},
			hasGameFlags: func(mask uint32) int32 {
				if noxflags.HasGame(noxflags.GameFlag(mask)) {
					return 1
				}
				return 0
			},
			nextScriptID: func() int32 {
				return int32(mapObjectTransferServer(object).Objs.NextObjectScriptID())
			},
			storeScriptID: func(object *server.Object, value int32) {
				object.ScriptIDVal = value
			},
			transferPositionX: func(object *server.Object) {
				object.WorldPosition.X = transferMapFloat32_426AC0(cf, object.WorldPosition.X)
			},
			transferPositionY: func(object *server.Object) {
				object.WorldPosition.Y = transferMapFloat32_426AC0(cf, object.WorldPosition.Y)
			},
			loadPositionX: func(object *server.Object) float32 {
				return object.WorldPosition.X
			},
			loadPositionY: func(object *server.Object) float32 {
				return object.WorldPosition.Y
			},
			storeNewPositionX: func(object *server.Object, value float32) {
				object.NextPosition.X = value
			},
			storeNewPositionY: func(object *server.Object, value float32) {
				object.NextPosition.Y = value
			},
			needsExtendedRecord: func(object *server.Object) int8 {
				return mapObjectTransferServer(object).ObjectNeedsExtendedMapData_4F40A0(object)
			},
			loadFlags: func(object *server.Object) uint32 {
				return uint32(object.ObjFlags)
			},
			transferUint32: func(value uint32) uint32 {
				return transferMapUint32_426AC0(cf, value)
			},
			storeFlags: func(object *server.Object, value uint32) {
				object.ObjFlags = objectlib.Flags(value)
			},
			setOn: func(object *server.Object) {
				objectSetOnRuntime4E75B0(object)
			},
			setOff: func(object *server.Object) {
				objectSetOffRuntime4E7600(object)
			},
			transferTeamID: func(object *server.Object) {
				object.TeamVal.ID = server.TeamID(transferMapByte_426AC0(cf, uint8(object.TeamVal.ID)))
			},
			loadInventoryHead: func(object *server.Object) *server.Object {
				return object.InvFirstItem
			},
			loadInventoryNext: func(object *server.Object) *server.Object {
				return object.InvNextItem
			},
			loadFirstOwnedObject: func(object *server.Object) *server.Object {
				return object.OwnedFirst
			},
			loadTypeIndex: func(object *server.Object) uint16 {
				return object.TypeInd
			},
			ownedTypeHasIcon: func(typeIndex uint16) int32 {
				return mapRecordOwnedTypeHasIcon_4E3B80(object, typeIndex)
			},
			loadNextOwnedObject: func(object *server.Object) *server.Object {
				return object.OwnedNext
			},
			transferInt32: func(value int32) int32 {
				return transferMapInt32_426AC0(cf, value)
			},
			readOwnedObjectScriptID: func() int32 {
				return transferMapInt32_426AC0(cf, 0)
			},
			queueOwnershipByScriptID: func(ownerScriptID, ownedScriptID int32) {
				mapOwnershipQueueForWorld(object.Server()).Enqueue_516F90(ownerScriptID, ownedScriptID)
			},
			transferOwnedObjectScriptID: func(object *server.Object) {
				object.ScriptIDVal = transferMapInt32_426AC0(cf, object.ScriptIDVal)
			},
			loadXStatusFlags: func(object *server.Object) uint32 {
				return object.XStatusFlags
			},
			unsetStatus: func(object *server.Object, status uint32) {
				object.UnsetXStatus(status)
			},
			setStatus: func(object *server.Object, status uint32) {
				object.SetXStatus(status)
			},
			loadPickupScriptName: func(object *server.Object) *server.MapScriptCallbackName {
				return object.MapScriptCallbackNames().Entry(server.MapScriptNamePickup)
			},
			transferPickupScript: func(object *server.Object, context *server.MapScriptCallbackName) int32 {
				return transferMapPickupScript_4F4919(cf, object, context)
			},
			gameFrame: func() uint32 {
				if world := object.Server(); world != nil {
					return world.Frame()
				}
				return gameFrameHook()
			},
			stageRemainingDecayFrames: func(object *server.Object, value uint32) {
				object.LifetimeStartFrame = value
			},
		})
}

func mapRecordOwnedTypeHasIcon_4E3B80(object *server.Object, typeIndex uint16) int32 {
	if world := object.Server(); world != nil {
		return int32(bool2int(world.Types.HasMapIcon_4E3B80(int(typeIndex))))
	}
	return int32(bool2int(ObjectTypeHasIcon_4E3B80(int(typeIndex))))
}

func transferMapPickupScript_4F4919(cf *cryptfile.CryptFile, object *server.Object, context *server.MapScriptCallbackName) int32 {
	return transferMapScriptHandler4F5580(cf, object.Server(), &object.ScriptPickup, context)
}
