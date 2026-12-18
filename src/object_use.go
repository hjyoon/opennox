package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	mushroomCleanMessage53ECE0   = "Use.c:MushroomClean"
	mushroomConfuseMessage53ECE0 = "Use.c:MushroomConfuse"
)

type mushroomUseHooks53ECE0[O, I comparable] struct {
	loadPoison      func(O) uint8
	removePoison    func(O)
	priorityMessage func(O, string)
	cureAudio       func(O)
	applyConfusion  func(O)
	delayedDelete   func(I)
}

// useMushroom53ECE0 preserves GAME.EXE 0053ECE0 independently of the native
// object layout. A mushroom clears existing poison, always applies confusion,
// and is consumed in either case.
func useMushroom53ECE0[O, I comparable](owner O, item I, hooks mushroomUseHooks53ECE0[O, I]) bool {
	if hooks.loadPoison(owner) != 0 {
		hooks.removePoison(owner)
		hooks.priorityMessage(owner, mushroomCleanMessage53ECE0)
		hooks.cureAudio(owner)
	} else {
		hooks.priorityMessage(owner, mushroomConfuseMessage53ECE0)
	}
	hooks.applyConfusion(owner)
	hooks.delayedDelete(item)
	return true
}

type curePoisonPotionHooks53EF70[O comparable] struct {
	loadPoison   func(O) uint8
	removePoison func(O)
	cureAudio    func(O)
}

// tryUseCurePoisonPotion53EF70 is the antidote branch of GAME.EXE 0053EF70.
// It deliberately leaves an unpoisoned player's potion untouched so it can be
// used later, matching the original item's consumption rules.
func tryUseCurePoisonPotion53EF70[O comparable](
	owner O,
	isCurePoisonPotion, isPlayer bool,
	hooks curePoisonPotionHooks53EF70[O],
) bool {
	if !isCurePoisonPotion || !isPlayer || hooks.loadPoison(owner) == 0 {
		return false
	}
	hooks.removePoison(owner)
	hooks.cureAudio(owner)
	return true
}

// GAME.EXE VA 0x53EE10, PE32 file offset 0x13EE10.
func consumeFood_53EE10(user, item *server.Object) bool {
	s := noxServer
	if !item.Class().Has(object.ClassFood) {
		return true
	}
	if item.SubClass().AsFood().Has(object.FoodPotion) {
		return true
	}
	health := user.HealthData
	if health == nil || health.Cur >= health.Max {
		return true
	}
	use := item.UseDataConsume()
	if use == nil {
		return true
	}
	legacy.AdjustUnitHP_4EE460(user, int(use.Value))

	cue := sound.SoundMonsterEatFood
	if user.Class().Has(object.ClassPlayer) {
		female := user.UpdateDataPlayer().Player.Info().IsFemale()
		cue = playerFoodSound_53EE7B(item.SubClass().AsFood(), female)
	}
	if cue != 0 {
		s.Audio.EventObj(cue, user, 0, 0)
	}
	s.DelayedDelete(item)
	return true
}

// GAME.EXE 0053EE7B and 0053EEAB use the same subtype priority for both voices.
func playerFoodSound_53EE7B(subclass object.FoodClass, female bool) sound.ID {
	var maleCue, femaleCue sound.ID
	switch {
	case subclass.Has(object.FoodSimple):
		maleCue, femaleCue = sound.SoundHumanMaleEatFood, sound.SoundHumanFemaleEatFood
	case subclass.Has(object.FoodApple):
		maleCue, femaleCue = sound.SoundHumanMaleEatApple, sound.SoundHumanFemaleEatApple
	case subclass.Has(object.FoodJug):
		maleCue, femaleCue = sound.SoundHumanMaleDrinkJug, sound.SoundHumanFemaleDrinkJug
	default:
		return 0
	}
	if female {
		return femaleCue
	}
	return maleCue
}

// GAME.EXE VA 0x53ECE0, PE32 file offset 0x13ECE0.
func useMushroom_53ECE0(user, item *server.Object) bool {
	s := noxServer
	return useMushroom53ECE0(user, item, mushroomUseHooks53ECE0[*server.Object, *server.Object]{
		loadPoison: func(owner *server.Object) uint8 {
			return owner.PoisonLevel
		},
		removePoison: func(owner *server.Object) {
			legacy.Nox_xxx_removePoison_4EE9D0(owner)
		},
		priorityMessage: func(owner *server.Object, message string) {
			s.NetPriMsgToPlayer(owner, strman.ID(message), 0)
		},
		cureAudio: func(owner *server.Object) {
			aud := s.Spells.DefByInd(spell.SPELL_CURE_POISON).GetOnSound()
			s.Audio.EventObj(aud, owner, 0, 0)
		},
		applyConfusion: func(owner *server.Object) {
			legacy.Nox_xxx_buffApplyTo_4FF380(owner, server.ENCHANT_CONFUSED, int(s.SecToFrames(10)), 5)
		},
		delayedDelete: s.DelayedDelete,
	})
}

// GAME.EXE VA 0x53EF00, PE32 file offset 0x13EF00.
func drinkConfusingCider_53EF00(user, item *server.Object) bool {
	s := noxServer
	if user == nil || item == nil || user.HealthData == nil {
		return true
	}
	legacy.Nox_xxx_buffApplyTo_4FF380(user, server.ENCHANT_CONFUSED, int(s.SecToFrames(5)), 4)
	s.NetPriMsgToPlayer(user, "Use.c:CiderConfuse", 0)
	ok := consumeFood_53EE10(user, item)
	// 0053EF4D also consumes cider at full health. DelayedDelete ignores a
	// second request when eating already queued the item for deletion.
	if ok {
		s.DelayedDelete(item)
	}
	return ok
}

