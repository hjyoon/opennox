package server

import "math"

// PlayerBotCreate4FA700 implements the raw public constructor. Cache the
// player record before allocation and world lookups, which may replace the
// unit's live record. Nil selected records preserve the original faults.
func (unit *Object) PlayerBotCreate4FA700(rt PlayerBotCreateRuntime4FA700) uint32 {
	player := (*PlayerUpdateData)(unit.UpdateData)
	if player.BotMonsterUpdate == nil {
		player.BotMonsterUpdate = rt.Allocate()
	}
	monster := player.BotMonsterUpdate
	if monster == nil {
		return 0
	}
	*monster = MonsterUpdateData{}
	monster.BotPlayerUpdate = player
	typ := rt.TypeID("NPC")
	monster.MonsterDef = rt.Definition(typ)
	monster.RetreatLevel = 0.25
	monster.UseDefaultRetreatLevel = 1
	monster.ResumeLevel = math.Float32frombits(1061997773)
	monster.UseDefaultResumeLevel = 1
	monster.StatusFlags = 186376
	monster.AIStackIndex = 0
	monster.AIStack[0].Action = 5
	monster.InitialAction = 38
	monster.ConfiguredAggression = 0.5
	monster.Aggression = math.Float32frombits(1062501089)
	monster.SightRange = 150
	monster.FollowRange = 30
	monster.RoamFlags = 255
	monster.SpellAimAccuracy = 1
	monster.NPCStrength = 30
	monster.NPCSpeedSetting = 0.5
	monster.InitialHealthScale = 1
	monster.ScriptLookingForEnemy.Func = -1
	monster.ScriptEnemySighted.Func = -1
	monster.ScriptChangeFocus.Func = -1
	monster.ScriptIsHit.Func = -1
	monster.ScriptRetreat.Func = -1
	monster.ScriptDeath.Func = -1
	monster.ScriptCollision.Func = -1
	monster.ScriptHearEnemy.Func = -1
	monster.ScriptEndOfWaypoint.Func = -1
	monster.ScriptLostEnemy.Func = -1
	monster.SpellPower = 3
	monster.DialogStartFunc = -1
	monster.DialogEndFunc = -1
	monster.CurrentPolygonID = 0xdeadface
	monster.HomeDirection = uint32(int32(int16(unit.FacingDirection)))
	monster.HomePosition = unit.WorldPosition
	// Read the raw class only after initialization and lookup. The guarded
	// PlayerClass helpers would conceal the original nil-player fault here.
	class := uint32(player.Player.Info().playerClass)
	if class == 0 {
		monster.FleeRange = 0
		return 0
	}
	if class != 1 && class != 2 {
		return class - 2
	}
	monster.FleeRange = 50
	monster.SpellInversionFlags = 0x08000000
	monster.StatusFlags |= 0x20
	monster.InversionCooldownMin = 0
	rate := rt.FPS()
	if class == 2 {
		monster.SpellPixieSwarmFlags = 0x10000000
	}
	monster.InversionCooldownMax = uint16(rate >> 1)
	monster.SelfBuffCooldownMin = 0
	if class == 1 {
		monster.SpellShieldFlags = 0x10000000
		monster.SpellHasteFlags = 0x10000000
		monster.SpellInvisibilityFlags = 0x10000000
		monster.SelfBuffCooldownMax = uint16(rt.FPS())
		monster.SpellConfuseFlags = 0x20000000
		monster.SpellFumbleFlags = 0x20000000
	} else {
		monster.SelfBuffCooldownMax = 6 * uint16(rt.FPS())
		monster.SpellPoisonFlags = 0x20000000
		monster.SpellStunFlags = 0x20000000
	}
	monster.OffensiveSpellCooldownMin = 3 * uint16(rt.FPS())
	monster.OffensiveSpellCooldownMax = 30 * uint16(rt.FPS())
	if class == 1 {
		switch chance := rt.Random(0, 100); {
		case chance < 33:
			monster.SpellFireballFlags = 0x40000000
		case chance < 66:
			monster.SpellDeathRayFlags = 0x40000000
		default:
			monster.SpellChainLightningFlags = 0x40000000
			monster.SpellMagicMissileFlags = 0x40000000
		}
	} else {
		monster.SpellFistFlags = 0x40000000
		monster.SpellMeteorFlags = 0x40000000
		monster.SpellSummonEmberDemonFlags = 0x40000000
		monster.SpellSummonEvilCherubFlags = 0x40000000
		monster.SpellSummonOgreBruteFlags = 0x40000000
	}
	monster.RelatedSpellCooldownMin = 0
	rate = rt.FPS()
	monster.SpellBlinkFlags = 0x80000000
	monster.RetreatSpellCooldownMin = 0
	monster.RelatedSpellCooldownMax = 2 * uint16(rate)
	result := rt.FPS()
	if class == 1 {
		result *= 6
	}
	monster.RetreatSpellCooldownMax = 6 * uint16(rt.FPS())
	return result
}
