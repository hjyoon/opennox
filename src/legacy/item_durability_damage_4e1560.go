package legacy

import (
	"log/slog"
	"unsafe"

	"github.com/opennox/libs/object"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func itemDurabilityApplyDefendNative4E1560(
	effect *server.ModifierEff,
	item, owner, effective, source *server.Object,
	value *float32,
) bool {
	if effect == nil || effect.Defend.Callback == nil || value == nil {
		return true
	}
	fnc := effect.Defend.Callback
	if applyModifierDefendScalar(fnc, effect, value) {
		return true
	}
	if !legacyItemDurabilityDefendSupported4E1560() {
		return false
	}
	legacyItemDurabilityDefend4E1560(fnc, effect, item, owner, effective, source, value)
	return true
}

func itemDurabilityRuntime4E1560(s *server.Server) server.ItemDurabilityDamageRuntime4E1560 {
	return server.ItemDurabilityDamageRuntime4E1560{
		ApplyDefend: itemDurabilityApplyDefendNative4E1560,
		Damage: func(item, source, effective *server.Object, damage int32, typ object.DamageType) bool {
			return item.CallDamage(source, effective, int(damage), typ)
		},
		ReportHealth: func(owner, item *server.Object, before, after uint16) {
			reportItemHealthNative4E1650(s, owner, item, before, after)
		},
		Unsupported: func(
			reason string,
			item, owner, source, effective *server.Object,
			amount float32,
			typ object.DamageType,
		) {
			if s == nil || s.Log == nil {
				return
			}
			ptr := func(obj *server.Object) uint64 {
				return uint64(uintptr(unsafe.Pointer(obj)))
			}
			s.Log.Error("item durability native branch is not ported",
				slog.String("reason", reason),
				slog.Uint64("item_ptr", ptr(item)),
				slog.Uint64("owner_ptr", ptr(owner)),
				slog.Uint64("source_ptr", ptr(source)),
				slog.Uint64("effective_ptr", ptr(effective)),
				slog.Float64("amount", float64(amount)),
				slog.Int64("damage_type", int64(typ)),
			)
		},
	}
}

func playerDamageWeaponNative4E1560(
	item, owner, source, effective *server.Object,
	amount float32,
	typ object.DamageType,
) bool {
	s := GetServer().S()
	return server.PlayerDamageWeaponNative4E1560(
		item, owner, source, effective, amount, typ, itemDurabilityRuntime4E1560(s),
	)
}

func equipDamageNative4E16D0(
	item, owner, source, effective *server.Object,
	amount float32,
	typ object.DamageType,
) bool {
	s := GetServer().S()
	return server.EquipDamageNative4E16D0(
		item, owner, source, effective, amount, typ, itemDurabilityRuntime4E1560(s),
	)
}

func canEquipDamageNative4E16D0(item *server.Object) bool {
	if item == nil || item.HealthData == nil {
		return true
	}
	if item.UpdateData == nil || item.InitData == nil || item.Damage == nil {
		return false
	}
	modifier := item.InitDataModifier().Modifiers[1]
	return itemDurabilityCanApplyDefendNative4E1560(modifier)
}

func itemDurabilityCanApplyDefendNative4E1560(effect *server.ModifierEff) bool {
	if effect == nil || effect.Defend.Callback == nil {
		return true
	}
	return isModifierDefendScalar(effect.Defend.Callback) || legacyItemDurabilityDefendSupported4E1560()
}

func reportItemHealthNative4E1650(s *server.Server, owner, item *server.Object, before, after uint16) {
	if s == nil || owner == nil || item == nil || item.HealthData == nil ||
		!owner.ObjClass.Has(object.ClassPlayer) || owner.UpdateData == nil {
		return
	}
	player := owner.UpdateDataPlayer().Player
	if player == nil || s.NetSendPacketXxx == nil {
		return
	}
	if _, report := itemHealthReportDecision4E1650(item, before, after); !report {
		return
	}
	packet := server.BuildShopItemHealthPacket4D87A0(item)
	s.QueueSequencedImportantPacket_4E5390(player.Index(), packet[:], nil, 0)
}
func itemHealthReportDecision4E1650(item *server.Object, before, after uint16) (int, bool) {
	if noxflags.HasGame(noxflags.GameModeCoop) {
		return 0, true
	}
	oldBucket := itemHealthBucket57B190(before, item.HealthData.Max)
	newBucket := itemHealthBucket57B190(after, item.HealthData.Max)
	return newBucket, oldBucket != newBucket
}

func itemHealthBucket57B190(current, maximum uint16) int {
	// The original compares against exact binary halves and quarters.
	switch {
	case maximum == 0:
		return 4
	case current == maximum:
		return 0
	case 2*uint32(current) >= uint32(maximum):
		return 1
	case 4*uint32(current) >= uint32(maximum):
		return 2
	default:
		return 3
	}
}
