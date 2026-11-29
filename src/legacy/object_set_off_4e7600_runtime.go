package legacy

import (
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func objectSetOffRuntime4E7600(obj *server.Object) uint32 {
	return objectSetOffNative4E7600(obj, func(obj *server.Object) {
		GetServer().S().Audio.EventObj(sound.SoundElevDisable, obj, 0, 0)
	})
}
