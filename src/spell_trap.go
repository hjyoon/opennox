package opennox

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func castGlyph_537FA0(spellID spell.ID, _, owner, castingObject *server.Object, castArg *server.SpellAcceptArg, _ int) int {
	s := noxServer
	if !owner.Class().Has(object.ClassPlayer) {
		return 1
	}
	update := owner.UpdateDataPlayer()
	playerInfo := update.Player
	maxTraps := s.Balance.Int32("MaxTrapCount")
	if int32(update.ActiveGlyphCount) >= maxTraps {
		s.NetInformTextMsg(playerInfo.PlayerIndex(), 0, 5)
		return 0
	}
	if update.PreparedSpellCount == 0 {
		s.NetInformTextMsg(playerInfo.PlayerIndex(), 0, 7)
		return 0
	}
	glyph := s.NewObjectByTypeID("Glyph")
	if glyph == nil {
		return 0
	}
	if playerInfo.PlayerClass() != player.Conjurer {
		s.CreateObjectAt(glyph, owner, castingObject.Pos())
		snd := s.Spells.DefByInd(spellID).GetCastSound()
		s.Audio.EventObj(snd, castingObject, 0, 0)
	} else {
		if !bomberCountBelowLimit_538070(int32(countOwnedBombers_538250(owner)), s.Balance.Float32("MaxBomberCount")) {
			s.NetInformTextMsg(playerInfo.PlayerIndex(), 0, 5)
			s.DelayedDelete(glyph)
			return 0
		}
		if !canSummonCreature_500D70(owner, 5) {
			s.DelayedDelete(glyph)
			return 0
		}
		pos := s.RandomReachablePointAround(50.0, castingObject.Pos())
		var bomb *server.Object
		if owner != nil {
			bomb = summonCreatureAt_5016C0(int32(s.Types.BomberID()), &pos, owner, uint8(owner.FacingDirection))
		} else {
			bomb = summonCreatureAt_5016C0(int32(s.Types.BomberID()), &pos, nil, 0)
		}
		if bomb != nil {
			legacy.PutInventoryItem_4F3070(bomb, glyph, 1)
		}
		s.Audio.EventObj(sound.SoundBomberSummon, castingObject, 0, 0)
	}
	glyphData := glyph.InitDataGlyph()
	*glyphData = server.GlyphInitData{
		SpellsCnt: 0,
		SpellArg: server.SpellAcceptArg{
			Pos: castArg.Pos,
		},
	}
	for i := 0; i < int(update.PreparedSpellCount); i++ {
		preparedSpell := spell.ID(update.PreparedSpellIDs[i])
		if spl := s.Spells.DefByInd(preparedSpell); spl != nil && spl.Enabled {
			glyphData.Spells[glyphData.SpellsCnt] = uint32(preparedSpell)
			glyphData.SpellsCnt++
		}
	}
	update.PreparedSpellCount = 0
	glyph.FacingDirection = castingObject.FacingDirection
	glyph.NextFacingDirection = castingObject.FacingDirection
	if playerInfo.PlayerClass() == player.Wizard {
		update.ActiveGlyphCount++
	}
	return 1
}

// isScriptBomber_516B69 checks the class and subclass of a resolved object.
// GAME.EXE PE32 file offset 0x116B69.
func isScriptBomber_516B69(bomber *server.Object) bool {
	return bomber != nil && bomber.Class().Has(object.ClassMonster) && bomber.SubClass().AsMonster().Has(object.MonsterBomber)
}

func setBomberSpells(bomber *server.Object, spells ...spell.ID) {
	if !isScriptBomber_516B69(bomber) {
		return
	}
	var slots [len(server.GlyphInitData{}.Spells)]spell.ID
	count := 0
	for _, spellID := range spells {
		if !spellID.Valid() {
			continue
		}
		slots[count] = spellID
		count++
		if count == len(slots) {
			break
		}
	}
	noxServer.replaceBomberGlyph_516A80(bomber, slots[:])
}

// replaceBomberGlyph_516A80 deletes the first existing Glyph before allocating
// its replacement. The classic caller supplies exactly the three original
// slots, including zeros for unrecognized names. GAME.EXE PE32 offset 0x116A80.
func (s *Server) replaceBomberGlyph_516A80(bomber *server.Object, spellSlots []spell.ID) {
	glyphType := s.Types.ScriptBomberGlyphType_81B16C()
	for item := bomber.FirstItem(); item != nil; item = item.NextItem() {
		if uint32(item.TypeInd) == glyphType {
			s.DelayedDelete(item)
			break
		}
	}
	glyph := s.NewObjectByTypeID("Glyph")
	if glyph == nil {
		return
	}
	glyphData := glyph.InitDataGlyph()
	var spellCount uint32
	for slot, spellID := range spellSlots {
		glyphData.Spells[slot] = uint32(spellID)
		if spellID != 0 {
			spellCount++
		}
	}
	// The original count writes at 00516B03 through 00516B1A are byte stores.
	glyphData.SpellsCnt = glyphData.SpellsCnt&^0xff | spellCount
	glyphData.SpellArg = server.SpellAcceptArg{Pos: bomber.WorldPosition}
	legacy.PutInventoryItem_4F3070(bomber, glyph, 1)
}

