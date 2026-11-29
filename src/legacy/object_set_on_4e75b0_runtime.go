package legacy

import (
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func objectSetOnRuntime4E75B0(obj *server.Object) byte {
	return objectSetOnNative4E75B0(
		obj,
		func(obj *server.Object) {
			GetServer().S().Audio.EventObj(sound.SoundElevEnable, obj, 0, 0)
		},
		pendingCollisionEnqueue537610,
	)
}
