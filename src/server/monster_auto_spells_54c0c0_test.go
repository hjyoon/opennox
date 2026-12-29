package server

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func TestMonsterAutoSpellsUsesWorldModeAndFullTickRate54C0C0(t *testing.T) {
	world := New(nil, nil, strman.New())
	world.Types.Free()
	t.Cleanup(world.Close)
	t.Cleanup(world.Types.Free)
	newMonster := func(t *testing.T, name string) (*Object, *MonsterUpdateData) {
		t.Helper()
		if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatal(err)
		}
		index := world.Types.IndByID(name)
		if index == 0 {
			t.Fatalf("missing monster type %q", name)
		}
		update := &MonsterUpdateData{UseDefaultSpells: 0x11223344}
		return &Object{TypeInd: uint16(index), ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(update)}, update
	}

	t.Run("shaman halves the DWORD before storing the word", func(t *testing.T) {
		world.SetTickRate(0x10001)
		monster, update := newMonster(t, "UrchinShaman")
		if got := world.MonsterAutoSpells54C0C0(monster); got != 1 {
			t.Errorf("return = %#x, want 1", got)
		}
		if update.InversionCooldownMax != 0x8000 || update.RetreatSpellCooldownMax != 3 {
			t.Errorf("cooldowns = %#x/%#x, want 0x8000/3", update.InversionCooldownMax, update.RetreatSpellCooldownMax)
		}
	})

	t.Run("beholder reads the world being initialized", func(t *testing.T) {
		active := noxflags.GameFlagState{Flags_5D53A4: noxflags.GameModeArena}
		t.Cleanup(noxflags.BindGameFlagState(&active, nil))
		world.GameFlags.Flags_5D53A4 = noxflags.GameModeQuest
		monster, update := newMonster(t, "Beholder")
		const savedBlink = 0x12345678
		update.SpellFlags[spell.SPELL_BLINK] = savedBlink
		if got := world.MonsterAutoSpells54C0C0(monster); got != 1 || update.SpellFlags[spell.SPELL_BLINK] != savedBlink {
			t.Errorf("Quest preset = return %d, Blink %#x, want 1/%#x", got, update.SpellFlags[spell.SPELL_BLINK], savedBlink)
		}
		active.Flags_5D53A4 = noxflags.GameModeQuest
		world.GameFlags.Flags_5D53A4 = noxflags.GameModeArena
		if got := world.MonsterAutoSpells54C0C0(monster); got != 0 || update.SpellFlags[spell.SPELL_BLINK] != 0x80000000 {
			t.Errorf("Arena preset = return %d, Blink %#x, want 0/0x80000000", got, update.SpellFlags[spell.SPELL_BLINK])
		}
	})
}

func TestMonsterAutoSpellsDefault54C0C0(t *testing.T) {
	update := &MonsterUpdateData{UseDefaultSpells: 0xaabbcc00}
	if got := monsterAutoSpells54C0C0(0x1234, monsterAutoSpellsDefault54C0C0, update, func() uint32 { return 30 }, func() bool { return false }); got != 0x1234 {
		t.Fatalf("return = %#x, want 0x1234", got)
	}
	if update.UseDefaultSpells != 0xaabbcc01 {
		t.Fatalf("Field509 = %#x, want upper bytes preserved and low byte 1", update.UseDefaultSpells)
	}
}

func TestMonsterAutoSpellsReadsEachCooldownRate54C0C0(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kind  monsterAutoSpellsKind54C0C0
		rates []uint32
		want  [6]uint16
	}{
		{"UrchinShaman", monsterAutoSpellsUrchinShaman54C0C0, []uint32{0x10001, 5, 7, 11, 13, 17}, [6]uint16{0x8000, 15, 35, 33, 13, 51}},
		{"LichLord", monsterAutoSpellsLichLord54C0C0, []uint32{23, 29}, [6]uint16{0, 0, 0, 145, 0, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var update MonsterUpdateData
			remaining := tc.rates
			ret := monsterAutoSpells54C0C0(0x1234, tc.kind, &update, func() uint32 {
				if len(remaining) == 0 {
					t.Fatal("unexpected tick-rate read")
				}
				rate := remaining[0]
				remaining = remaining[1:]
				return rate
			}, func() bool {
				t.Fatal("unexpected Quest check for this preset")
				return false
			})
			if want := uint16(tc.rates[len(tc.rates)-1]); ret != want || len(remaining) != 0 {
				t.Errorf("return = %#x with %d samples left, want %#x with none left", ret, len(remaining), want)
			}
			got := [6]uint16{update.InversionCooldownMax, update.OffensiveSpellCooldownMin,
				update.OffensiveSpellCooldownMax, update.RelatedSpellCooldownMax,
				update.RetreatSpellCooldownMin, update.RetreatSpellCooldownMax}
			if got != tc.want {
				t.Errorf("cooldowns = %v, want %v", got, tc.want)
			}
			if tc.kind == monsterAutoSpellsLichLord54C0C0 && update.RelatedSpellCooldownMin != 69 {
				t.Errorf("related spell minimum = %d, want 69", update.RelatedSpellCooldownMin)
			}
		})
	}
}

