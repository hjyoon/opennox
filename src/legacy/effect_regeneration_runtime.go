package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var regenerationEffectCall4E01D0 = func(effect *server.ModifierEff, item *server.Object) {
	GetServer().S().EffectRegeneration4E01D0(effect, item, unitAdjustHPCall4EE460)
}

var regenerationEffectID4E01D0 unsafe.Pointer

func regenerationEffectPointerNative4E01D0() unsafe.Pointer { return regenerationEffectID4E01D0 }

func registerRegenerationEffect4E01D0(id unsafe.Pointer) {
	regenerationEffectID4E01D0 = id
	server.RegisterNativeModifUpdateEffect("RegenerationUpdate", id, server.ModEffectParseInt,
		func(effect *server.ModifierEff, item *server.Object) {
			regenerationEffectCall4E01D0(effect, item)
		})
}
