package legacy

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func playerDamageElectricArmorSpecial4E2220() float32 {
	return *memmap.PtrFloat32(0x587000, 201108)
}

func playerDamageElectricArmorScale4E2220(s *server.Server, target *server.Object) float32 {
	return server.PlayerDamageElectricArmorScale4E2220(target, playerDamageElectricArmorSpecial4E2220,
		s.Modif.ItemHasMaterial7Modifier_4133D0, func(item *server.Object) float32 {
			if def := s.Modif.ArmorDefinitionByType_413270(int(item.TypeInd)); def != nil {
				return def.DamageCoefficientOrArmor
			}
			return 0
		})
}

func playerDamageRawElectricArmorScale4E2220(target *server.Object) float32 {
	return server.PlayerDamageElectricArmorScale4E2220(target, playerDamageElectricArmorSpecial4E2220,
		func(item *server.Object) bool { return rawMaterial7Native4133D0(item.CObj()) != 0 },
		func(item *server.Object) float32 { return float32(armorCoefficientNative415BD0(item.CObj())) })
}

type playerBlockWearRuntime4E22A0 struct {
	damage          func(item, target, source, effective *server.Object, amount float32, typ object.DamageType) bool
	setPlayerState  func(*server.Object, server.PlayerState) bool
	popMonsterState func(*server.Object)
}

func playerBlockWear4E22A0(target, source, weapon *server.Object, mask uint32, amount float32,
	typ object.DamageType, allowMissingArmor bool, runtime playerBlockWearRuntime4E22A0) bool {
	item := target.InvFirstItem
	for ; item != nil; item = item.InvNextItem {
		if item.Flags().Has(object.FlagEquipped) && uint32(item.SubClass())&mask != 0 {
			break
		}
	}
	effective := weapon
	if effective == nil {
		effective = source
	}
	runtime.damage(item, target, source, effective, amount, typ)
	// Retain the existing C armor adapter's missing-item check after the call.
	// The weapon entry reads the selected item's flags unconditionally.
	if allowMissingArmor && item == nil {
		return false
	}
	if !item.ObjFlags.Has(object.FlagDestroyed) {
		return false
	}
	if target.Class().Has(object.ClassPlayer) {
		runtime.setPlayerState(target, server.PlayerStateIdle)
	} else {
		runtime.popMonsterState(target)
	}
	return true
}

func applyShieldBlockWear_4E2330(target, source, weapon *server.Object, mask uint32, amount float32, typ object.DamageType) bool {
	return playerBlockWearNative4E22A0(target, source, weapon, mask, amount, typ, true)
}

func playerBlockWearNative4E22A0(target, source, weapon *server.Object, mask uint32, amount float32,
	typ object.DamageType, shield bool) bool {
	damage := playerDamageWeaponNative4E1560
	if shield {
		damage = equipDamageNative4E16D0
	}
	return playerBlockWear4E22A0(target, source, weapon, mask, amount, typ, shield, playerBlockWearRuntime4E22A0{
		damage:          damage,
		setPlayerState:  Nox_xxx_playerSetState_4FA020,
		popMonsterState: func(o *server.Object) { o.MonsterPopAction() },
	})
}