func TestMonsterAutoSpellsKinds54C0C0(t *testing.T) {
	tests := []struct {
		name  string
		kind  monsterAutoSpellsKind54C0C0
		quest bool
		ret   uint16
		want  MonsterUpdateData
	}{
		{
			name: "UrchinShaman", kind: monsterAutoSpellsUrchinShaman54C0C0, ret: 30,
			want: MonsterUpdateData{
				SpellPower:                2,
				InversionCooldownMax:      15,
				OffensiveSpellCooldownMin: 90,
				OffensiveSpellCooldownMax: 150,
				RelatedSpellCooldownMax:   90,
				RetreatSpellCooldownMin:   30,
				RetreatSpellCooldownMax:   90,
				UseDefaultSpells:          1,
				SpellFlags: [SpellsMax]uint32{
					spell.SPELL_INVERSION:   0x08000000,
					spell.SPELL_CONFUSE:     0x20000000,
					spell.SPELL_PIXIE_SWARM: 0x40000000,
					spell.SPELL_METEOR:      0x40000000,
					spell.SPELL_PUSH:        0x80000000,
				},
			},
		},
		{
			name: "Wizard", kind: monsterAutoSpellsWizard54C0C0, ret: 0,
			want: MonsterUpdateData{
				SpellPower:       3,
				UseDefaultSpells: 1,
				SpellFlags: [SpellsMax]uint32{
					spell.SPELL_COUNTERSPELL:    0x08000000,
					spell.SPELL_INVERSION:       0x08000000,
					spell.SPELL_INVISIBILITY:    0x10000000,
					spell.SPELL_SLOW:            0x20000000,
					spell.SPELL_FIREBALL:        0x40000000,
					spell.SPELL_MAGIC_MISSILE:   0x40000000,
					spell.SPELL_CHAIN_LIGHTNING: 0x40000000,
					spell.SPELL_LIGHTNING:       0x40000000,
					spell.SPELL_BLINK:           0x80000000,
				},
			},
		},
		{
			name: "Beholder regular", kind: monsterAutoSpellsBeholder54C0C0, ret: 0,
			want: MonsterUpdateData{
				SpellPower:       3,
				UseDefaultSpells: 1,
				SpellFlags: [SpellsMax]uint32{
					spell.SPELL_LIGHTNING: 0x40000000,
					spell.SPELL_BLINK:     0x80000000,
				},
			},
		},
		{
			name: "Beholder quest", kind: monsterAutoSpellsBeholder54C0C0, quest: true, ret: 1,
			want: MonsterUpdateData{
				SpellPower:       3,
				UseDefaultSpells: 1,
				SpellFlags: [SpellsMax]uint32{
					spell.SPELL_LIGHTNING: 0x40000000,
				},
			},
		},
		{
			name: "Lich", kind: monsterAutoSpellsLich54C0C0, ret: 0,
			want: MonsterUpdateData{
				SpellPower:       3,
				UseDefaultSpells: 1,
				SpellFlags: [SpellsMax]uint32{
					spell.SPELL_COUNTERSPELL:    0x08000000,
					spell.SPELL_INVERSION:       0x08000000,
					spell.SPELL_SHOCK:           0x10000000,
					spell.SPELL_SLOW:            0x20000000,
					spell.SPELL_FUMBLE:          0x20000000,
					spell.SPELL_INVISIBILITY:    0x80000000,
					spell.SPELL_FIREBALL:        0x40000000,
					spell.SPELL_CHAIN_LIGHTNING: 0x40000000,
					spell.SPELL_LIGHTNING:       0x40000000,
				},
			},
		},
		{
			name: "LichLord", kind: monsterAutoSpellsLichLord54C0C0, ret: 30,
			want: MonsterUpdateData{
				SpellPower:              3,
				RelatedSpellCooldownMin: 90,
				RelatedSpellCooldownMax: 150,
				UseDefaultSpells:        1,
				SpellFlags: [SpellsMax]uint32{
					spell.SPELL_COUNTERSPELL:    0x08000000,
					spell.SPELL_INVERSION:       0x08000000,
					spell.SPELL_SHOCK:           0x10000000,
					spell.SPELL_FORCE_OF_NATURE: 0x40000000,
					spell.SPELL_INVISIBILITY:    0x80000000,
				},
			},
		},
		{
			name: "Demon", kind: monsterAutoSpellsDemon54C0C0, ret: 0,
			want: MonsterUpdateData{
				SpellPower:       3,
				UseDefaultSpells: 1,
				SpellFlags: [SpellsMax]uint32{
					spell.SPELL_COUNTERSPELL:    0x08000000,
					spell.SPELL_STUN:            0x20000000,
					spell.SPELL_FIREBALL:        0x40000000,
					spell.SPELL_CLEANSING_FLAME: 0x40000000,
					spell.SPELL_INVISIBILITY:    0x80000000,
				},
			},
		},
		{
			name: "WizardGreen", kind: monsterAutoSpellsWizardGreen54C0C0, ret: 0,
			want: MonsterUpdateData{
				SpellPower:       3,
				UseDefaultSpells: 1,
				SpellFlags: [SpellsMax]uint32{
					spell.SPELL_INVERSION:     0x08000000,
					spell.SPELL_CONFUSE:       0x20000000,
					spell.SPELL_PIXIE_SWARM:   0x40000000,
					spell.SPELL_POISON:        0x40000000,
					spell.SPELL_MAGIC_MISSILE: 0x40000000,
					spell.SPELL_BLINK:         0x80000000,
				},
			},
		},
		{
			name: "WillOWisp", kind: monsterAutoSpellsWillOWisp54C0C0, ret: 0x1234,
			want: MonsterUpdateData{
				SpellPower:       3,
				UseDefaultSpells: 1,
				SpellFlags: [SpellsMax]uint32{
					spell.SPELL_CHAIN_LIGHTNING: 0x40000000,
				},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var update MonsterUpdateData
			got := monsterAutoSpells54C0C0(0x1234, test.kind, &update,
				func() uint32 { return 30 }, func() bool { return test.quest })
			if got != test.ret {
				t.Fatalf("return = %#x, want %#x", got, test.ret)
			}
			if !reflect.DeepEqual(update, test.want) {
				t.Fatalf("update differs:\n got: %+v\nwant: %+v", update, test.want)
			}
		})
	}
}
