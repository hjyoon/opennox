package server

import (
	"slices"
	"testing"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestSpellGestureRegistration_424460(t *testing.T) {
	s := &Server{sm: strman.New()}
	s.Spells.init(s)
	root := s.Spells.PhonemeTree()
	t.Cleanup(func() {
		if leaf := root.Children[spell.PhonIN]; leaf != nil {
			alloc.Free(leaf)
		}
		alloc.Free(root)
	})

	backing := []spell.Phoneme{spell.PhonIN, spell.PhonDO}
	for _, test := range []struct {
		id       spell.ID
		gestures []spell.Phoneme
		rootID   spell.ID
	}{
		{spell.SPELL_ANCHOR, nil, spell.SPELL_ANCHOR},
		{spell.SPELL_MAGIC_MISSILE, backing[:1], spell.SPELL_ANCHOR},
		{spell.SPELL_FIREBALL, []spell.Phoneme{}, spell.SPELL_FIREBALL},
	} {
		definition := things.Spell{ID: test.id.String(), Phonemes: test.gestures}
		if err := s.Spells.createSpellFrom(&definition, nil, sound.ByLegacyName_40AF50); err != nil {
			t.Fatal(err)
		}
		if got := spell.ID(root.SpellID); got != test.rootID {
			t.Errorf("root after %s = %s, want %s", test.id, got, test.rootID)
		}
		loaded := s.Spells.DefByInd(test.id)
		want := append(slices.Clone(test.gestures), spell.PhonEnd)
		if !slices.Equal(loaded.Def.Phonemes, want) {
			t.Errorf("%s gestures = %v, want %v", test.id, loaded.Def.Phonemes, want)
		}
		if got := s.Spells.Phoneme(test.id, len(test.gestures)); got != spell.PhonEnd {
			t.Errorf("%s termination phoneme = %v, want %v", test.id, got, spell.PhonEnd)
		}
	}
	if leaf := root.Next(spell.PhonIN); leaf == nil || leaf.SpellID != int32(spell.SPELL_MAGIC_MISSILE) {
		t.Fatalf("empty gesture replaced a nonempty leaf: %+v", leaf)
	}
	if got := backing[1]; got != spell.PhonDO {
		t.Errorf("terminator overwrote the next input byte: %v", got)
	}
	backing[0] = spell.PhonKA
	if got := s.Spells.Phoneme(spell.SPELL_MAGIC_MISSILE, 0); got != spell.PhonIN {
		t.Errorf("changing input changed the registered gesture to %v", got)
	}
}
