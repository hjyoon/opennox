package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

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
		const mutable = object.MonsterStatus((1<<22)-1) &^ object.MonsterStatus(0x19c40)
		ud.StatusFlags = ud.StatusFlags&^mutable | def.DefaultStatusFlags&mutable
	}
	if ud.StatusFlags&0x20 == 0 {
		ud.StatusFlags &^= 0x1800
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
