package opennox

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSpellAcceptRoot4FD400DoesNotRequireDefinitionForDefaultHole(t *testing.T) {
	s := &Server{Server: new(server.Server)}
	second := new(server.Object)
	third := new(server.Object)
	arg := new(server.SpellAcceptArg)

	if got := s.SpellAccept4FD400(spell.ID(7), second, third, nil, arg, math.MinInt32); got != 1 {
		t.Fatalf("undefined selector hole result = %d, want 1", got)
	}
}

func TestSpellAcceptRoot4FD400RestoresTrivialSuccessCallbacks(t *testing.T) {
	s := &Server{Server: new(server.Server)}
	second := new(server.Object)
	third := new(server.Object)
	arg := new(server.SpellAcceptArg)

	for _, id := range []spell.ID{6, 18, 57, 63} {
		if got := s.SpellAccept4FD400(id, second, third, nil, arg, math.MaxInt32); got != 1 {
			t.Errorf("spell %d result = %d, want 1", id, got)
		}
	}
}

func TestDurationSpellCallbacks4FD400MatchOriginalRegistration(t *testing.T) {
	shield := durationSpellCallbacks{
		create:  legacy.SpellShieldCreatePointer_52F5A0(),
		update:  legacy.SpellShieldUpdatePointer_52F650(),
		destroy: legacy.SpellShieldDestroyPointer_52F670(),
	}
	summon := durationSpellCallbacks{
		create:  legacy.SpellSummonCreatePointer_500DA0(),
		update:  legacy.SpellSummonUpdatePointer_5010D0(),
		destroy: legacy.SpellSummonDestroyPointer_5011C0(),
	}
	wall := durationSpellCallbacks{
		create:  legacy.SpellWallCreatePointer_4FFA90(),
		update:  legacy.SpellWallUpdatePointer_500070(),
		destroy: legacy.SpellWallDestroyPointer_500080(),
	}
	moonglow := durationSpellCallbacks{
		create:  legacy.SpellMoonglowCreatePointer_531A00(),
		destroy: legacy.SpellMoonglowDestroyPointer_531AF0(),
	}
	for _, test := range []struct {
		ids  []spell.ID
		want durationSpellCallbacks
	}{
		{[]spell.ID{51}, shield},
		{[]spell.ID{75, 78, 80, 99, 106, 114}, summon},
		{[]spell.ID{132}, wall},
		{[]spell.ID{54}, moonglow},
	} {
		for _, id := range test.ids {
			if got, ok := durationSpellCallbacksFor_4FD400(id); !ok || got != test.want {
				t.Errorf("spell %d: callbacks %+v, found %t, want %+v", id, got, ok, test.want)
			}
		}
	}
	for _, id := range []spell.ID{7, 79} {
		if got, ok := durationSpellCallbacksFor_4FD400(id); ok || got != (durationSpellCallbacks{}) {
			t.Errorf("selector hole %d: callbacks %+v, found %t", id, got, ok)
		}
	}
}

func TestDurationSpellRegistryUsesOriginalPhases(t *testing.T) {
	create, update, destroy := make(map[unsafe.Pointer]bool), make(map[unsafe.Pointer]bool), make(map[unsafe.Pointer]bool)
	if len(durationSpells.casts) != 67 {
		t.Fatalf("duration spell IDs = %d, want 67", len(durationSpells.casts))
	}
	for id, callbacks := range durationSpells.casts {
		if callbacks.create != nil {
			_, create[callbacks.create] = durationSpells.create.Lookup(callbacks.create)
			if !create[callbacks.create] {
				t.Errorf("spell %d lacks its original create callback", id)
			}
		}
		if callbacks.update != nil {
			_, update[callbacks.update] = durationSpells.update.Lookup(callbacks.update)
			if !update[callbacks.update] {
				t.Errorf("spell %d lacks its original update callback", id)
			}
		}
		if callbacks.destroy != nil {
			_, destroy[callbacks.destroy] = durationSpells.destroy.Lookup(callbacks.destroy)
			if !destroy[callbacks.destroy] {
				t.Errorf("spell %d lacks its original destroy callback", id)
			}
		}
	}
	if len(create) != 19 || len(update) != 21 || len(destroy) != 13 {
		t.Fatalf("duration callback identities = %d/%d/%d, want 19/21/13", len(create), len(update), len(destroy))
	}
}
