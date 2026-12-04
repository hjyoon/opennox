package opennox

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func nox_xxx_monsterCreateFn_54C480(u *server.Object) {
	s := noxServer
	ud := u.UpdateDataMonster()
	name := s.Types.ByInd(int(u.TypeInd)).ID()
	ud.SoundSet = legacy.Nox_xxx_getDefaultSoundSet_424350(name)
	def := legacy.Nox_xxx_monsterDefByTT_517560(int(u.TypeInd))
	ud.MonsterDef = def
	if def != nil {
		h := u.HealthData
		u.Experience = float32(def.Experience64)
		h.Cur = uint16(def.Health68)
		h.Baseline = uint16(def.Health68)
		h.Max = uint16(def.Health68)
		speed := float64(def.Speed76) / 32
		u.SpeedBase = float32(speed)
		u.SpeedCur = float32(speed)
		ud.RetreatLevel = def.RetreatRatio80
		ud.UseDefaultRetreatLevel = 1
		ud.ResumeLevel = def.ResumeRatio84
		ud.UseDefaultResumeLevel = 1
		ud.StatusFlags = def.StatusFlags92
		ud.DefinitionLoadOptions = 1
		ud.FleeRange = def.FleeRange88
	}
	ud.AIStackIndex = 0
	ud.AIStack[0].Action = uint32(ai.ACTION_IDLE)
	ud.InitialAction = 0
	ud.Aggression = 0.5
	ud.ConfiguredAggression = 0.5
	ud.SpellAimAccuracy = 0.5
	ud.NPCSpeedSetting = 0.5
	ud.SightRange = 150.0
	ud.FollowRange = 30.0
	ud.RoamFlags = math.MaxUint8
	ud.NPCStrength = 30
	ud.InitialHealthScale = 1.0

	ud.ScriptLookingForEnemy = server.ScriptCallback{Func: -1}
	ud.ScriptEnemySighted = server.ScriptCallback{Func: -1}
	ud.ScriptChangeFocus = server.ScriptCallback{Func: -1}
	ud.ScriptIsHit = server.ScriptCallback{Func: -1}
	ud.ScriptRetreat = server.ScriptCallback{Func: -1}
	ud.ScriptDeath = server.ScriptCallback{Func: -1}
	ud.ScriptCollision = server.ScriptCallback{Func: -1}
	ud.ScriptHearEnemy = server.ScriptCallback{Func: -1}
	ud.ScriptEndOfWaypoint = server.ScriptCallback{Func: -1}
	ud.ScriptLostEnemy = server.ScriptCallback{Func: -1}

	fps := s.TickRate()
	ud.SpellPower = 1
	ud.InversionCooldownMin = 0
	ud.InversionCooldownMax = uint16(fps / 2)
	ud.SelfBuffCooldownMin = uint16(fps * 3)
	ud.SelfBuffCooldownMax = uint16(fps * 10)
	ud.OffensiveSpellCooldownMin = uint16(fps * 3)
	ud.OffensiveSpellCooldownMax = uint16(fps * 6)
	ud.RelatedSpellCooldownMin = 0
	ud.RelatedSpellCooldownMax = uint16(fps * 3)
	ud.RetreatSpellCooldownMin = 0
	ud.RetreatSpellCooldownMax = uint16(fps * 6)
	ud.DialogStartFunc = -1
	ud.DialogEndFunc = -1
	ud.CurrentPolygonID = 0xDEADFACE
	legacy.Nox_xxx_monsterAutoSpells_54C0C0(u)
	if u.SubClass().AsMonster().Has(object.MonsterShopkeeper) {
		idata := u.InitData
		*(*float32)(unsafe.Add(idata, 1716)) = 1.0
		*(*float32)(unsafe.Add(idata, 1720)) = 0.33333
	}
	if u.SubClass().AsMonster().Has(object.MonsterFemaleNPC) {
		for i := range ud.Color {
			ud.Color[i] = server.Color3{R: 210, G: 174, B: 121}
		}
	}
	ud.DamageCarryBits = 0
	ud.ReservedActionWord120 = 0
	ud.ReservedActionWord124 = 0
}
