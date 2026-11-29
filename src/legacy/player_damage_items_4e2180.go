package legacy

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

func playerDamageItemsNative4E2180(target, source, effective *server.Object, damage int32, typ object.DamageType) {
	server.PlayerDamageItems4E2180(target, source, effective, damage, typ, server.PlayerDamageItemsRuntime4E2180{
		ItemArmorValue: itemDefendNative415C00,
		EquipDamage: func(item, owner, source, effective *server.Object, amount float32, typ object.DamageType) {
			equipDamageNative4E16D0(item, owner, source, effective, amount, typ)
		},
	})
}

func Nox_xxx_playerDamageItems_4E2180(target, source, effective *server.Object, damage int32, typ object.DamageType) {
	playerDamageItemsNative4E2180(target, source, effective, damage, typ)
}