// 00538063 stores the signed count as binary32 for the comparison at 00538070.
func bomberCountBelowLimit_538070(count int32, limit float32) bool {
	return legacycrt.Float32TowardZero(float64(count)) < limit
}

func countOwnedBombers_538250(owner *server.Object) int {
	cnt := 0
	for it := owner.FirstOwned(); it != nil; it = it.NextOwned() {
		if it.Class().Has(object.ClassMonster) && it.SubClass().AsMonster().Has(object.MonsterBomber) {
			cnt++
		}
	}
	return cnt
}

// detonateGlyphOnUpdate_538280 triggers a nearby glyph on its next update.
// GAME.EXE 00537E41 stores this callback in the object's update field.
func detonateGlyphOnUpdate_538280(glyph *server.Object) {
	triggerGlyph_537C10(glyph, nil)
}

func glyphDeath_54DF30(glyph *server.Object) {
	triggerGlyph_537C10(glyph, nil)
}

func collideGlyph_4E9A00(glyph, collider *server.Object, collision unsafe.Pointer) {
	noxServer.GlyphCollide4E9A00(glyph, collider, collision, server.GlyphCollideRuntime4E9A00{
		Trigger: triggerGlyph_537C10,
	})
}

func castDetonateGlyphs_537E60(spellID spell.ID, _, owner, castingObject *server.Object, _ *server.SpellAcceptArg, _ int) int {
	s := noxServer
	pos := castingObject.Pos()
	const dist = 300
	rect := types.RectFromPointsf(pos.Sub(types.Ptf(dist, dist)), pos.Add(types.Ptf(dist, dist)))
	snd := s.Spells.DefByInd(spellID).GetCastSound()
	s.Audio.EventObj(snd, owner, 0, 0)
	for {
		var found *server.Object
		s.Map.EachObjInRect(rect, func(it *server.Object) bool {
			if int(it.TypeInd) != s.Types.GlyphID() || it.Flags().Has(object.FlagDestroyed) {
				return true
			}
			glyphOwner := castingObject.FindOwnerChainPlayer()
			if it.HasOwner(glyphOwner) || it.ObjOwner == nil && !glyphOwner.Class().Has(object.ClassPlayer) {
				if s.MapTraceRayAt(castingObject.Pos(), it.Pos(), nil, nil, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows) {
					found = it
					return false
				}
			}
			return true
		})
		if found == nil {
			break
		}
		triggerGlyph_537C10(found, nil)
	}
	return 1
}

func triggerGlyph_537C10(glyph, explicitTarget *server.Object) {
	s := noxServer
	glyphData := glyph.InitDataGlyph()
	if glyph.Flags().Has(object.FlagDestroyed) {
		return
	}
	owner := glyph.FindOwnerChainPlayer()
	s.DelayedDelete(glyph)
	if owner != nil && owner.Class().Has(object.ClassPlayer) {
		ud := owner.UpdateDataPlayer()
		if ud.Player.PlayerClass() == player.Wizard {
			if ud.ActiveGlyphCount != 0 {
				ud.ActiveGlyphCount--
			}
		}
	}
	if explicitTarget != nil {
		glyphData.SpellArg.Obj = explicitTarget
	} else {
		searchRadius := s.Balance.Float32("GlyphRange")
		glyphData.SpellArg.Obj = findNearestSpellTarget_4E6EA0(glyph, searchRadius, &trapSearchArg{
			DirectionMask:      15,
			RequireInteraction: 1,
			EnemiesOnly:        0,
			AllowedClasses:     object.MaskUnits,
			ExcludedClasses:    0,
			AllowedSubclasses:  math.MaxUint32,
			ExcludedSubclasses: 0,
			AllowedFlags:       math.MaxUint32,
			ExcludedFlags:      object.FlagDead,
		})
	}

	castStoredGlyphSpells_537CDC(glyph, owner, glyphData, explicitTarget != nil, glyphSpellCallbacks{
		hasFlags: s.Spells.HasFlags,
		precheck: s.SpellPrecheck4FD0E0,
		power:    s.Server.SpellPower4FE7B0,
		cast:     s.Nox_xxx_spellAccept4FD400,
	})
	// GAME.EXE 00537D5B–00537DA8 (PE32 0x137D5B–0x137DA8) passes the live
	// position to each effect and reads it again for the chain rectangle.
	s.SendPointFX_522FF0(netmsg.MSG_FX_BLUE_SPARKS, glyph.Pos())
	s.Audio.EventPos(sound.SoundGlyphDetonate, glyph.Pos(), 0, 0)
	pos := glyph.Pos()
	const dist = 100
	rect := types.RectFromPointsf(pos.Sub(types.Ptf(dist, dist)), pos.Add(types.Ptf(dist, dist)))
	s.Map.EachObjInRect(rect, func(it *server.Object) bool {
		if it != glyph && !it.Flags().Has(object.FlagDestroyed) {
			if int(it.TypeInd) == s.Types.GlyphID() {
				if s.MapTraceRayAt(glyph.Pos(), it.Pos(), nil, nil, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows) {
					it.Update = legacy.GlyphDetonateUpdatePointer_538280()
					s.Objs.AddToUpdatable(it)
				}
			}
		}
		return true
	})
}

