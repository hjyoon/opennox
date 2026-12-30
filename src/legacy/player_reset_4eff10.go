package legacy

import "github.com/opennox/opennox/v1/server"

func playerResetRuntime4EFF10() server.PlayerResetRuntime4EFF10 {
	outer := GetServer()
	s := outer.S()
	return server.PlayerResetRuntime4EFF10{
		AwardBeastScrolls: Nox_xxx_spellAwardAll1_4EFD80,
		AwardSpells:       Nox_xxx_spellAwardAll2_4EFC80,
		CancelAbilities:   CancelUnitAbilities_4FC180,
		ReadValues: func(unit *server.Object, rewardArg int32) {
			_ = playerReadValuesCall4EEDC0(unit, rewardArg)
		},
		AwardWarriorAbilities: Nox_xxx_spellAwardAll3_4EFE10,
		ProtectMana: func(token uint32, value uint16) {
			setPlayerProtectedIntegerStat_56F780(token, uint32(value))
		},
		SetHealthMaximum: Nox_xxx_unitHPsetOnMax_4EE6F0,
		SetPlayerState: func(unit *server.Object, state server.PlayerState) {
			_ = Nox_xxx_playerSetState_4FA020(unit, state)
		},
		ClearBuffs:         unitBuffClearLegacy4FF580,
		CancelSpells:       Nox_xxx_playerCancelSpells_4FEAE0,
		RemovePoison:       Nox_xxx_removePoison_4EE9D0,
		ResetPlayerRuntime: ClearPlayerWaypoints_4F7950,
		ReportTotalHealth: func(playerInd uint8, unit *server.Object) {
			_ = netReportTotalHealthNative4D85C0(s, playerInd, unit)
		},
		ReportTotalMana: func(playerInd uint8, unit *server.Object) {
			NetReportTotalManaNative4D88C0(s, playerInd, unit)
		},
	}
}

func playerResetCall4EFF10(unit *server.Object) int32 {
	return GetServer().S().PlayerReset4EFF10(unit, playerResetRuntime4EFF10())
}

var (
	Nox_xxx_spellAwardAll1_4EFD80 func(p *server.Player)
	Nox_xxx_spellAwardAll2_4EFC80 func(p *server.Player)
	Nox_xxx_spellAwardAll3_4EFE10 func(p *server.Player)
	CancelUnitAbilities_4FC180    func(cu *server.Object)
)

func Nox_xxx_removePoison_4EE9D0(obj *server.Object) {
	GetServer().S().RemovePoison4EE9D0(obj)
}

func Nox_xxx_playerCancelSpells_4FEAE0(caster *server.Object) {
	_ = playerCancelSpellsLegacy4FEAE0(caster)
}

func playerCancelSpellsLegacy4FEAE0(caster *server.Object) int32 {
	return GetServer().S().Spells.Dur.PlayerCancelSpells4FEAE0(caster)
}
