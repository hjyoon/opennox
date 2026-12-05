package opennox

import (
	"math"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// initializeMonsterFromDefinition_54C480 applies the loaded definition and
// default AI settings from GAME.EXE 0054C480 (PE32 file offset 0x14C480).
func initializeMonsterFromDefinition_54C480(monster *server.Object) {
	world := noxServer
	update := monster.UpdateDataMonster()
	thingName := world.Types.ByInd(int(monster.TypeInd)).ID()
	update.SoundSet = legacy.Nox_xxx_getDefaultSoundSet_424350(thingName)
	definition := legacy.MonsterDefinitionByType_517560(int(monster.TypeInd))
	update.MonsterDef = definition
	if definition != nil {
		health := monster.HealthData
		monster.Experience = float32(definition.ExperienceAward)
		health.Cur = uint16(definition.BaseHealth)
		health.Baseline = uint16(definition.BaseHealth)
		health.Max = uint16(definition.BaseHealth)
		speed := float64(definition.SpeedSetting) / 32
		monster.BaseMovementSpeed = float32(speed)
		monster.MovementSpeed = float32(speed)
		update.RetreatLevel = definition.RetreatHealthRatio
		update.UseDefaultRetreatLevel = 1
		update.ResumeLevel = definition.ResumeHealthRatio
		update.UseDefaultResumeLevel = 1
		update.StatusFlags = definition.DefaultStatusFlags
		update.DefinitionLoadOptions = 1
		update.FleeRange = definition.FleeRange
	}
	update.AIStackIndex = 0
	update.AIStack[0].Action = uint32(ai.ACTION_IDLE)
	update.InitialAction = 0
	update.Aggression = 0.5
	update.ConfiguredAggression = 0.5
	update.SpellAimAccuracy = 0.5
	update.NPCSpeedSetting = 0.5
	update.SightRange = 150.0
	update.FollowRange = 30.0
	update.RoamFlags = math.MaxUint8
	update.NPCStrength = 30
	update.InitialHealthScale = 1.0

	update.ScriptLookingForEnemy = server.ScriptCallback{Func: -1}
	update.ScriptEnemySighted = server.ScriptCallback{Func: -1}
	update.ScriptChangeFocus = server.ScriptCallback{Func: -1}
	update.ScriptIsHit = server.ScriptCallback{Func: -1}
	update.ScriptRetreat = server.ScriptCallback{Func: -1}
	update.ScriptDeath = server.ScriptCallback{Func: -1}
	update.ScriptCollision = server.ScriptCallback{Func: -1}
	update.ScriptHearEnemy = server.ScriptCallback{Func: -1}
	update.ScriptEndOfWaypoint = server.ScriptCallback{Func: -1}
	update.ScriptLostEnemy = server.ScriptCallback{Func: -1}

	tickRate := world.TickRate()
	update.SpellPower = 1
	update.InversionCooldownMin = 0
	update.InversionCooldownMax = uint16(tickRate / 2)
	update.SelfBuffCooldownMin = uint16(tickRate * 3)
	update.SelfBuffCooldownMax = uint16(tickRate * 10)
	update.OffensiveSpellCooldownMin = uint16(tickRate * 3)
	update.OffensiveSpellCooldownMax = uint16(tickRate * 6)
	update.RelatedSpellCooldownMin = 0
	update.RelatedSpellCooldownMax = uint16(tickRate * 3)
	update.RetreatSpellCooldownMin = 0
	update.RetreatSpellCooldownMax = uint16(tickRate * 6)
	update.DialogStartFunc = -1
	update.DialogEndFunc = -1
	update.CurrentPolygonID = 0xDEADFACE
	legacy.Nox_xxx_monsterAutoSpells_54C0C0(monster)
	if monster.SubClass().AsMonster().Has(object.MonsterShopkeeper) {
		// GAME.EXE 0054C6BF and 0054C6C9 write the shop pricing defaults.
		shop := (*server.ShopkeeperInitData)(monster.InitData)
		shop.BuyMultiplier = 1.0
		shop.SellMultiplier = 0.33333
	}
	if monster.SubClass().AsMonster().Has(object.MonsterFemaleNPC) {
		for i := range update.Color {
			update.Color[i] = server.Color3{R: 210, G: 174, B: 121}
		}
	}
	update.DamageCarryBits = 0
	update.ReservedActionWord120 = 0
	update.ReservedActionWord124 = 0
}