type glyphSpellCallbacks struct {
	hasFlags func(spell.ID, things.SpellFlags) bool
	precheck func(*server.Object, spell.ID) int32
	power    func(spell.ID, *server.Object) int32
	cast     func(spell.ID, *server.Object, *server.Object, *server.Object, *server.SpellAcceptArg, int) bool
}

// GAME.EXE 00537CDC–00537D59 (PE32 0x137CDC–0x137D59) reloads the
// low byte of the count after each slot and the spell ID between callbacks.
func castStoredGlyphSpells_537CDC(glyph, owner *server.Object, data *server.GlyphInitData, hasExplicitTarget bool, callbacks glyphSpellCallbacks) {
	for i := 0; i < int(uint8(data.SpellsCnt)); i++ {
		if callbacks.hasFlags(spell.ID(data.Spells[i]), things.SpellFlagUnk1) && !hasExplicitTarget {
			continue
		}
		if callbacks.precheck(owner, spell.ID(data.Spells[i])) != 0 {
			continue
		}
		level := 2
		if owner.Class().Has(object.ClassPlayer) {
			level = int(callbacks.power(spell.ID(data.Spells[i]), owner))
		}
		callbacks.cast(spell.ID(data.Spells[i]), owner, owner, glyph, &data.SpellArg, level)
	}
}

type trapSearchArg = targetSearchArg4E6EA0[*server.Object]

func findNearestSpellTarget_4E6EA0(source *server.Object, radius float32, filter *trapSearchArg) *server.Object {
	s := noxServer
	return targetSearch4E6EA0(source, radius, filter, targetSearch4E6EA0Hooks[*server.Object]{
		eachInCircle: func(origin *server.Object, radius float32, visit func(*server.Object)) {
			s.Map.VisitObjectsInCircle_517F90(&origin.WorldPosition, radius, visit)
		},
		class:           func(unit *server.Object) object.Class { return unit.ObjClass },
		subClass:        func(unit *server.Object) object.SubClass { return unit.ObjSubClass },
		flags:           func(unit *server.Object) object.Flags { return unit.ObjFlags },
		position:        func(unit *server.Object) types.Pointf { return unit.WorldPosition },
		facingDirection: func(unit *server.Object) int16 { return int16(unit.FacingDirection) },
		sameTeam:        legacy.UnitsHaveSameTeam_4EC520,
		playerStatus: func(unit *server.Object) uint32 {
			return unit.ControllingPlayer().StatusFlags
		},
		isEnemy: s.IsEnemyTo,
		direction: func(origin types.Pointf, facing int16, target types.Pointf) uint32 {
			return uint32(legacy.Nox_server_testTwoPointsAndDirection_4E6E50(origin, facing, target))
		},
		canInteract: s.CanInteract,
	})
}

func expireSpellProjectile_4E71F0(projectile *server.Object) {
	s := noxServer
	spellProjectileExpireObject4E71F0(projectile, findNearestSpellTarget_4E6EA0, s.Nox_xxx_spellAccept4FD400, s.DelayedDelete)
}

func handleBomberDeath_54A150(bomber *server.Object) int {
	s := noxServer
	update := bomber.UpdateDataMonster()
	s.SendPointFX_522FF0(netmsg.MSG_FX_EXPLOSION, bomber.Pos())
	s.Audio.EventObj(sound.SoundBomberDie, bomber, 0, 0)

	// GAME.EXE 0054A17F (PE32 0x14A17F) reads the head item after the effects.
	glyph := bomber.FirstItem()
	if glyph == nil {
		s.Nox_xxx_mapDamageUnitsAround(bomber.Pos(), 50.0, 30.0, 10, object.DamageExplosion, bomber, nil, wallDamageEnabled_5B8198)
		legacy.Nox_xxx_mapPushUnitsAround_52E040(bomber.Pos(), 50.0, 30.0, 30.0, bomber, 0, 0)
		return 1
	}
	owner := glyph.ObjOwner
	data := glyph.InitDataGlyph()
	legacy.DetachInventoryItem_4ED0C0(bomber, glyph)
	s.ObjSetOwner(owner, glyph)
	data.SpellArg.Pos = bomber.Pos()
	data.SpellArg.Obj = nil
	glyph.NextFacingDirection = bomber.FacingDirection
	glyph.FacingDirection = bomber.FacingDirection
	glyph.NextPosition = bomber.NextPosition
	glyph.WorldPosition = bomber.WorldPosition
	triggerGlyph_537C10(glyph, update.BombCollideTarget)
	return 1
}
