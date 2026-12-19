package legacy

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type elevatorShaftXferNativeDeps4F54A0 struct {
	transferInventory func(uint16, *server.Object, int32) int32
}

func elevatorShaftXferRuntimeDeps4F54A0() elevatorShaftXferNativeDeps4F54A0 {
	return elevatorShaftXferNativeDeps4F54A0{
		transferInventory: transferMapObjectInventory,
	}
}

func elevatorShaftXferNative4F54A0(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps elevatorShaftXferNativeDeps4F54A0,
) int32 {
	return elevatorShaftXfer4F54A0(
		object,
		elevatorShaftXferDeps4F54A0[*server.Object, *server.ElevatorShaftUpdateData]{
			mapObjectTransferDeps: mapObjectTransferRuntimeDeps(cf, deps.transferInventory),
			loadUpdateData: func(object *server.Object) *server.ElevatorShaftUpdateData {
				// Preserve the entry pointer without allocation or class validation.
				return object.UpdateDataElevatorShaft()
			},
			rwElevatorExtent: func(data *server.ElevatorShaftUpdateData) {
				data.ElevatorExtent = transferMapUint32_426AC0(cf, data.ElevatorExtent)
			},
		},
	)
}

func Nox_xxx_XFerElevatorShaftNative4F54A0(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return elevatorShaftXferNative4F54A0(cf, object, elevatorShaftXferRuntimeDeps4F54A0())
}
