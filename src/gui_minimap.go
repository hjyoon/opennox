package opennox

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

func minimapVisible_473670() int {
	return int(memmap.Uint8(0x5D4594, legacy.MinimapFlagsOffset_6E007C) & 1)
}

func toggleMinimap_473610() int {
	if inGameHUDHidden_477600() != 1 {
		if memmap.Uint8(0x5D4594, legacy.MinimapFlagsOffset_6E007C)&1 != 0 {
			clientPlaySoundSpecial(sound.SoundMapClose, 100)
			*memmap.PtrUint32(0x5D4594, legacy.MinimapFlagsOffset_6E007C) &= 0xFFFFFFFE
		} else {
			clientPlaySoundSpecial(sound.SoundMapOpen, 100)
			*memmap.PtrUint32(0x5D4594, legacy.MinimapFlagsOffset_6E007C) |= 0x1
		}
		noxClient.GUI.ViewportMarginsDirty_973F78 = 1
		return int(*memmap.PtrUint32(0x5D4594, legacy.MinimapFlagsOffset_6E007C))
	}
	return 0
}
