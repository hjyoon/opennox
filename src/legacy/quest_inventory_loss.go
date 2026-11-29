package legacy

import (
	"unsafe"

	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func questGemTypeCache54D080() [3]*uint32 {
	return [3]*uint32{
		(*uint32)(unsafe.Pointer(&legacyAddressableWords.dword_5d4594_2491676)),
		memmap.PtrUint32(0x5D4594, 2491680),
		memmap.PtrUint32(0x5D4594, 2491684),
	}
}

func questLoseGems54D080(unit *server.Object) {
	outer := GetServer()
	outer.S().QuestLoseGems54D080(unit, questGemTypeCache54D080(), outer.DelayedDelete, func(unit *server.Object, amount int32) {
		Nox_xxx_playerAddGold_4FA590(unit, int(amount))
	})
}

func questLoseArmor54CD30(unit *server.Object) {
	outer := GetServer()
	outer.S().QuestLoseArmor54CD30(unit, outer.DelayedDelete)
}

func questLoseWeapon54CC40(unit *server.Object) {
	outer := GetServer()
	outer.S().QuestLoseWeapon54CC40(unit, func(item *server.Object, class uint8) int32 {
		return int32(bool2int(Nox_xxx_playerClassCanUseItem_57B3D0(item, player.Class(class))))
	}, outer.DelayedDelete)
}

func questPenalty54CBD0(unit *server.Object) {
	GetServer().S().QuestPenalty54CBD0(unit, server.QuestPenaltyRuntime54CBD0{
		SubGold: func(unit *server.Object, amount uint32) {
			Nox_xxx_playerSubGold_4FA5D0(unit, int(amount))
		},
		LoseGems: func(unit *server.Object) {
			questLoseGems54D080(unit)
		},
		LoseWeapon: func(unit *server.Object) {
			questLoseWeapon54CC40(unit)
		},
		LoseArmor: func(unit *server.Object) {
			questLoseArmor54CD30(unit)
		},
	})
}
