package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

var buffApplyExportImpl4FF380 = buffApplyLegacy4FF380
var spellBuffOffExportImpl4FF5B0 = spellBuffOffLegacy4FF5B0

func removeInvisibilityAndInvulnerability_5341D0(unit *server.Object) int32 {
	spellBuffOffExportImpl4FF5B0(unit, int32(server.ENCHANT_INVISIBLE))
	return spellBuffOffExportImpl4FF5B0(unit, int32(server.ENCHANT_INVULNERABLE))
}

func buffApplyCall4FF380(unit *server.Object, buff int32, duration int16, power int8) {
	buffApplyExportImpl4FF380(unit, buff, duration, power)
}

func resetUnitBuffProtection(player *server.Player, flags uint32) {
	setPlayerProtectedIntegerStat_56F780(player.ProtUnitBuffs, flags)
}

func spellBuffOffRuntime4FF5B0() server.SpellBuffOffRuntime4FF5B0 {
	return server.SpellBuffOffRuntime4FF5B0{
		ResetPlayerProtection: resetUnitBuffProtection,
	}
}

func spellBuffOffLegacy4FF5B0(unit *server.Object, buff int32) int32 {
	return GetServer().S().SpellBuffOff4FF5B0(unit, buff, spellBuffOffRuntime4FF5B0())
}

func buffApplyRuntime4FF380(world *server.Server) server.BuffApplyRuntime4FF380 {
	return server.BuffApplyRuntime4FF380{
		GameFlags: func() noxflags.GameFlag {
			return GameFlagsInWorld_40A5B0(world)
		},
		BuffOff: func(unit *server.Object, buff server.EnchantID) int32 {
			return world.SpellBuffOff4FF5B0(unit, int32(buff), spellBuffOffRuntime4FF5B0())
		},
		ResetPlayerProtection: resetUnitBuffProtection,
	}
}

func buffApplyLegacy4FF380(unit *server.Object, buff int32, duration int16, power int8) {
	world := GetServer().S()
	world.BuffApply4FF380(unit, buff, duration, power, buffApplyRuntime4FF380(world))
}

func unitBuffClearRuntime4FF580() server.UnitBuffClearRuntime4FF580 {
	return server.UnitBuffClearRuntime4FF580{
		ResetPlayerProtection: resetUnitBuffProtection,
	}
}

func unitBuffClearLegacy4FF580(unit *server.Object) {
	unit.UnitBuffClear4FF580(unitBuffClearRuntime4FF580())
}

func unitBuffUpdateRuntime4FF620(srv Server) server.UnitBuffUpdateRuntime4FF620 {
	return server.UnitBuffUpdateRuntime4FF620{
		DamageClear: unitDamageClearCall4EE5E0,
		IncrementElimDeath: func(unit *server.Object) {
			srv.PlayerIncrementElimDeath4D8D40(unit)
		},
		BuffOff: func(unit *server.Object, buff server.EnchantID) {
			_ = spellBuffOffLegacy4FF5B0(unit, int32(buff))
		},
	}
}

func unitBuffUpdateLegacy4FF620(unit *server.Object) {
	srv := GetServer()
	srv.S().UnitBuffUpdate4FF620(unit, unitBuffUpdateRuntime4FF620(srv))
}

func unitBuffTimerLegacy4FF550(unit *server.Object, buff int32) uint32 {
	return unit.UnitBuffTimer4FF550(buff)
}

func unitBuffPowerLegacy4FF570(unit *server.Object, buff int32) uint8 {
	return unit.UnitBuffPower4FF570(buff)
}

func Nox_xxx_buffApplyTo_4FF380(target *server.Object, enchant server.EnchantID, durationFrames int, power int) {
	buffApplyLegacy4FF380(target, int32(enchant), int16(durationFrames), int8(power))
}

// ApplyUnitBuffInWorld_4FF380 applies the effect using the world's rules, types and audio.
func ApplyUnitBuffInWorld_4FF380(world *server.Server, target *server.Object, enchant server.EnchantID, durationFrames int, power int) {
	world.BuffApply4FF380(target, int32(enchant), int16(durationFrames), int8(power), buffApplyRuntime4FF380(world))
}

func Nox_xxx_spellBuffOff_4FF5B0(target *server.Object, enchant server.EnchantID) {
	_ = spellBuffOffLegacy4FF5B0(target, int32(enchant))
}

// RemoveUnitBuffInWorld_4FF5B0 removes the effect using the world's spells and audio.
func RemoveUnitBuffInWorld_4FF5B0(world *server.Server, target *server.Object, enchant server.EnchantID) {
	world.SpellBuffOff4FF5B0(target, int32(enchant), spellBuffOffRuntime4FF5B0())
}

func Nox_xxx_unitRaise_4E46F0(unit *server.Object, height float32) {
	unit.Raise(height)
}