// GAME.EXE VA 0x53ED60, PE32 file offset 0x13ED60.
func useEnchantItem_53ED60(user, item *server.Object) bool {
	s := noxServer
	if use := item.UseDataEnchant(); use != nil {
		ench := server.EnchantID(use.Enchant)
		dur := int(use.Dur)
		legacy.Nox_xxx_buffApplyTo_4FF380(user, ench, dur, 5)
	}
	s.DelayedDelete(item)
	return true
}

// GAME.EXE VA 0x53ED90, PE32 file offset 0x13ED90.
func useSpellCastingItem_53ED90(user, item *server.Object) bool {
	s := noxServer
	if use := item.UseDataCast(); use != nil {
		var pos types.Pointf
		if user.Class().Has(object.ClassPlayer) {
			pos = server.CursorPositionTowardZero(user.UpdateDataPlayer().Player.CursorVec)
		} else {
			pos = user.WorldPosition
		}
		s.Nox_xxx_spellAccept4FD400(spell.ID(use.Spell), item, item, item, &server.SpellAcceptArg{
			Obj: user, Pos: pos,
		}, 4)
	}
	s.DelayedDelete(item)
	return true
}

// GAME.EXE 0053F008 and 0053F092 spill the scaled amount as binary32
// before converting it to a signed DWORD in 00419A70.
func scalePotionUseAmount_53F008(amount int32, multiplier float32) int32 {
	scaled := legacycrt.Mul53TowardZero(float64(amount), float64(multiplier))
	return server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(scaled))
}

// GAME.EXE VA 0x53EF70, PE32 file offset 0x13EF70.
func drinkPotion_53EF70(user, potion *server.Object) bool {
	s := noxServer
	if user.Class().Has(object.ClassPlayer) && user.Flags().Has(object.FlagDead) {
		return false
	}
	consumed := false
	use := potion.UseDataPotion()
	// 0053EF87 reads the amount once. Health conversion updates that value
	// for the mana calculation, and the shield cast uses the last amount.
	var amount int32
	if use != nil {
		amount = use.Value
	}
	if use != nil && potion.SubClass().AsFood().Has(object.FoodHealthPotion) && user.HealthData != nil && user.HealthData.Cur < user.HealthData.Max {
		if user.Class().Has(object.ClassPlayer) {
			ud := user.UpdateDataPlayer()
			if mult := s.Players.ClassStatsMult(ud.Player.PlayerClass()); mult != nil {
				amount = scalePotionUseAmount_53F008(amount, mult.Health)
			}
		}
		legacy.AdjustUnitHP_4EE460(user, int(amount))
		s.Audio.EventObj(sound.SoundRestoreHealth, user, 0, 0)
		consumed = true
	}
	if use != nil && potion.SubClass().AsFood().Has(object.FoodManaPotion) && user.Class().Has(object.ClassPlayer) {
		ud := user.UpdateDataPlayer()
		if ud.ManaCur < ud.ManaMax {
			if mult := s.Players.ClassStatsMult(ud.Player.PlayerClass()); mult != nil {
				amount = scalePotionUseAmount_53F008(amount, mult.Mana)
			}
			legacy.Nox_xxx_playerManaAdd_4EEB80(user, int(amount))
			s.Audio.EventObj(sound.SoundRestoreMana, user, 0, 0)
			consumed = true
		}
	}
	if tryUseCurePoisonPotion53EF70(
		user,
		potion.SubClass().AsFood().Has(object.FoodCurePoisonPotion),
		user.Class().Has(object.ClassPlayer),
		curePoisonPotionHooks53EF70[*server.Object]{
			loadPoison: func(owner *server.Object) uint8 {
				return owner.PoisonLevel
			},
			removePoison: func(owner *server.Object) {
				legacy.Nox_xxx_removePoison_4EE9D0(owner)
			},
			cureAudio: func(owner *server.Object) {
				aud := s.Spells.DefByInd(spell.SPELL_CURE_POISON).GetOnSound()
				s.Audio.EventObj(aud, owner, 0, 0)
			},
		},
	) {
		consumed = true
	}
	// GAME.EXE 0053F0FC–0053F26A rereads the item for each effect. Shield
	// casts before fire protection and the remaining enchants.
	for _, effect := range []struct {
		subclass object.FoodClass
		enchant  server.EnchantID
	}{
		{object.FoodHastePotion, server.ENCHANT_HASTED},
		{object.FoodInvisibilityPotion, server.ENCHANT_INVISIBLE},
		{subclass: object.FoodShieldPotion},
		{object.FoodFireProtectPotion, server.ENCHANT_PROTECT_FROM_FIRE},
		{object.FoodShockProtectPotion, server.ENCHANT_PROTECT_FROM_ELECTRICITY},
		{object.FoodPoisonProtectPotion, server.ENCHANT_PROTECT_FROM_POISON},
		{object.FoodInvulnerabilityPotion, server.ENCHANT_INVULNERABLE},
		{object.FoodInfravisionPotion, server.ENCHANT_INFRAVISION},
		{object.FoodVampirismPotion, server.ENCHANT_VAMPIRISM},
	} {
		if !potion.SubClass().AsFood().Has(effect.subclass) {
			continue
		}
		if effect.subclass == object.FoodShieldPotion {
			if use == nil {
				continue
			}
			s.Nox_xxx_spellAccept4FD400(spell.SPELL_SHIELD, user, user, user, &server.SpellAcceptArg{
				Obj: user,
				Pos: user.WorldPosition,
			}, int(amount))
		} else {
			legacy.Nox_xxx_buffApplyTo_4FF380(user, effect.enchant, int(s.SecToFrames(120)), 3)
		}
		consumed = true
	}
	if consumed {
		s.DelayedDelete(potion)
	}
	return true
}
