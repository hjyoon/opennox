package legacy

import (
	"unsafe"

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
		transferInventory: func(version uint16, object *server.Object, count int32) int32 {
			return xferInventoryCall4F3E30(object, version, count)
		},
	}
}

func moverXferReadWriteNative4F5730(
	cf *cryptfile.CryptFile,
	pointer unsafe.Pointer,
	size int,
) {
	_, _ = cf.ReadWrite(unsafe.Slice((*byte)(pointer), size))
}

func moverXferNative4F5730(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps moverXferNativeDeps4F5730,
) int32 {
	return moverXfer4F5730(
		object,
		moverXferDeps4F5730[*server.Object, *server.MoverUpdateData]{
			loadUpdateData: func(object *server.Object) *server.MoverUpdateData {
				// Preserve the entry pointer without allocation or class validation.
				return object.UpdateDataMover()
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
			rwSpeedUnitsBits: func(data *server.MoverUpdateData) {
				moverXferReadWriteNative4F5730(cf, unsafe.Pointer(&data.SpeedUnitsBits), 4)
			},
			rwStartWaypointIndex: func(data *server.MoverUpdateData) {
				moverXferReadWriteNative4F5730(cf, unsafe.Pointer(&data.StartWaypointIndex), 4)
			},
			rwTargetExtent: func(data *server.MoverUpdateData) {
				moverXferReadWriteNative4F5730(cf, unsafe.Pointer(&data.TargetExtent), 4)
			},
			rwMovementState: func(data *server.MoverUpdateData) {
				moverXferReadWriteNative4F5730(cf, unsafe.Pointer(&data.MovementState), 1)
			},
			readOnly: func() int32 {
				if cf.ReadOnly() {
					return 1
				}
				return 0
			},
			rwDestinationWaypointIndex: func(data *server.MoverUpdateData) {
				moverXferReadWriteNative4F5730(cf, unsafe.Pointer(&data.DestinationWaypointIndex), 4)
			},
			rwPreviousWaypointIndex: func(data *server.MoverUpdateData) {
				moverXferReadWriteNative4F5730(cf, unsafe.Pointer(&data.PreviousWaypointIndex), 4)
			},
			waypointIndex: func(object *server.Object, data *server.MoverUpdateData, slot int) uint32 {
				return deps.waypointIndex(object, data, slot)
			},
			rwWaypointIndex: func(value uint32) {
				// The original write-side temporary is a dword. Never write a
				// serialized index into either transient pointer slot.
				moverXferReadWriteNative4F5730(cf, unsafe.Pointer(&value), 4)
			},
			rwSpeedBase: func(object *server.Object) {
				moverXferReadWriteNative4F5730(cf, unsafe.Pointer(&object.BaseMovementSpeed), 4)
			},
			rwSpeedCur: func(object *server.Object) {
				moverXferReadWriteNative4F5730(cf, unsafe.Pointer(&object.MovementSpeed), 4)
			},
			transferInventory: deps.transferInventory,
			storeStateFrame: func(object *server.Object, value uint32) {
				object.StateFrame = value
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
