package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func mapPushRuntime52E040(callback, arg int) server.MapPushUnitsAroundRuntime52E040 {
	runtime := server.MapPushUnitsAroundRuntime52E040{Wake: Nox_xxx_unitHasCollideOrUpdateFn_537610}
	if callback != 0 {
		runtime.BeforeForce = func(p *server.Object, distance float32) {
			mapPushForeignBefore52E040(uintptr(callback), p, distance, uintptr(arg))
		}
	}
	return runtime
}

func mapPushUnitsAroundNative52E040(pos *types.Pointf, outer, inner, force float32, _ *server.Object, callback, arg int) {
	GetServer().S().MapPushUnitsAroundPtr52E040(pos, outer, inner, force, mapPushRuntime52E040(callback, arg))
}

// Retain the dynamic native dispatch used by the original public entry.
var mapPushUnitsAroundCall52E040 = mapPushUnitsAroundNative52E040

func Nox_xxx_mapPushUnitsAround_52E040(pos types.Pointf, outer, inner, force float32, source *server.Object, callback, arg int) {
	mapPushUnitsAroundCall52E040(&pos, outer, inner, force, source, callback, arg)
}

func Nox_xxx_mapPushUnitsAroundPtr52E040(pos *types.Pointf, outer, inner, force float32, source *server.Object, callback, arg int) {
	mapPushUnitsAroundCall52E040(pos, outer, inner, force, source, callback, arg)
}
