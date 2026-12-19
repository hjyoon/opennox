package legacy

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type moverXferNativeDeps4F5730 struct {
	waypointIndex     func(*server.Object, *server.MoverUpdateData, int) uint32
	transferInventory func(uint16, *server.Object, int32) int32
}

func moverXferRuntimeDeps4F5730() moverXferNativeDeps4F5730 {
	return moverXferNativeDeps4F5730{
		waypointIndex: func(object *server.Object, data *server.MoverUpdateData, slot int) uint32 {
			waypoint := object.MoverWaypointFor(data, slot)
			if waypoint == nil {
				return 0
			}
			return waypoint.Index
		},
		transferInventory: transferMapObjectInventory,
	}
}

func moverXferNative4F5730(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps moverXferNativeDeps4F5730,
) int32 {
	return moverXfer4F5730(
		object,
		moverXferDeps4F5730[*server.Object, *server.MoverUpdateData]{
			mapObjectTransferDeps: mapObjectTransferRuntimeDeps(cf, deps.transferInventory),
			loadUpdateData: func(object *server.Object) *server.MoverUpdateData {
				// Preserve the entry pointer without allocation or class validation.
				return object.UpdateDataMover()
			},
			rwSpeedUnitsBits: func(data *server.MoverUpdateData) {
				data.SpeedUnitsBits = transferMapFloat32_426AC0(cf, data.SpeedUnitsBits)
			},
			rwStartWaypointIndex: func(data *server.MoverUpdateData) {
				data.StartWaypointIndex = transferMapInt32_426AC0(cf, data.StartWaypointIndex)
			},
			rwTargetExtent: func(data *server.MoverUpdateData) {
				data.TargetExtent = transferMapUint32_426AC0(cf, data.TargetExtent)
			},
			rwMovementState: func(data *server.MoverUpdateData) {
				data.MovementState = transferMapByte_426AC0(cf, data.MovementState)
			},
			rwDestinationWaypointIndex: func(data *server.MoverUpdateData) {
				data.DestinationWaypointIndex = transferMapUint32_426AC0(cf, data.DestinationWaypointIndex)
			},
			rwPreviousWaypointIndex: func(data *server.MoverUpdateData) {
				data.PreviousWaypointIndex = transferMapUint32_426AC0(cf, data.PreviousWaypointIndex)
			},
			waypointIndex: func(object *server.Object, data *server.MoverUpdateData, slot int) uint32 {
				return deps.waypointIndex(object, data, slot)
			},
			rwWaypointIndex: func(value uint32) {
				// The original write-side temporary is a dword. Never write a
				// serialized index into either transient pointer slot.
				transferMapUint32_426AC0(cf, value)
			},
			rwSpeedBase: func(object *server.Object) {
				object.BaseMovementSpeed = transferMapFloat32_426AC0(cf, object.BaseMovementSpeed)
			},
			rwSpeedCur: func(object *server.Object) {
				object.MovementSpeed = transferMapFloat32_426AC0(cf, object.MovementSpeed)
			},
		},
	)
}

func Nox_xxx_XFerMoverNative4F5730(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return moverXferNative4F5730(cf, object, moverXferRuntimeDeps4F5730())
}
