package server

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

// ObeliskCreateNative54CA10 restores GAME.EXE 0054CA10 without passing the
// live Object through the legacy callback boundary.
func ObeliskCreateNative54CA10(obj *Object) {
	update := (*ObeliskUpdateData)(obj.UpdateData)
	update.Mana = 50
	obj.NeedSync()
}

// AnimCreateNative54CA50 restores GAME.EXE 0054CA50.
func AnimCreateNative54CA50(obj *Object) {
	obj.SetXStatus(2)
}

// TriggerCreateNative54CA60 restores GAME.EXE 0054CA60 against the fixed-width
// TriggerUpdateData record.
func TriggerCreateNative54CA60(obj *Object) {
	update := (*TriggerUpdateData)(obj.UpdateData)
	update.Colors = [6]uint8{90, 90, 90, 10, 10, 10}
}

// RewardMarkerCreateNative54CAC0 restores GAME.EXE 0054CAC0 against the
// pointer-independent RewardMarkerInitData record.
func RewardMarkerCreateNative54CAC0(obj *Object) {
	data := (*RewardMarkerInitData)(obj.InitData)
	data.CategoryMask = 255
	data.ChanceMode = 0
}

// InitializeMonsterCreationState54C480 binds the object and its cached
// update record to the original definition and monster creation defaults.
func (s *Server) InitializeMonsterCreationState54C480(
	monster *Object, update *MonsterUpdateData, definition *MonsterDef, configureSpells func(*Object),
) {
	update.MonsterDef = definition
	if definition != nil {
		health := monster.HealthData
		// FILD at 0054C4C3 and 0054C50A interprets the raw definition DWORDs as signed.
		monster.Experience = float32(int32(definition.ExperienceAward))
		baseHealth := uint16(definition.BaseHealth)
		health.Max = baseHealth
		health.Cur = baseHealth
		health.Baseline = baseHealth
		speed := float32(float64(int32(definition.SpeedSetting)) / 32)
		monster.BaseMovementSpeed = speed
		monster.MovementSpeed = speed
		update.RetreatLevel = definition.RetreatHealthRatio
		update.UseDefaultRetreatLevel = update.UseDefaultRetreatLevel&^0xff | 1
		update.ResumeLevel = definition.ResumeHealthRatio
		update.UseDefaultResumeLevel = update.UseDefaultResumeLevel&^0xff | 1
		update.StatusFlags = definition.DefaultStatusFlags
		update.DefinitionLoadOptions = update.DefinitionLoadOptions&^0xff | 1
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
	update.RoamFlags |= 0xff
	update.NPCStrength = update.NPCStrength&^0xff | 30
	update.InitialHealthScale = 1.0

	update.ScriptLookingForEnemy.Func = -1
	update.ScriptEnemySighted.Func = -1
	update.ScriptChangeFocus.Func = -1
	update.ScriptIsHit.Func = -1
	update.ScriptRetreat.Func = -1
	update.ScriptDeath.Func = -1
	update.ScriptCollision.Func = -1
	update.ScriptHearEnemy.Func = -1
	update.ScriptEndOfWaypoint.Func = -1
	update.ScriptLostEnemy.Func = -1

	update.SpellPower = 1
	update.InversionCooldownMin = 0
	update.InversionCooldownMax = uint16(s.TickRate() >> 1)
	update.SelfBuffCooldownMin = uint16(s.TickRate() * 3)
	update.SelfBuffCooldownMax = uint16(s.TickRate() * 10)
	update.OffensiveSpellCooldownMin = uint16(s.TickRate() * 3)
	rate := s.TickRate()
	update.RelatedSpellCooldownMin = 0
	update.OffensiveSpellCooldownMax = uint16(rate * 6)
	rate = s.TickRate()
	update.RetreatSpellCooldownMin = 0
	update.RelatedSpellCooldownMax = uint16(rate * 3)
	rate = s.TickRate()
	update.DialogStartFunc = -1
	update.DialogEndFunc = -1
	update.CurrentPolygonID = 0xDEADFACE
	update.RetreatSpellCooldownMax = uint16(rate * 6)
	configureSpells(monster)
	if monster.SubClass().AsMonster().Has(object.MonsterShopkeeper) {
		// GAME.EXE 0054C6BF and 0054C6C9 write the shop pricing defaults.
		shop := (*ShopkeeperInitData)(monster.InitData)
		shop.BuyMultiplier = 1.0
		shop.SellMultiplier = 0.33333
	}
	if monster.SubClass().AsMonster().Has(object.MonsterFemaleNPC) {
		for i := range update.Color {
			update.Color[i] = Color3{R: 210, G: 174, B: 121}
		}
	}
	update.DamageCarryBits = 0
	update.ReservedActionWord120 = 0
	update.ReservedActionWord124 = 0
}
