package opennox

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestCounterspellDurationDistanceMatchesOriginal52BC0B(t *testing.T) {
	s := newSpellBalanceTestServer(t, "CounterspellRange: 90\n")
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	defs := []things.Spell{
		{ID: spell.SPELL_COUNTERSPELL.String()},
		{ID: spell.SPELL_CHAIN_LIGHTNING.String(), Flags: things.SpellCanCounter},
		{ID: spell.SPELL_LIGHTNING.String(), Flags: things.SpellCanCounter},
	}
	if err := things.WriteSpellsYAML(datapath.Data("spells.yml"), defs); err != nil {
		t.Fatal(err)
	}
	data, _ := alloc.MakeHigh([]byte{}, 4)
	emptySection := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
	t.Cleanup(emptySection.Free)
	if err := s.Spells.Read(emptySection, nil, false); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		casterX float32
		spellY  float32
		spellID spell.ID
		wand    bool
		dispel  bool
	}{
		{"exact range", 1, 10, spell.SPELL_CHAIN_LIGHTNING, false, true},
		{"beyond range before any binary32 distance spill", math.Nextafter32(1, 0), 10, spell.SPELL_CHAIN_LIGHTNING, false, false},
		{"diagonal beyond range", 1, 10.015625, spell.SPELL_CHAIN_LIGHTNING, false, false},
		{"chain lightning wand at range", 1, 10, spell.SPELL_CHAIN_LIGHTNING, true, true},
		{"other wand at range", 1, 10, spell.SPELL_LIGHTNING, true, false},
		{"unordered distance", 1, float32(math.NaN()), spell.SPELL_CHAIN_LIGHTNING, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caster := &server.Object{ObjClass: object.ClassMonster, WorldPosition: types.Ptf(tc.casterX, 10)}
			record := server.DurSpell{Spell: uint32(tc.spellID), CastOrigin: types.Ptf(91, tc.spellY)}
			if tc.wand {
				record.StateFlags = server.DurationSpellCastFromWand
			}
			s.Spells.Dur.ListHead_753954 = &record
			defer func() { s.Spells.Dur.ListHead_753954 = nil }()
			got := s.SpellAccept4FD400(spell.SPELL_COUNTERSPELL, caster, caster, caster, &server.SpellAcceptArg{}, 1)
			if removed := record.StateFlags&server.DurationSpellPendingRemoval != 0; got != 1 || removed != tc.dispel {
				t.Fatalf("result=%d cancelled=%t want=%t", got, removed, tc.dispel)
			}
		})
	}
}

func TestQuestWarpCutoffUsesOriginalUnsignedLowDWORD4D2075(t *testing.T) {
	for _, tc := range []struct {
		stage  uint32
		cutoff float64
		closed bool
	}{
		{1, 2.99999999, false},
		{2, 2.99999999, true},
		{1, 4294967553, true},
		{3, -1, false},
		{0, 0x1p63, true},
	} {
		storedCutoff := legacycrt.Float32TowardZero(tc.cutoff)
		if got := questWarpCutoffReached_4D2075(tc.stage, storedCutoff); got != tc.closed {
			t.Errorf("stage=%d cutoff=%g closed=%t want=%t", tc.stage, tc.cutoff, got, tc.closed)
		}
	}
}
