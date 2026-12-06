package opennox

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

func minimapVisible_473670() int {
	return int(memmap.Uint32(0x5D4594, legacy.MinimapFlagsOffset_6E007C) & legacy.MinimapVisibleFlag)
}

func toggleMinimap_473610() int {
	if hidden := inGameHUDHidden_477600(); hidden == 1 {
		return int(hidden)
	}
	flags := memmap.PtrUint32(0x5D4594, legacy.MinimapFlagsOffset_6E007C)
	var updated uint32
	if *flags&legacy.MinimapVisibleFlag != 0 {
		clientPlaySoundSpecial(sound.SoundMapClose, 100)
		updated = *flags &^ legacy.MinimapVisibleFlag
	} else {
		clientPlaySoundSpecial(sound.SoundMapOpen, 100)
		updated = *flags | legacy.MinimapVisibleFlag
	}
	noxClient.GUI.ViewportMarginsDirty_973F78 = 1
	*flags = updated
	return int(int32(updated))
}
