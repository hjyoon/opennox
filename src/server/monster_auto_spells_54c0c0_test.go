package server

import (
	"reflect"
	"testing"

	"github.com/opennox/libs/spell"
)

func TestMonsterAutoSpellsDefault54C0C0(t *testing.T) {
	update := &MonsterUpdateData{UseDefaultSpells: 0xaabbcc00}
	if got := monsterAutoSpells54C0C0(0x1234, monsterAutoSpellsDefault54C0C0, update, 30, false); got != 0x1234 {
		t.Fatalf("return = %#x, want 0x1234", got)
	}
	if update.UseDefaultSpells != 0xaabbcc01 {
		t.Fatalf("Field509 = %#x, want upper bytes preserved and low byte 1", update.UseDefaultSpells)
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
			got := monsterAutoSpells54C0C0(0x1234, test.kind, &update, 30, test.quest)
			if got != test.ret {
				t.Fatalf("return = %#x, want %#x", got, test.ret)
			}
			if !reflect.DeepEqual(update, test.want) {
				t.Fatalf("update differs:\n got: %+v\nwant: %+v", update, test.want)
			}
		})
	}
}
