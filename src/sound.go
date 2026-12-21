package opennox

import (
	"github.com/opennox/libs/object"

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
	if source == nil {
		return 1
	}
	armorMaterial := uint16(object.MaterialFlesh)
	for armor := player.InvFirstItem; armor != nil; armor = armor.InvNextItem {
		if armor.Class().Has(object.ClassArmor) && armor.SubClass().AsArmor().Has(object.ArmorBreastplate) {
			if server.ItemHasMaterial7Modifier4133D0(armor) {
				armorMaterial = uint16(object.MaterialDiamond)
			} else if armor.Material > armorMaterial {
				armorMaterial = armor.Material
			}
		}
	}
	player.Server().PlayMaterialImpact_532930(player, armorMaterial, source.Material)
	return 1
}
