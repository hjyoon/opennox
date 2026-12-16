package server

import (
	"testing"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func TestCanSee536FB0UsesOriginalTypeLookupOrder(t *testing.T) {
	hadQuest := noxflags.HasGame(noxflags.GameModeQuest)
	noxflags.SetGame(noxflags.GameModeQuest)
	if !hadQuest {
		t.Cleanup(func() { noxflags.UnsetGame(noxflags.GameModeQuest) })
	}
	target := &Object{ObjClass: object.ClassPlayer, Buffs: 1 << ENCHANT_INVISIBLE}

	t.Run("initialize-before-blindness", func(t *testing.T) {
		s := &Server{}
		s.Types.byID = map[string]*ObjectType{"pixie": {id: "Pixie", ind: 101}}
		observer := &Object{ObjClass: object.ClassMonster, TypeInd: 102, Buffs: 1 << ENCHANT_BLINDED}
		if s.CanSee(observer, target, 0) {
			t.Fatal("blinded monster saw the target")
		}
		want := sightObjectTypeIDs_536FB0{pixie: 101}
		if got := s.Types.fast.sightTypeIDs_833EA4; got != want {
			t.Fatalf("initial sight types = %+v, want %+v", got, want)
		}
		s.Types.byID["hecubah"] = &ObjectType{id: "Hecubah", ind: 102}
		observer.Buffs = 0
		if s.CanSee(observer, target, 0) {
			t.Fatal("late Hecubah definition changed the initialized sight types")
		}
	})

	t.Run("retry-when-pixie-index-is-zero", func(t *testing.T) {
		s := &Server{}
		s.Types.byID = map[string]*ObjectType{"hecubah": {id: "Hecubah", ind: 102}}
		if got := s.Types.HecubahID(); got != 102 {
			t.Fatalf("general Hecubah index = %d, want 102", got)
		}
		observer := &Object{ObjClass: object.ClassMonster, TypeInd: 102}
		if !s.CanSee(observer, target, 0) {
			t.Fatal("Quest Hecubah did not see the invisible target")
		}
		s.Types.byID["pixie"] = &ObjectType{id: "Pixie", ind: 101}
		s.Types.byID["hecubah"] = &ObjectType{id: "Hecubah", ind: 103}
		s.Types.byID["necromancer"] = &ObjectType{id: "Necromancer", ind: 104}
		for _, kind := range []uint16{103, 104} {
			observer.TypeInd = kind
			if !s.CanSee(observer, target, 0) {
				t.Errorf("Quest observer type %d did not see the invisible target", kind)
			}
		}
		want := sightObjectTypeIDs_536FB0{pixie: 101, hecubah: 103, necromancer: 104}
		if got := s.Types.fast.sightTypeIDs_833EA4; got != want {
			t.Fatalf("reloaded sight types = %+v, want %+v", got, want)
		}
		if got := s.Types.HecubahID(); got != 102 {
			t.Errorf("general Hecubah index = %d, want 102", got)
		}
	})
}
