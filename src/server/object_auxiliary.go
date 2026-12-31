package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
)

// Independent GAME.EXE entries. No registration or automatic dispatch is known.
func (s *Server) queueMimicMorphIntoChest_534870(unit *Object) *AIStackItem {
	return s.queueMimicMorph(unit, ai.ACTION_MORPH_INTO_CHEST)
}

func (s *Server) queueMimicMorphBackToSelf_5348A0(unit *Object) *AIStackItem {
	return s.queueMimicMorph(unit, ai.ACTION_MORPH_BACK_TO_SELF)
}

func (s *Server) queueMimicMorph(unit *Object, action ai.ActionType) *AIStackItem {
	if !s.IsMimic(unit) {
		return nil
	}
	unit.MonsterPushActionImpl(ai.DEPENDENCY_UNINTERRUPTABLE, "go", 0)
	return unit.MonsterPushActionImpl(action, "go", 0)
}

// GAME.EXE calls 00501AF0 even for zero volume. The product wraps at
// 32 bits before the signed division by 100.
func (s *serverAudio) scaleSoundAudibilityByBaseVolume_501BB0(id sound.ID, from, to types.Pointf, audibility func(sound.ID, types.Pointf, types.Pointf) int) int32 {
	level := int32(audibility(id, from, to))
	return int32(s.bySound[id].BaseVolumePercent) * level / 100
}

type intermittentDrift struct {
	countdown byte // PE32 update +0
	waiting   byte // +1
	bursts    byte // +2
}

func updateObjectIntermittentRandomDrift_53AE00(unit *Object, state *intermittentDrift, random func(int, int) int) {
	switch state.waiting {
	case 0:
		index := int32(int16(unit.FacingDirection)) * 2
		unit.MovementForce.X = 4 * directionVectorComponent_5B6658(index)
		unit.MovementForce.Y = 4 * directionVectorComponent_5B6658(index+1)
		state.countdown--
		if state.countdown != 0 {
			return
		}
		state.bursts++
		if state.bursts == 4 {
			state.bursts, state.waiting = 0, 1
			state.countdown = byte(random(5, 60))
		} else {
			state.countdown = 2
		}
	case 1:
		state.countdown--
		if state.countdown == 0 {
			unit.NextFacingDirection = Dir16(random(0, 255))
			*state = intermittentDrift{countdown: 2}
		}
	}
}

func (session *TradeSession) findTradeOfferObjectByNetCode_5100A0(code uint32) *Object {
	if node := tradeP2PFindOffer50FFE0(session.ShopItems, code); node != nil {
		return node.Item
	}
	return nil
}

func (obj *Object) clearUpdateCallbackForDisabledObject_53E2B0() {
	if !obj.ObjFlags.Has(object.FlagEnabled) {
		obj.Update = nil
		obj.ObjFlags |= object.FlagNoCollide
	}
}

func spawnBreakingPowderBarrelOnDeath_54DF40(source *Object, runtime CreateSpawnObjectDeathRuntime54E010) {
	if barrel := runtime.NewObjectByTypeID("BlackPowderBarrelBreaking"); barrel != nil {
		runtime.CreateAt(barrel, source.Pos())
	}
	runtime.Audio(uint32(sound.SoundPowderBarrelExplode), source)
	runtime.DelayedDelete(source)
}

type flameDeathRuntime struct {
	CreateSpawnObjectDeathRuntime54E010
	random   func(int, int) int
	tickRate func() uint32
	setDecay func(*Object, uint32)
	damage   func(*types.Pointf, float32, float32, int32, object.DamageType, *Object, *Object)
}

func spawnSmallFlameOnDeath_54E0D0(source *Object, runtime flameDeathRuntime) {
	if flame := runtime.NewObjectByTypeID("SmallFlame"); flame != nil {
		runtime.CreateAt(flame, source.Pos())
		seconds := runtime.random(45, 75)
		runtime.setDecay(flame, uint32(seconds)*runtime.tickRate())
	}
	runtime.damage(&source.WorldPosition, 30, 30, 1, object.DamageFlame, source, nil)
	runtime.Audio(uint32(sound.SoundBlackPowderBurn), source)
	runtime.DelayedDelete(source)
}
