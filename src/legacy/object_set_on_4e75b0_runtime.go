package legacy

import (
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func objectSetOnRuntime4E75B0(obj *server.Object) byte {
	return objectSetOnInWorld4E75B0(obj, nil)
}

func objectSetOnInWorld4E75B0(obj *server.Object, world *server.Server) byte {
	return objectSetOnNative4E75B0(
		obj,
		func(obj *server.Object) {
			audioWorld := world
			if audioWorld == nil {
				audioWorld = GetServer().S()
			}
			audioWorld.Audio.EventObj(sound.SoundElevEnable, obj, 0, 0)
		},
		func(obj *server.Object) byte {
			if world == nil {
				return enqueueObjectCollision_537610(obj)
			}
			return enqueuePendingCollisionInWorld_537610(obj, world)
		},
	)
}
