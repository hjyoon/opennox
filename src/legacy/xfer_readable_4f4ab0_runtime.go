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
	return readableXferNative4F4AB0(cf, object, transferMapObjectInventory)
}

func readableXferNative4F4AB0(
	cf *cryptfile.CryptFile,
	object *server.Object,
	transferInventory func(uint16, *server.Object, int32) int32,
) int32 {
	return readableXfer4F4AB0(
		object,
		readableXferDeps4F4AB0[*server.Object, *server.ReadableUseData]{
			mapObjectTransferDeps: mapObjectTransferRuntimeDeps(cf, transferInventory),
			loadUseData: func(object *server.Object) *server.ReadableUseData {
				// This direct native-width load is intentional. AsReadable performs
				// allocation-liveness validation that GAME.EXE does not perform here.
				return (*server.ReadableUseData)(object.UseData.Ptr)
			},
			textSizeWithNUL: func(data *server.ReadableUseData) uint32 {
				return uint32(alloc.ZeroTermLen(&data.Text[0])) + 1
			},
			rwTextSize: func(value uint32) uint32 {
				return transferMapUint32_426AC0(cf, value)
			},
			rwText: func(data *server.ReadableUseData, size uint32) {
				_, _ = cf.ReadWrite(unsafe.Slice(&data.Text[0], int(size)))
			},
			clearTransientRead: func(data *server.ReadableUseData) {
				data.TransientReadState = 0
			},
		},
	)
}
