package server

import (
	"unsafe"

	"github.com/opennox/libs/object"
)

type UnitSetHPRuntime4E4560 struct {
	CheckHeld   func(uint32, *Object)
	SetPlayerHP func(uint32, uint16)
	ProtectHeld func(uint32, *Object) int32
}

// SetHP4E4560 updates the live health record and sync masks in original
// order. The result carries the current holder address or the signed status
// returned by the final protection call.
func (obj *Object) SetHP4E4560(amount uint16, rt UnitSetHPRuntime4E4560) uintptr {
	if obj.HealthData == nil {
		return 0
	}
	obj.NeedSync()
	if holder := obj.InvHolder; holder != nil && holder.Class().Has(object.ClassPlayer) {
		rt.CheckHeld(holder.UpdateDataPlayer().Player.ProtInventoryItems, obj)
	}

	obj.HealthData.Cur = amount
	if obj.Class().Has(object.ClassPlayer) {
		rt.SetPlayerHP(obj.UpdateDataPlayer().Player.ProtUnitHPCur, amount)
	}

	if obj.Class().Has(object.ClassMonster) && obj.MonsterClass().Has(object.MonsterMonitor) {
		obj.markSyncField(objectSyncFieldHealth)
	}

	holder := obj.InvHolder
	if holder != nil && holder.Class().Has(object.ClassPlayer) {
		status := rt.ProtectHeld(holder.UpdateDataPlayer().Player.ProtInventoryItems, obj)
		return uintptr(int64(status))
	}
	return uintptr(unsafe.Pointer(holder))
}
