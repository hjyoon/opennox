package opennox

import (
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func init() {
	legacy.ClientPlaySoundSpecial = clientPlaySoundSpecialNative
	legacy.StopNativeAudioEffects = nativeAudioFX.stopPlayback
}

func clientPlaySoundSpecial(soundID sound.ID, volume int) {
	clientPlaySoundSpecialNative(soundID, volume)
}

func clientPlaySoundSpecialNative(snd sound.ID, volume int) {
	nativeAudioFX.play(snd, volume)
}

func Nox_xxx_soundPlayerDamageSound_5328B0(player, source *server.Object) int {
	return server.PlayPlayerDamageSound_5328B0(player, source)
}
