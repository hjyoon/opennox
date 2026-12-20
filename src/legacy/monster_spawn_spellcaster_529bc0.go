package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 00529C40 preserves these per-monster flags when merging defaults.
const monsterSavedStatus529C40 = object.MonStatusHoldYourGround | object.MonStatusCanSeeFriends |
	object.MonStatusCanHealSelf | object.MonStatusCanHealOthers | object.MonStatusAlwaysRun | object.MonStatusNeverRun

func monsterOnSpawnNative529BC0(obj *server.Object, getServer func() *server.Server) {
	if obj == nil {
		return
	}
	ud := obj.UpdateDataMonster()
	def := MonsterDefinitionByType_517560(int(obj.TypeInd))
	if def == nil {
		return
	}
	if byte(ud.DefinitionLoadOptions>>8) == 0 {
		if obj.HealthData == nil {
			return
		}
		health := uint16(def.BaseHealth)
		obj.HealthData.Cur = health
		obj.HealthData.Max = health
		obj.HealthData.Baseline = health
	}
	if byte(ud.DefinitionLoadOptions) == 1 {
		ud.StatusFlags = def.DefaultStatusFlags
	} else {
		const inherited = ((object.MonStatusFrustrated << 1) - 1) &^ monsterSavedStatus529C40
		ud.StatusFlags = ud.StatusFlags&^inherited | def.DefaultStatusFlags&inherited
	}
	if !ud.StatusFlags.Has(object.MonStatusCanCastSpells) {
		ud.StatusFlags &^= object.MonStatusCanHealSelf | object.MonStatusCanHealOthers
	}
	if byte(ud.UseDefaultRetreatLevel) == 1 {
		ud.RetreatLevel = def.RetreatHealthRatio
	}
	if byte(ud.UseDefaultResumeLevel) == 1 {
		ud.ResumeLevel = def.ResumeHealthRatio
	}
	if byte(ud.UseDefaultSpells) == 1 {
		getServer().MonsterAutoSpells54C0C0(obj)
	}
}
