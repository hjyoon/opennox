package opennox

import (
	"image"
	"testing"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicWideScreenRequiresSelectorOne(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	handType := &cinemaCachedObjectTypes_81B14C().telekinesisHand
	oldHandType, oldClient := *handType, noxClient
	t.Cleanup(func() {
		*handType, noxClient = oldHandType, oldClient
		world.Objs.List = nil
	})
	const typeIndex = 19
	*handType = typeIndex
	hand := server.Object{TypeInd: typeIndex, ObjFlags: object.FlagNoCollide | object.FlagEnabled}
	world.Objs.List = &hand
	renderer := new(noxrender.NoxRender)
	renderer.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 16, 480)))
	noxClient = &Client{r: &NoxRender{NoxRender: renderer}}
	// Fill the renderer so the test exercises the world branch even when
	// the fade allocator cannot schedule another transition.
	for i := 0; i < 4; i++ {
		renderer.FadeOutCinema(.16, 30, nil)
	}

	runClassicMapTargetBuiltin(t, world, "Cinema", "", asm.BuiltinWideScreen, 0, 2)
	if hand.ObjFlags != object.FlagEnabled {
		t.Fatalf("WideScreen(2) left hand flags %#x", uint32(hand.ObjFlags))
	}
}

func TestCinemaCleanupSeparatesOwnedEffectsFromPixieMissiles(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	types := &cinemaObjectTypes{telekinesisHand: 32, ownedEffects: [6]uint32{33, 34, 35, 36, 37, 38}, retainedPixie: 39}
	// The object order and type indices are the inputs to the PE32 cleanup at
	// 00515294. A Pixie in the world list is outside the six owned effects.
	owner := &server.Object{}
	largeFist := &server.Object{TypeInd: 38, ObjOwner: owner}
	unownedCloud := &server.Object{TypeInd: 33}
	hand := &server.Object{TypeInd: 32, ObjFlags: object.FlagEnabled}
	worldPixie := &server.Object{TypeInd: 39, ObjOwner: owner}
	meteor := &server.Object{TypeInd: 35, ObjOwner: owner}
	ordinaryUnit := &server.Object{TypeInd: 51}
	largeFist.ObjNext, unownedCloud.ObjNext, hand.ObjNext = unownedCloud, hand, worldPixie
	worldPixie.ObjNext, meteor.ObjNext = meteor, ordinaryUnit
	world.Objs.List = largeFist

	arrow := &server.Object{TypeInd: 52}
	pixieMissile := &server.Object{TypeInd: 39}
	otherArrow := &server.Object{TypeInd: 53}
	arrow.ObjNext, pixieMissile.ObjNext = pixieMissile, otherArrow
	world.Objs.MissileList = arrow

	manaBomb := &server.DurSpell{Spell: uint32(spell.SPELL_MANA_BOMB), Caster: hand}
	haste := &server.DurSpell{Spell: uint32(spell.SPELL_HASTE), Caster: hand}
	lightning := &server.DurSpell{Spell: uint32(spell.SPELL_LIGHTNING), Caster: worldPixie}
	manaBomb.Next, haste.Next = haste, lightning
	world.Spells.Dur.ListHead_753954 = manaBomb

	t.Cleanup(func() {
		world.Objs.List, world.Objs.MissileList, world.Objs.PendingDeletionList = nil, nil, nil
		world.Spells.Dur.ListHead_753954 = nil
	})
	world.removeCinemaEffects_515294(types)

	pending := world.Objs.PendingDeletionList
	for _, want := range []*server.Object{meteor, largeFist, otherArrow, arrow} {
		if pending != want || !want.ObjFlags.Has(object.FlagDestroyed) {
			t.Fatalf("pending deletion = %p, want destroyed object %p of type %d", pending, want, want.TypeInd)
		}
		pending = pending.NextPendingDeletion
	}
	if pending != nil {
		t.Fatal("unexpected additional object in the deletion queue")
	}
	if hand.ObjFlags != object.FlagEnabled|object.FlagNoCollide {
		t.Errorf("hand flags = %#x, want enabled with NoCollide", uint32(hand.ObjFlags))
	}
	if manaBomb.StateFlags != server.DurationSpellPendingRemoval || lightning.StateFlags != server.DurationSpellPendingRemoval || haste.StateFlags != 0 {
		t.Errorf("duration flags for Mana Bomb, Lightning and Haste = %#x/%#x/%#x",
			manaBomb.StateFlags, lightning.StateFlags, haste.StateFlags)
	}
}
