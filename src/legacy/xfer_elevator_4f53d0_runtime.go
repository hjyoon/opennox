package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type elevatorXferNativeDeps4F53D0 struct {
	transferInventory func(uint16, *server.Object, int32) int32
}

func elevatorXferRuntimeDeps4F53D0() elevatorXferNativeDeps4F53D0 {
	return elevatorXferNativeDeps4F53D0{
		transferInventory: func(version uint16, object *server.Object, count int32) int32 {
			return xferInventoryCall4F3E30(object, version, count)
		},
	}
}

func elevatorXferReadWriteNative4F53D0(
	cf *cryptfile.CryptFile,
	pointer unsafe.Pointer,
	size int,
) {
	_, _ = cf.ReadWrite(unsafe.Slice((*byte)(pointer), size))
}

func elevatorXferNative4F53D0(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps elevatorXferNativeDeps4F53D0,
) int32 {
	return elevatorXfer4F53D0(
		object,
		elevatorXferDeps4F53D0[*server.Object, *server.ElevatorUpdateData]{
			loadUpdateData: func(object *server.Object) *server.ElevatorUpdateData {
				// Preserve the entry pointer without allocation or class validation.
				return object.UpdateDataElevator()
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
			rwShaftExtent: func(data *server.ElevatorUpdateData) {
				elevatorXferReadWriteNative4F53D0(cf, unsafe.Pointer(&data.ShaftExtent), 4)
			},
			rwPlatformHeight: func(data *server.ElevatorUpdateData) {
				elevatorXferReadWriteNative4F53D0(cf, unsafe.Pointer(&data.PlatformHeight), 4)
			},
			rwMovementState: func(data *server.ElevatorUpdateData) {
				elevatorXferReadWriteNative4F53D0(cf, unsafe.Pointer(&data.MovementState), 1)
			},
			readOnly: func() int32 {
				if cf.ReadOnly() {
					return 1
				}
				return 0
			},
			transferInventory: deps.transferInventory,
			storeStateFrame: func(object *server.Object, value uint32) {
				object.StateFrame = value
			},
		},
	)
}

func Nox_xxx_XFerElevatorNative4F53D0(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return elevatorXferNative4F53D0(cf, object, elevatorXferRuntimeDeps4F53D0())
}
