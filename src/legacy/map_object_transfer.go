package legacy

import (
	"math"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// Map object handlers cache their own fields before transferring the shared
// record and restoring inventory.
type mapObjectTransferDeps[O any] struct {
	loadStateFrame    func(O) uint32
	rwVersion         func(uint16) uint16
	mapReadWrite      func(O, int32) int32
	readMode          func() int32
	transferInventory func(uint16, O, int32) int32
	storeStateFrame   func(O, uint32)
}

func (d mapObjectTransferDeps[O]) transferObject(object O, currentVersion uint16) (uint16, bool) {
	return d.transferObjectFromVersion(object, math.MinInt16, currentVersion)
}

func (d mapObjectTransferDeps[O]) transferObjectFromVersion(object O, oldestVersion int16, currentVersion uint16) (uint16, bool) {
	version := d.rwVersion(currentVersion)
	signedVersion := int16(version)
	if signedVersion < oldestVersion || signedVersion > int16(currentVersion) {
		return version, false
	}
	return version, d.mapReadWrite(object, int32(signedVersion)) != 0
}

func (d mapObjectTransferDeps[O]) finish(object O, version uint16, savedStateFrame uint32) int32 {
	// The object record loader puts the inventory count in the live frame.
	count := d.loadStateFrame(object)
	if count != 0 && d.readMode() == 1 && d.transferInventory(version, object, int32(count)) == 0 {
		return 0
	}
	d.storeStateFrame(object, savedStateFrame)
	return 1
}

func mapObjectTransferRuntimeDeps(cf *cryptfile.CryptFile, inventory func(uint16, *server.Object, int32) int32) mapObjectTransferDeps[*server.Object] {
	if inventory == nil {
		inventory = func(version uint16, object *server.Object, count int32) int32 {
			return transferMapObjectInventory(cf, version, object, count)
		}
	}
	return mapObjectTransferDeps[*server.Object]{
		loadStateFrame: func(object *server.Object) uint32 {
			return object.StateFrame
		},
		rwVersion: func(value uint16) uint16 {
			return transferMapUint16_426AC0(cf, value)
		},
		mapReadWrite: func(object *server.Object, version int32) int32 {
			return transferMapObjectRecordRuntime_4F4530(cf, object, version)
		},
		readMode: func() int32 {
			if cf.ReadOnly() {
				return 1
			}
			return 0
		},
		transferInventory: inventory,
		storeStateFrame: func(object *server.Object, value uint32) {
			object.StateFrame = value
		},
	}
}

func transferMapObjectInventory(cf *cryptfile.CryptFile, version uint16, object *server.Object, count int32) int32 {
	if count <= 0 {
		return 1
	}
	return xferInventoryStatus4F3E30(cf, mapObjectTransferServer(object), object, version, count)
}

func mapObjectTransferServer(object *server.Object) *server.Server {
	if world := object.Server(); world != nil {
		return world
	}
	return GetServer().S()
}
