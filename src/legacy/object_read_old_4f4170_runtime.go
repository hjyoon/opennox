package legacy

import (
	"encoding/binary"
	"math"
	"unsafe"

	objectlib "github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// The scalar transfers use the fixed-width buffers of GAME.EXE 00426AC0
// (PE32 file offset 0x26AC0), including the initial bytes on a partial read.
func transferMapByte_426AC0(cf *cryptfile.CryptFile, value uint8) uint8 {
	buf := [1]byte{value}
	_, _ = cf.ReadWrite(buf[:])
	return buf[0]
}

func transferMapUint16_426AC0(cf *cryptfile.CryptFile, value uint16) uint16 {
	var buf [2]byte
	binary.LittleEndian.PutUint16(buf[:], value)
	_, _ = cf.ReadWrite(buf[:])
	return binary.LittleEndian.Uint16(buf[:])
}

func transferMapUint32_426AC0(cf *cryptfile.CryptFile, value uint32) uint32 {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], value)
	_, _ = cf.ReadWrite(buf[:])
	return binary.LittleEndian.Uint32(buf[:])
}

func transferMapInt32_426AC0(cf *cryptfile.CryptFile, value int32) int32 {
	return int32(transferMapUint32_426AC0(cf, uint32(value)))
}

func transferMapFloat32_426AC0(cf *cryptfile.CryptFile, value float32) float32 {
	return math.Float32frombits(transferMapUint32_426AC0(cf, math.Float32bits(value)))
}

func transferLegacyMapObjectRecordRuntime_4F4170(
	cf *cryptfile.CryptFile,
	object *server.Object,
	baseRecordVersion, objectRecordVersion int32,
) int32 {
	return transferLegacyMapObjectRecord_4F4170(object, baseRecordVersion, objectRecordVersion,
		legacyMapObjectRecordDeps_4F4170[*server.Object, unsafe.Pointer]{
			readMode: func() int32 {
				if cf.ReadOnly() {
					return 1
				}
				return 0
			},
			storeStateFrame: func(object *server.Object, value uint32) {
				object.StateFrame = value
			},
			transferExtent: func(object *server.Object) {
				object.Extent = transferMapUint32_426AC0(cf, object.Extent)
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
			transferPositionX: func(object *server.Object) {
				object.WorldPosition.X = transferMapFloat32_426AC0(cf, object.WorldPosition.X)
			},
			transferPositionY: func(object *server.Object) {
				object.WorldPosition.Y = transferMapFloat32_426AC0(cf, object.WorldPosition.Y)
			},
			transferIntegerPosition: func(x, y int32) (int32, int32) {
				var buf [8]byte
				binary.LittleEndian.PutUint32(buf[0:4], uint32(x))
				binary.LittleEndian.PutUint32(buf[4:8], uint32(y))
				_, _ = cf.ReadWrite(buf[:])
				return int32(binary.LittleEndian.Uint32(buf[0:4])), int32(binary.LittleEndian.Uint32(buf[4:8]))
			},
			storePositionX: func(object *server.Object, value float32) {
				object.WorldPosition.X = value
			},
			storePositionY: func(object *server.Object, value float32) {
				object.WorldPosition.Y = value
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
			storeIDPointer: func(object *server.Object, pointer unsafe.Pointer) {
				object.IDPtr = pointer
			},
			transferIDBytes: func(pointer unsafe.Pointer, length uint8) {
				_, _ = cf.ReadWrite(unsafe.Slice((*byte)(pointer), int(length)))
			},
			terminateID: func(pointer unsafe.Pointer, length uint8) {
				*(*byte)(unsafe.Add(pointer, uintptr(length))) = 0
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
			transferScriptID: func(object *server.Object) {
				object.ScriptIDVal = transferMapInt32_426AC0(cf, object.ScriptIDVal)
			},
			loadScriptID: func(object *server.Object) int32 {
				return object.ScriptIDVal
			},
			storeScriptID: func(object *server.Object, value int32) {
				object.ScriptIDVal = value
			},
			hasGameFlags: func(mask uint32) int32 {
				if noxflags.HasGame(noxflags.GameFlag(mask)) {
					return 1
				}
				return 0
			},
			nextScriptID: func() int32 {
				return int32(GetServer().S().Objs.NextObjectScriptID())
			},
			loadFirstOwnedObject: func(object *server.Object) *server.Object {
				return object.OwnedFirst
			},
			loadTypeIndex: func(object *server.Object) uint16 {
				return object.TypeInd
			},
			ownedTypeHasIcon: func(typeIndex uint16) int32 {
				if ObjectTypeHasIcon_4E3B80(int(typeIndex)) {
					return 1
				}
				return 0
			},
			loadNextOwnedObject: func(object *server.Object) *server.Object {
				return object.OwnedNext
			},
			transferUint16: func(value uint16) uint16 {
				return transferMapUint16_426AC0(cf, value)
			},
			transferInt32: func(value int32) int32 {
				return transferMapInt32_426AC0(cf, value)
			},
			queueOwnershipByScriptID: func(ownerScriptID, ownedScriptID int32) {
				pendingMapOwnership_81B17C.enqueue_516F90(ownerScriptID, ownedScriptID)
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
		})
}
