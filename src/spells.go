package opennox

import (
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type serverSpells struct {
	duration spellsDuration
	missiles spellMissiles
	walls    spellWall
}

func (sp *serverSpells) Init(s *Server) {
	sp.duration.Init(s)
	sp.missiles.Init(s)
}

func (sp *serverSpells) Free() {
	sp.missiles.Free()
	sp.duration.Free()
}

const phonemeLeafNativeSize = 40 + 10*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[phonemeLeafNativeSize-unsafe.Sizeof(server.PhonemeLeaf{})]

// GAME.EXE VA 0x4EFD80, PE32 file offset 0x0EFD80.
func awardAllBeastGuides_4EFD80(p *server.Player) {
	noxServer.BeastScrollAwardAll4EFD80(p, server.BeastScrollAwardAllRuntime4EFD80{
		ResetProtection: func(token uint32, value int32) {
			legacy.Nox_xxx_playerResetProtectionCRC_56F7D0(token, int(value))
		},
		AwardProtection: func(token uint32, index, level int32) {
			legacy.Nox_xxx_playerAwardSpellProtectionCRC_56FCE0(token, int(index), int(level))
		},
		ApplyProtection: func(token uint32, levels *[41]uint32, count int32) {
			legacy.Nox_xxx_playerApplyProtectionCRC_56FD50(
				token,
				unsafe.Pointer(&levels[0]),
				int(count),
			)
		},
	})
}

// GAME.EXE VA 0x4EFC80, PE32 file offset 0x0EFC80.
func awardAllSpells_4EFC80(p *server.Player) {
	noxServer.SpellAwardAll4EFC80(p, server.SpellAwardAllRuntime4EFC80{
		ResetProtection: func(token uint32, value int32) {
			legacy.Nox_xxx_playerResetProtectionCRC_56F7D0(token, int(value))
		},
		AwardProtection: func(token uint32, index, level int32) {
			legacy.Nox_xxx_playerAwardSpellProtectionCRC_56FCE0(token, int(index), int(level))
		},
		GrantSpell: func(unit *server.Object, spellID, notify, shop, override int32) {
			_ = legacy.GrantPlayerSpell_4FB550(
				unit,
				spell.ID(spellID),
				int(notify),
				int(shop),
				int(override),
			)
		},
		ApplyProtection: func(token uint32, levels *[137]uint32, count int32) {
			legacy.Nox_xxx_playerApplyProtectionCRC_56FD50(
				token,
				unsafe.Pointer(&levels[0]),
				int(count),
			)
		},
	})
}

// GAME.EXE VA 0x4EFE10, PE32 file offset 0x0EFE10.
func awardAllWarriorAbilities_4EFE10(p *server.Player) {
	noxServer.WarriorAbilityAwardAll4EFE10(p, server.WarriorAbilityAwardAllRuntime4EFE10{
		AwardProtection: func(token uint32, index, level int32) {
			legacy.Nox_xxx_playerAwardSpellProtectionCRC_56FCE0(token, int(index), int(level))
		},
	})
}

func (s *Server) spellGrantRuntime4FB550() server.SpellGrantRuntime4FB550 {
	return server.SpellGrantRuntime4FB550{
		AwardProtection: func(token uint32, spellID, level int32) {
			legacy.Nox_xxx_playerAwardSpellProtectionCRC_56FCE0(token, int(spellID), int(level))
		},
		SendLineMessage: legacy.Nox_xxx_netSendLineMessage_4D9EB0,
		ShopExit:        s.shopExitNative50F4C0,
	}
}

// SpellGrantToPlayer4FB550 supplies the root-owned legacy services to the
// native-width server model of GAME.EXE 004FB550.
func (s *Server) SpellGrantToPlayer4FB550(
	unit *server.Object,
	spellID, notify, shop, override int32,
) int32 {
	return s.Server.SpellGrantToPlayer4FB550(
		unit,
		spellID,
		notify,
		shop,
		override,
		s.spellGrantRuntime4FB550(),
	)
}

// GAME.EXE VA 0x424930, PE32 file offset 0x024930.
func spellTitle_424930(ind int) (string, bool) {
	sp := noxServer.Spells.DefByInd(spell.ID(ind))
	if sp == nil || !sp.IsValid() {
		return "", false
	}
	return sp.Title, true
}

// GAME.EXE VA 0x424A30, PE32 file offset 0x024A30.
func spellDescription_424A30(ind int) (string, bool) {
	sp := noxServer.Spells.DefByInd(spell.ID(ind))
	if sp == nil {
		return "", false
	}
	return sp.Desc, true
}

// GAME.EXE VA 0x424A90, PE32 file offset 0x024A90.
func spellIcon_424A90(ind int) unsafe.Pointer {
	sp := noxServer.Spells.DefByInd(spell.ID(ind))
	if sp == nil {
		return nil
	}
	return unsafe.Pointer(((*noxrender.Image)(sp.Icon)).C())
}

// GAME.EXE VA 0x424AB0, PE32 file offset 0x024AB0.
func spellEnabledIcon_424AB0(ind int) unsafe.Pointer {
	sp := noxServer.Spells.DefByInd(spell.ID(ind))
	if sp == nil {
		return nil
	}
	return unsafe.Pointer(((*noxrender.Image)(sp.IconEnabled)).C())
}

func serverSetAllBeastScrolls(p *Player, enable bool) {
	lvl := 0
	if enable {
		lvl = 1
	}
	legacy.Nox_xxx_playerResetProtectionCRC_56F7D0(p.ProtBeastGuides, 0)
	for i := 1; i < len(p.BeastScrollLvl); i++ {
		p.BeastScrollLvl[i] = uint32(lvl)
		legacy.Nox_xxx_playerAwardSpellProtectionCRC_56FCE0(p.ProtBeastGuides, i, lvl)
	}
	legacy.Nox_xxx_playerApplyProtectionCRC_56FD50(p.ProtBeastGuides, unsafe.Pointer(&p.BeastScrollLvl[0]), len(p.BeastScrollLvl))
}

func serverSetAllSpells(p *Player, enable bool, max int) {
	lvl := 0
	if enable {
		lvl = max
		if max <= 0 {
			lvl = 3
		}
	}
	legacy.Nox_xxx_playerResetProtectionCRC_56F7D0(p.ProtSpellLevels, 0)
	// set max level for all possible spells
	// the engine will automatically allow only ones that have WIS_USE, CON_USE or COMMON_USE set
	for i := 1; i < len(p.SpellLvl); i++ {
		p.SpellLvl[i] = uint32(lvl)
		legacy.Nox_xxx_playerAwardSpellProtectionCRC_56FCE0(p.ProtSpellLevels, i, lvl)
	}
	if !enable && noxflags.HasGame(noxflags.GameModeQuest) {
		u := p.PlayerUnit
		// grant default spells for Quest when disabling the cheat
		switch p.PlayerClass() {
		case player.Wizard:
			legacy.GrantPlayerSpell_4FB550(u, spell.SPELL_FIREBALL, 1, 1, 1)
		case player.Conjurer:
			legacy.GrantPlayerSpell_4FB550(u, spell.SPELL_CHARM, 1, 1, 1)
			legacy.GrantPlayerSpell_4FB550(u, spell.SPELL_LESSER_HEAL, 1, 1, 1)
		}
	}
	legacy.Nox_xxx_playerApplyProtectionCRC_56FD50(p.ProtSpellLevels, unsafe.Pointer(&p.SpellLvl[0]), len(p.SpellLvl))
}

func serverSetSpell(p *Player, sp spell.ID, lvl int) {
	if sp == spell.SPELL_INVALID {
		return
	}
	legacy.Nox_xxx_playerResetProtectionCRC_56F7D0(p.ProtSpellLevels, 0)
	for i := 1; i < len(p.SpellLvl); i++ {
		cur := int(p.SpellLvl[i])
		if sp == spell.ID(i) {
			p.SpellLvl[i] = uint32(lvl)
			cur = lvl
		}
		legacy.Nox_xxx_playerAwardSpellProtectionCRC_56FCE0(p.ProtSpellLevels, i, cur)
	}
	legacy.Nox_xxx_playerApplyProtectionCRC_56FD50(p.ProtSpellLevels, unsafe.Pointer(&p.SpellLvl[0]), len(p.SpellLvl))
}

func serverSetAllWarriorAbilities(p *Player, enable bool, max int) {
	if p.PlayerClass() != player.Warrior {
		return
	}
	lvl := 0
	if enable {
		lvl = max
		if max <= 0 {
			lvl = 5
		}
	}
	for i := 1; i < 6; i++ {
		p.SpellLvl[i] = uint32(lvl)
		legacy.Nox_xxx_playerAwardSpellProtectionCRC_56FCE0(p.ProtSpellLevels, i, lvl)
	}
}

// GAME.EXE VA 0x4FCB70, PE32 file offset 0x0FCB70.
func tickSpellCasting_4FCB70() {
	spellBookReact4FCB70(
		processSpellGestureQueue_4FCB80,
		noxServer.spells.duration.process4FEEF0,
	)
}

// SpellAccept4FD400 supplies the remaining root-owned cast callbacks to the
// native-width server model of GAME.EXE 004FD400. Its signed-dword result is
// deliberately not normalized to a Go bool.
func (s *Server) SpellAccept4FD400(
	spellID spell.ID,
	source, owner, castingObject *server.Object,
	arg *server.SpellAcceptArg,
	level int32,
) int32 {
	return s.Server.SpellAccept4FD400(
		spellID, source, owner, castingObject, arg, level,
		server.SpellAcceptRuntime4FD400{
			CaptureMagic: func(id spell.ID, obj *server.Object) int32 {
				if s.gameCaptureMagic4FDC10(id, obj) {
					return 1
				}
				return 0
			},
			Audio: func(id sound.ID, obj *server.Object) {
				s.Audio.EventObj(id, obj, 0, 0)
			},
			Instant:    s.spellAcceptInstant4FD400,
			Duration:   s.spellAcceptDuration4FD400,
			PlasmaTime: func() float64 { return s.Balance.Float("PlasmaSearchTime") },
		},
	)
}

// Nox_xxx_spellAccept4FD400 is the compatibility surface used by migrated Go
// callers. The legacy C export calls SpellAccept4FD400 directly so that the
// original signed-dword return value is preserved across the ABI.
func (s *Server) Nox_xxx_spellAccept4FD400(
	spellID spell.ID,
	source, owner, castingObject *server.Object,
	arg *server.SpellAcceptArg,
	level int,
) bool {
	return s.SpellAccept4FD400(spellID, source, owner, castingObject, arg, int32(level)) != 0
}

func (s *Server) spellAcceptInstant4FD400(
	spellID spell.ID,
	source, owner, castingObject *server.Object,
	arg *server.SpellAcceptArg,
	level int32,
) int32 {
	var cast func(spell.ID, *server.Object, *server.Object, *server.Object, *server.SpellAcceptArg, int) int
	switch spellID {
	case spell.SPELL_ANCHOR:
		cast = castAnchor
	case spell.SPELL_ARACHNAPHOBIA:
		cast = legacy.CastArachnaphobia_52DC80
	case spell.SPELL_BLIND:
		cast = castBlind
	case spell.SPELL_BURN:
		cast = legacy.CastBurn_52C3E0
	case spell.SPELL_CLEANSING_FLAME, spell.SPELL_CLEANSING_MANA_FLAME:
		cast = legacy.CastCleansingFlame_52D5C0
	case spell.SPELL_CONFUSE:
		cast = legacy.Nox_xxx_castConfuse_52C1E0
	case spell.SPELL_COUNTERSPELL:
		cast = castCounterspell_52BBB0
	case spell.SPELL_CURE_POISON:
		cast = castCurePoison
	case spell.SPELL_DEATH:
		cast = castDeath
	case spell.SPELL_DEATH_RAY:
		cast = castDeathRay
	case spell.SPELL_DETECT_MAGIC:
		cast = castDetectMagic
	case spell.SPELL_DETONATE_GLYPHS:
		cast = castDetonateGlyphs_537E60
	case spell.SPELL_EARTHQUAKE:
		cast = legacy.CastEarthquake_52DE40
	case spell.SPELL_FEAR:
		cast = castFear
	case spell.SPELL_FIREBALL:
		cast = s.castFireball52C790
	case spell.SPELL_FIST:
		cast = legacy.CastFist_52D3C0
	case spell.SPELL_FREEZE:
		cast = castFreeze
	case spell.SPELL_FUMBLE:
		cast = legacy.CastFumble_52C060
	case spell.SPELL_GLYPH:
		cast = castGlyph_537FA0
	case spell.SPELL_HASTE:
		cast = castHaste
	case spell.SPELL_INFRAVISION:
		cast = castInfravision
	case spell.SPELL_INVERSION:
		cast = legacy.CastInversion_52BEB0
	case spell.SPELL_INVISIBILITY:
		cast = castInvisibility
	case spell.SPELL_INVULNERABILITY:
		cast = castInvulnerability
	case spell.SPELL_LESSER_HEAL:
		cast = castLesserHeal52DD50
	case spell.SPELL_LIGHT:
		cast = castLight_52C6D0
	case spell.SPELL_LOCK:
		cast = legacy.CastLock_52CE90
	case spell.SPELL_MARK:
		cast = legacy.CastMark_52CA80
	case spell.SPELL_MARK_1, spell.SPELL_MARK_2, spell.SPELL_MARK_3, spell.SPELL_MARK_4:
		cast = legacy.CastMarkSlot_52CBD0
	case spell.SPELL_MAGIC_MISSILE:
		cast = s.spells.missiles.castSpellMissiles_540160
	case spell.SPELL_METEOR:
		cast = legacy.CastMeteor_52D9D0
	case spell.SPELL_METEOR_SHOWER:
		cast = legacy.CastMeteorShower_52D8A0
	case spell.SPELL_NULLIFY:
		cast = castNullify
	case spell.SPELL_PIXIE_SWARM:
		cast = s.castPixies540440
	case spell.SPELL_POISON:
		cast = legacy.CastPoison_52C720
	case spell.SPELL_PROTECTION_FROM_ELECTRICITY:
		cast = castProtectElectricity
	case spell.SPELL_PROTECTION_FROM_FIRE:
		cast = castProtectFire
	case spell.SPELL_PROTECTION_FROM_POISON:
		cast = castProtectPoison
	case spell.SPELL_PULL:
		cast = legacy.CastPull_52BFA0
	case spell.SPELL_PUSH:
		cast = legacy.CastPush_52C000
	case spell.SPELL_RESTORE_HEALTH, spell.SPELL_WINK:
		cast = castRestoreHealth52BF20
	case spell.SPELL_RESTORE_MANA:
		cast = castRestoreMana52BF50
	case spell.SPELL_RUN:
		cast = castRun
	case spell.SPELL_SHOCK:
		cast = legacy.Nox_xxx_useShock_52C5A0
	case spell.SPELL_SLOW:
		cast = castSlow
	case spell.SPELL_STUN:
		cast = legacy.Nox_xxx_castStun_52C2C0
	case spell.SPELL_TELEKINESIS:
		cast = legacy.CastTelekinesis_52D330
	case spell.SPELL_TOXIC_CLOUD:
		cast = legacy.CastToxicCloud_52DB60
	case spell.SPELL_TRIGGER_GLYPH:
		cast = legacy.CastTriggerGlyph_52CCD0
	case spell.SPELL_VAMPIRISM:
		cast = castVampirism
	case spell.SPELL_VILLAIN:
		cast = castVillain
	case spell.ID(6), spell.ID(18), spell.ID(57), spell.ID(63):
		// GAME.EXE 0052BBA0, 0052BF00, 0052CA70 and 0052D190 are
		// one-instruction success callbacks.
		return 1
	default:
		// The decoded selector never routes another ID here. Keep the
		// original default-success behavior if the table is extended.
		return 1
	}
	return int32(cast(spellID, source, owner, castingObject, arg, int(level)))
}

func spellAcceptBool4FD400(ok bool) int32 {
	if ok {
		return 1
	}
	return 0
}

type durationSpellCallbacks struct {
	create  unsafe.Pointer
	update  unsafe.Pointer
	destroy unsafe.Pointer
}

// durationSpellCallbacksFor_4FD400 resolves the callback arguments selected
// by GAME.EXE 004FD400 (PE32 0x0FD400). Resolve identities at cast time.
func durationSpellCallbacksFor_4FD400(spellID spell.ID) (durationSpellCallbacks, bool) {
	var callbacks durationSpellCallbacks
	switch spellID {
	case spell.SPELL_BLINK:
		callbacks.create, callbacks.update =
			legacy.SpellBlinkCreatePointer_530310(),
			legacy.SpellBlinkUpdatePointer_530380()
	case spell.SPELL_CHANNEL_LIFE:
		callbacks.update = legacy.SpellChannelLifeUpdatePointer_52F460()
	case spell.SPELL_CHARM:
		callbacks.create, callbacks.update, callbacks.destroy =
			legacy.SpellCharmCreatePointer_5011F0(),
			legacy.SpellCharmUpdatePointer_5013E0(),
			legacy.SpellCharmDestroyPointer_501690()
	case spell.SPELL_TURN_UNDEAD:
		callbacks.create, callbacks.update, callbacks.destroy =
			legacy.SpellTurnUndeadCreatePointer_531310(),
			legacy.SpellTurnUndeadUpdatePointer_531410(),
			legacy.SpellTurnUndeadDestroyPointer_531420()
	case spell.SPELL_DRAIN_MANA:
		callbacks.update = legacy.SpellDrainManaUpdatePointer_52E210()
	case spell.SPELL_LIGHTNING:
		callbacks.create, callbacks.update, callbacks.destroy =
			legacy.SpellLightningCreatePointer_52E820(),
			legacy.SpellLightningUpdatePointer_52E850(),
			legacy.SpellLightningDestroyPointer_52ED30()
	case spell.SPELL_FIREWALK:
		callbacks.update = legacy.SpellFirewalkUpdatePointer_52ED40()
	case spell.SPELL_FORCE_OF_NATURE:
		callbacks.create, callbacks.update, callbacks.destroy =
			legacy.SpellForceOfNatureCreatePointer_52EF30(),
			legacy.SpellForceOfNatureUpdatePointer_52EFD0(),
			legacy.SpellForceOfNatureDestroyPointer_52F1D0()
	case spell.SPELL_GREATER_HEAL:
		callbacks.create, callbacks.update =
			legacy.SpellGreaterHealCreatePointer_52F220(),
			legacy.SpellGreaterHealUpdatePointer_52F2E0()
	case spell.SPELL_CHAIN_LIGHTNING:
		callbacks.create, callbacks.update, callbacks.destroy =
			legacy.SpellChainLightningCreatePointer_52F820(),
			legacy.SpellChainLightningUpdatePointer_52F8A0(),
			legacy.SpellChainLightningDestroyPointer_530100()
	case spell.SPELL_SHIELD:
		callbacks.create, callbacks.update, callbacks.destroy =
			legacy.SpellShieldCreatePointer_52F5A0(),
			legacy.SpellShieldUpdatePointer_52F650(),
			legacy.SpellShieldDestroyPointer_52F670()
	case spell.SPELL_MOONGLOW:
		callbacks.create, callbacks.destroy = legacy.SpellMoonglowCreatePointer_531A00(), legacy.SpellMoonglowDestroyPointer_531AF0()
	case spell.SPELL_MANA_BOMB:
		callbacks.create, callbacks.update, callbacks.destroy =
			legacy.SpellManaBombCreatePointer_530F90(),
			legacy.SpellManaBombUpdatePointer_5310C0(),
			legacy.SpellManaBombDestroyPointer_531290()
	case spell.SPELL_PLASMA:
		callbacks.create, callbacks.update, callbacks.destroy =
			legacy.SpellPlasmaCreatePointer_531580(),
			legacy.SpellPlasmaUpdatePointer_531600(),
			legacy.SpellPlasmaDestroyPointer_5319E0()
	case spell.SPELL_OVAL_SHIELD:
		callbacks.create, callbacks.update, callbacks.destroy =
			legacy.SpellOvalShieldCreatePointer_531490(),
			legacy.SpellOvalShieldUpdatePointer_5314F0(),
			legacy.SpellOvalShieldDestroyPointer_531560()
	case spell.SPELL_SUMMON_BAT,
		spell.SPELL_SUMMON_BLACK_BEAR,
		spell.SPELL_SUMMON_BEAR,
		spell.SPELL_SUMMON_BEHOLDER,
		spell.SPELL_SUMMON_CARNIVOROUS_PLANT,
		spell.SPELL_SUMMON_ALBINO_SPIDER,
		spell.SPELL_SUMMON_SMALL_ALBINO_SPIDER,
		spell.SPELL_SUMMON_EVIL_CHERUB,
		spell.SPELL_SUMMON_EMBER_DEMON,
		spell.SPELL_SUMMON_GHOST,
		spell.SPELL_SUMMON_GIANT_LEECH,
		spell.SPELL_SUMMON_IMP,
		spell.SPELL_SUMMON_MECHANICAL_FLYER,
		spell.SPELL_SUMMON_MECHANICAL_GOLEM,
		spell.SPELL_SUMMON_MIMIC,
		spell.SPELL_SUMMON_OGRE,
		spell.SPELL_SUMMON_OGRE_BRUTE,
		spell.SPELL_SUMMON_OGRE_WARLORD,
		spell.SPELL_SUMMON_SCORPION,
		spell.SPELL_SUMMON_SHADE,
		spell.SPELL_SUMMON_SKELETON,
		spell.SPELL_SUMMON_SKELETON_LORD,
		spell.SPELL_SUMMON_SPIDER,
		spell.SPELL_SUMMON_SMALL_SPIDER,
		spell.SPELL_SUMMON_SPITTING_SPIDER,
		spell.SPELL_SUMMON_STONE_GOLEM,
		spell.SPELL_SUMMON_TROLL,
		spell.SPELL_SUMMON_URCHIN,
		spell.SPELL_SUMMON_WASP,
		spell.SPELL_SUMMON_WILLOWISP,
		spell.SPELL_SUMMON_WOLF,
		spell.SPELL_SUMMON_BLACK_WOLF,
		spell.SPELL_SUMMON_WHITE_WOLF,
		spell.SPELL_SUMMON_ZOMBIE,
		spell.SPELL_SUMMON_VILE_ZOMBIE,
		spell.SPELL_SUMMON_DEMON,
		spell.SPELL_SUMMON_LICH,
		spell.SPELL_SUMMON_DRYAD,
		spell.SPELL_SUMMON_URCHIN_SHAMAN:
		callbacks.create, callbacks.update, callbacks.destroy =
			legacy.SpellSummonCreatePointer_500DA0(),
			legacy.SpellSummonUpdatePointer_5010D0(),
			legacy.SpellSummonDestroyPointer_5011C0()
	case spell.SPELL_SWAP:
		callbacks.create, callbacks.update =
			legacy.SpellSwapCreatePointer_530CA0(),
			legacy.SpellSwapUpdatePointer_530D30()
	case spell.SPELL_TAG:
		callbacks.create, callbacks.update, callbacks.destroy =
			legacy.SpellTagCreatePointer_530160(),
			legacy.SpellTagUpdatePointer_530250(),
			legacy.SpellTagDestroyPointer_530270()
	case spell.SPELL_TELEPORT_OTHER_TO_MARK_1, spell.SPELL_TELEPORT_OTHER_TO_MARK_2, spell.SPELL_TELEPORT_OTHER_TO_MARK_3, spell.SPELL_TELEPORT_OTHER_TO_MARK_4,
		spell.SPELL_TELEPORT_TO_MARK_1, spell.SPELL_TELEPORT_TO_MARK_2, spell.SPELL_TELEPORT_TO_MARK_3, spell.SPELL_TELEPORT_TO_MARK_4:
		callbacks.create, callbacks.update =
			legacy.SpellTeleportToMarkCreatePointer_5305D0(),
			legacy.SpellTeleportToMarkUpdatePointer_530650()
	case spell.SPELL_TELEPORT_POP:
		callbacks.create, callbacks.update =
			legacy.SpellTeleportPopCreatePointer_530820(),
			legacy.SpellTeleportPopUpdatePointer_530880()
	case spell.SPELL_TELEPORT_TO_TARGET:
		callbacks.create, callbacks.update =
			legacy.SpellTeleportToTargetCreatePointer_530A30(),
			legacy.SpellTeleportToTargetUpdatePointer_530B70()
	case spell.SPELL_WALL:
		callbacks.create, callbacks.update, callbacks.destroy =
			legacy.SpellWallCreatePointer_4FFA90(),
			legacy.SpellWallUpdatePointer_500070(),
			legacy.SpellWallDestroyPointer_500080()
	default:
		return durationSpellCallbacks{}, false
	}
	return callbacks, true
}

func (s *Server) spellAcceptDuration4FD400(
	spellID spell.ID,
	source, owner, castingObject *server.Object,
	arg *server.SpellAcceptArg,
	castLevel int32,
	timeout uint32,
) int32 {
	callbacks, ok := durationSpellCallbacksFor_4FD400(spellID)
	if !ok {
		return 1
	}
	return spellAcceptBool4FD400(s.spells.duration.New(
		spellID, source, owner, castingObject, arg, int(castLevel),
		callbacks.create, callbacks.update, callbacks.destroy, timeout,
	))
}

// GAME.EXE VA 0x4FDD20, PE32 file offset 0x0FDD20.
func castUserSpell_4FDD20(spellID int32, caster *server.Object, arg *server.SpellAcceptArg) int32 {
	return noxServer.CastSpellByUser4FDD20(spell.ID(spellID), caster, arg)
}

// CastSpellByUser4FDD20 supplies the remaining root-owned callbacks to the
// native-width server model of GAME.EXE 004FDD20. Power and acceptance results
// are narrowed to and returned as the original signed dwords, respectively.
func (s *Server) CastSpellByUser4FDD20(
	spellID spell.ID,
	caster *server.Object,
	arg *server.SpellAcceptArg,
) int32 {
	return s.Server.CastSpellByUser4FDD20(spellID, caster, arg, server.CastSpellByUserRuntime4FDD20{
		SpellGetPower: func(id spell.ID, obj *server.Object) int32 {
			return s.Server.SpellPower4FE7B0(id, obj)
		},
		DisableEnchant: func(obj *server.Object, enchant server.EnchantID) {
			asObjectS(obj).DisableEnchant(enchant)
		},
		CancelDuration: func(id spell.ID, obj *server.Object) {
			s.Spells.Dur.CancelFor(id, obj)
		},
		CreateProjectile: func(source, target *server.Object, id spell.ID) {
			s.CreateSpellProjectile4FDDA0(source, target, id)
		},
		SpellAccept: s.SpellAccept4FD400,
	})
}

// CreateSpellProjectile4FDDA0 supplies the remaining root-owned callbacks to
// the native-width server model of GAME.EXE 004FDDA0.
func (s *Server) CreateSpellProjectile4FDDA0(
	source, target *server.Object,
	spellID spell.ID,
) *server.Object {
	return s.Server.CreateSpellProjectile4FDDA0(
		source, target, spellID,
		server.CreateSpellProjectileRuntime4FDDA0{
			SpellGetPower: func(id spell.ID, object *server.Object) int32 {
				return s.Server.SpellPower4FE7B0(id, object)
			},
			CreateAt: func(object, owner *server.Object, position types.Pointf, _ int32) {
				s.CreateObjectAt(object, owner, position)
			},
			ApplyEnchant: func(object *server.Object, enchant server.EnchantID, duration int16, power uint8) {
				legacy.Nox_xxx_buffApplyTo_4FF380(object, enchant, int(duration), int(power))
			},
		},
	)
}

// CollisionEnchant4FDF90 supplies the remaining root-owned enchant removal
// callback to the native-width server model of GAME.EXE 004FDF90.
func (s *Server) CollisionEnchant4FDF90(source, target *server.Object) {
	s.Server.CollisionEnchant4FDF90(source, target, server.CollisionEnchantRuntime4FDF90{
		DisableEnchant: func(obj *server.Object, enchant server.EnchantID) {
			asObjectS(obj).DisableEnchant(enchant)
		},
	})
}

// RandomSpell4FE060 routes the exact fixed-width GAME.EXE 004FE060 ABI to
// the native server spell registry and logic RNG.
func (s *Server) RandomSpell4FE060(firstMask, secondMask uint32) int32 {
	return s.Server.RandomSpell4FE060(firstMask, secondMask)
}

// castSpellAtLevel is the compatibility route for script APIs that explicitly
// supply a level. GAME.EXE 004FDD20 itself never accepts such an argument and
// is exposed separately through CastSpellByUser4FDD20 above.
func (s *Server) castSpellAtLevel(spellID spell.ID, level int, caster *server.Object, arg *server.SpellAcceptArg) bool {
	if s.Spells.HasFlags(spellID, things.SpellOffensive) {
		asObjectS(caster).DisableEnchant(server.ENCHANT_INVISIBLE)
		asObjectS(caster).DisableEnchant(server.ENCHANT_INVULNERABLE)
		s.Spells.Dur.CancelFor(spell.SPELL_OVAL_SHIELD, caster)
	}
	if !s.Spells.HasFlags(spellID, things.SpellTargeted) || caster == arg.Obj {
		return s.Nox_xxx_spellAccept4FD400(spellID, caster, caster, caster, arg, level)
	}
	s.CreateSpellProjectile4FDDA0(caster, arg.Obj, spellID)
	return true
}

func (s *Server) castSpellBy(spellID spell.ID, level int, caster *server.Object, target server.Obj, targetPos types.Pointf) bool {
	arg, freeArg := alloc.New(server.SpellAcceptArg{})
	defer freeArg()
	arg.Obj = server.ToObject(target)
	arg.Pos = targetPos
	return s.castSpellByUserAtLevel(spellID, level, caster, arg)
}

func (s *Server) castSpellByUserAtLevel(spellID spell.ID, level int, caster *server.Object, arg *server.SpellAcceptArg) bool {
	if level < 0 {
		level = int(s.Server.SpellPower4FE7B0(spellID, caster))
	}
	return s.castSpellAtLevel(spellID, level, caster, arg)
}
