package legacy

import (
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func objectSetOffRuntime4E7600(obj *server.Object) uint32 {
	return objectSetOffInWorld4E7600(obj, nil)
}

func objectSetOffInWorld4E7600(obj *server.Object, world *server.Server) uint32 {
	return objectSetOffNative4E7600(obj, func(obj *server.Object) {
		audioWorld := world
		if audioWorld == nil {
			audioWorld = GetServer().S()
		}
		audioWorld.Audio.EventObj(sound.SoundElevDisable, obj, 0, 0)
	})
}
