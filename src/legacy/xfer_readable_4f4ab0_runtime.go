package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_XFerReadableNative4F4AB0(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return readableXfer4F4AB0(
		object,
		readableXferDeps4F4AB0[*server.Object, *server.ReadableUseData]{
			loadUseData: func(object *server.Object) *server.ReadableUseData {
				// This direct native-width load is intentional. AsReadable performs
				// allocation-liveness validation that GAME.EXE does not perform here.
				return (*server.ReadableUseData)(object.UseData.Ptr)
			},
			textSizeWithNUL: func(data *server.ReadableUseData) uint32 {
				return uint32(alloc.ZeroTermLen(&data.Text[0])) + 1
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
			rwTextSize: func(value uint32) uint32 {
				return transferMapUint32_426AC0(cf, value)
			},
			rwText: func(data *server.ReadableUseData, size uint32) {
				_, _ = cf.ReadWrite(unsafe.Slice(&data.Text[0], int(size)))
			},
			readOnly: func() int32 {
				if cf.ReadOnly() {
					return 1
				}
				return 0
			},
			clearTransientRead: func(data *server.ReadableUseData) {
				data.TransientReadState = 0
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
