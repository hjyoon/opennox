package legacy

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const mapRewardNameCapacity = 128

// Spell rewards, ability rewards and field guides share the object record and
// inventory transfer. Each caller still caches its fields in the original order.
type mapRewardXferDeps[O any] struct {
	loadStateFrame    func(O) uint32
	rwVersion         func(uint16) uint16
	mapReadWrite      func(O, int32) int32
	readMode          func() int32
	rwByte            func(uint8) uint8
	transferInventory func(uint16, O, int32) int32
	storeStateFrame   func(O, uint32)
}

func (d mapRewardXferDeps[O]) transferObject(object O, currentVersion uint16) (uint16, bool) {
	version := d.rwVersion(currentVersion)
	signedVersion := int16(version)
	if signedVersion > int16(currentVersion) {
		return version, false
	}
	return version, d.mapReadWrite(object, int32(signedVersion)) != 0
}

func (d mapRewardXferDeps[O]) finish(object O, version uint16, savedStateFrame uint32) int32 {
	// The object record loader puts the inventory count in the live frame.
	count := d.loadStateFrame(object)
	if count != 0 && d.readMode() == 1 && d.transferInventory(version, object, int32(count)) == 0 {
		return 0
	}
	d.storeStateFrame(object, savedStateFrame)
	return 1
}

func mapRewardXferRuntimeDeps(cf *cryptfile.CryptFile, inventory func(uint16, *server.Object, int32) int32) mapRewardXferDeps[*server.Object] {
	return mapRewardXferDeps[*server.Object]{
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
		rwByte: func(value uint8) uint8 {
			return transferMapByte_426AC0(cf, value)
		},
		transferInventory: inventory,
		storeStateFrame: func(object *server.Object, value uint32) {
			object.StateFrame = value
		},
	}
}

func transferMapRewardInventory(version uint16, object *server.Object, count int32) int32 {
	return xferInventoryCall4F3E30(object, version, count)
}
