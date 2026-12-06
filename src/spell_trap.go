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
	if int(update.ActiveGlyphCount) >= int(s.Balance.Float("MaxTrapCount")) {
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
		if countBombers(owner) >= int(s.Balance.Float("MaxBomberCount")) {
			s.NetInformTextMsg(playerInfo.PlayerIndex(), 0, 5)
			s.DelayedDelete(glyph)
			return 0
		}
		if !nox_xxx_checkSummonedCreaturesLimit_500D70(owner, 5) {
			s.DelayedDelete(glyph)
			return 0
		}
		pos := s.RandomReachablePointAround(50.0, castingObject.Pos())
		var bomb *server.Object
		if owner != nil {
			bomb = nox_xxx_unitDoSummonAt_5016C0(int32(s.Types.BomberID()), &pos, owner, uint8(owner.FacingDirection))
		} else {
			bomb = nox_xxx_unitDoSummonAt_5016C0(int32(s.Types.BomberID()), &pos, nil, 0)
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

func countBombers(u *server.Object) int {
	cnt := 0
	for it := u.FirstOwned(); it != nil; it = it.NextOwned() {
		if it.Class().Has(object.ClassMonster) && it.SubClass().AsMonster().Has(object.MonsterBomber) {
			cnt++
		}
	}
	return cnt
}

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
	castArg := &glyphData.SpellArg
	if explicitTarget != nil {
		glyphData.SpellArg.Obj = explicitTarget
	} else {
		searchRadius := float32(s.Balance.Float("GlyphRange"))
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

	for i := 0; i < int(glyphData.SpellsCnt); i++ {
		spellID := spell.ID(glyphData.Spells[i])
		if (!s.Spells.HasFlags(spellID, things.SpellFlagUnk1) || explicitTarget != nil) && s.SpellPrecheck4FD0E0(owner, spellID) == 0 {
			if owner.Class().Has(object.ClassPlayer) {
				level := int(s.Server.SpellPower4FE7B0(spellID, owner))
				s.Nox_xxx_spellAccept4FD400(spellID, owner, owner, glyph, castArg, level)
			} else {
				s.Nox_xxx_spellAccept4FD400(spellID, owner, owner, glyph, castArg, 2)
			}
		}
	}
	pos := glyph.Pos()
	s.SendPointFX_522FF0(netmsg.MSG_FX_BLUE_SPARKS, pos)
	s.Audio.EventPos(sound.SoundGlyphDetonate, pos, 0, 0)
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

type trapSearchArg = targetSearchArg4E6EA0[*server.Object]

func findNearestSpellTarget_4E6EA0(source *server.Object, radius float32, filter *trapSearchArg) *server.Object {
	s := noxServer
	return targetSearch4E6EA0(source, radius, filter, targetSearch4E6EA0Hooks[*server.Object]{
		eachInCircle:    s.Map.EachObjInCircle,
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

func nox_bomberDead_54A150(u *server.Object) int {
	s := noxServer
	ud := u.UpdateDataMonster()
	s.SendPointFX_522FF0(netmsg.MSG_FX_EXPLOSION, u.Pos())
	s.Audio.EventObj(sound.SoundBomberDie, u, 0, 0)

	if it := u.FirstItem(); it != nil {
		// TODO: this assumes inventory of exactly 1 item, which is a trap
		//       instead, should scan for all traps, check the type of it, etc
		idata := it.InitDataGlyph()
		owner := it.ObjOwner
		legacy.DetachInventoryItem_4ED0C0(u, it)
		s.ObjSetOwner(owner, it)
		idata.SpellArg.Obj = nil
		idata.SpellArg.Pos = u.Pos()
		it.WorldPosition = u.WorldPosition
		it.NextPosition = u.NextPosition
		it.FacingDirection = u.FacingDirection
		it.NextFacingDirection = u.FacingDirection
		triggerGlyph_537C10(it, ud.BombCollideTarget)
	} else {
		s.Nox_xxx_mapDamageUnitsAround(u.Pos(), 50.0, 30.0, 10, object.DamageExplosion, u, nil, doDamageWalls)
		legacy.Nox_xxx_mapPushUnitsAround_52E040(u.Pos(), 50.0, 30.0, 30.0, u, 0, 0)
	}
	return 1
}
