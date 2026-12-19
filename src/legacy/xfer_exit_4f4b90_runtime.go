package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_XFerExitNative4F4B90(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return exitXfer4F4B90(
		object,
		exitXferDeps4F4B90[*server.Object, *server.ExitCollideData]{
			loadCollideData: func(object *server.Object) *server.ExitCollideData {
				// This direct native-width load is intentional. Allocation-liveness
				// validation would add behavior that GAME.EXE does not have here.
				return (*server.ExitCollideData)(object.CollideData)
			},
			mapNameSizeWithNUL: func(data *server.ExitCollideData) uint32 {
				return uint32(alloc.ZeroTermLen(&data.MapName[0])) + 1
			},
			loadStateFrame: func(object *server.Object) uint32 {
				return object.StateFrame
			},
			rwVersion: func(value uint16) uint16 {
				return transferMapUint16_426AC0(cf, value)
			},
			mapReadWrite: func(object *server.Object, mapVersion int32) int32 {
				return transferMapObjectRecordRuntime_4F4530(cf, object, mapVersion)
			},
			readOnly: func() int32 {
				if cf.ReadOnly() {
					return 1
				}
				return 0
			},
			rwMapNameSize: func(value uint32) uint32 {
				return transferMapUint32_426AC0(cf, value)
			},
			rwMapName: func(data *server.ExitCollideData, size uint32) {
				_, _ = cf.ReadWrite(unsafe.Slice(&data.MapName[0], int(size)))
			},
			rwLegacyMapNameByte: func(data *server.ExitCollideData, offset uint32) {
				value := (*byte)(unsafe.Add(unsafe.Pointer(&data.MapName[0]), uintptr(offset)))
				*value = transferMapByte_426AC0(cf, *value)
			},
			loadMapNameByte: func(data *server.ExitCollideData, offset uint32) byte {
				return *(*byte)(unsafe.Add(unsafe.Pointer(&data.MapName[0]), uintptr(offset)))
			},
			rwDestinationX: func(data *server.ExitCollideData) {
				data.DestinationX = transferMapFloat32_426AC0(cf, data.DestinationX)
			},
			rwDestinationY: func(data *server.ExitCollideData) {
				data.DestinationY = transferMapFloat32_426AC0(cf, data.DestinationY)
			},
			transferInventory: func(version uint16, object *server.Object, count int32) int32 {
				return xferInventoryCall4F3E30(object, version, count)
			},
			storeStateFrame: func(object *server.Object, value uint32) {
				object.StateFrame = value
			},
		},
	)
}
