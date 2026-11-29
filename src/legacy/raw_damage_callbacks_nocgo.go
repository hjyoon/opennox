//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

var rawDamageCallbackMarkers [7]byte

var rawDamageCallbackIDs = func() [7]unsafe.Pointer {
	var ids [7]unsafe.Pointer
	for i := range ids {
		ids[i] = unsafe.Pointer(&rawDamageCallbackMarkers[i])
	}
	return ids
}()

func init() {
	names := [...]string{"SkeletonDamage", "StoneDamage", "MechGolemDamage", "FlammableDamage", "BlackPowderDamage"}
	for i, name := range names {
		callback := rawDamageCallbackIDs[i]
		raw := rawObjectDamageEntry(callback)
		server.RegisterObjectDamageGo(name, callback, func(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
			return raw(unsafe.Pointer(target), unsafe.Pointer(source), unsafe.Pointer(weapon), damage, int32(typ)) != 0
		})
	}
	server.RegisterObjectDamageSound("DefaultDamageSound", rawDamageCallbackIDs[5])
	server.RegisterObjectDamageSound("PlayerDamageSound", rawDamageCallbackIDs[6])
}

func rawDefaultDamageCallDamageNativeCallback4E0B30(_, _, _, _ unsafe.Pointer, _, _ int32) {
	panic("foreign damage callback requires cgo")
}

func rawDefaultDamageCallSoundNativeCallback4E0B30(_, _, _ unsafe.Pointer) {
	panic("foreign damage sound callback requires cgo")
}
