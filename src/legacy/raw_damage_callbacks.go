package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_soundPlayerDamageSound_5328B0  func(obj, obj2 *server.Object) int
	Nox_xxx_soundDefaultDamageSound_532E20 func(obj, obj2 *server.Object) int
)

var zombieEntryTypes534A10 = func() server.TypePredicateRuntime534A10 { return GetServer().S().TypePredicateRuntime534A10() }

// The public entries for these handlers run the original raw bodies. The
// ordinary Go registry also holds structured versions for gameplay callers.
func rawObjectDamageEntry(callback unsafe.Pointer) func(target, source, weapon unsafe.Pointer, damage, typ int32) int32 {
	switch callback {
	case rawDamageCallbackIDs[0]:
		return rawSkeletonDamageNative4E23C0
	case rawDamageCallbackIDs[1]:
		return rawStoneDamageNative4E24B0
	case rawDamageCallbackIDs[2]:
		return rawMechGolemDamageNative4E24E0
	case rawDamageCallbackIDs[3]:
		return rawFlammableDamageNative4E2520
	case rawDamageCallbackIDs[4]:
		return rawBlackPowderDamageNative4E2560
	default:
		return nil
	}
}

func registeredDamageSound(callback unsafe.Pointer) func(*server.Object, *server.Object) int {
	switch callback {
	case rawDamageCallbackIDs[5]:
		return Nox_xxx_soundDefaultDamageSound_532E20
	case rawDamageCallbackIDs[6]:
		return Nox_xxx_soundPlayerDamageSound_5328B0
	default:
		return nil
	}
}
