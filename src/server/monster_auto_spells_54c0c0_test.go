package server

import (
	"reflect"
	"testing"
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
				SpellPower: 2, SpellInversionFlags: 0x08000000,
				InversionCooldownMax: 15, SpellConfuseFlags: 0x20000000,
				OffensiveSpellCooldownMin: 90, OffensiveSpellCooldownMax: 150,
				RelatedSpellCooldownMax: 90, RetreatSpellCooldownMin: 30, RetreatSpellCooldownMax: 90,
				SpellPixieSwarmFlags: 0x40000000, SpellMeteorFlags: 0x40000000, SpellPushFlags: 0x80000000,
				UseDefaultSpells: 1,
			},
		},
		{
			name: "Wizard", kind: monsterAutoSpellsWizard54C0C0, ret: 0,
			want: MonsterUpdateData{
				SpellPower: 3, SpellCounterspellFlags: 0x08000000, SpellInversionFlags: 0x08000000,
				SpellInvisibilityFlags: 0x10000000, SpellSlowFlags: 0x20000000,
				SpellFireballFlags: 0x40000000, SpellMagicMissileFlags: 0x40000000, SpellChainLightningFlags: 0x40000000,
				SpellLightningFlags: 0x40000000, SpellBlinkFlags: 0x80000000, UseDefaultSpells: 1,
			},
		},
		{
			name: "Beholder regular", kind: monsterAutoSpellsBeholder54C0C0, ret: 0,
			want: MonsterUpdateData{SpellPower: 3, SpellLightningFlags: 0x40000000, SpellBlinkFlags: 0x80000000, UseDefaultSpells: 1},
		},
		{
			name: "Beholder quest", kind: monsterAutoSpellsBeholder54C0C0, quest: true, ret: 1,
			want: MonsterUpdateData{SpellPower: 3, SpellLightningFlags: 0x40000000, UseDefaultSpells: 1},
		},
		{
			name: "Lich", kind: monsterAutoSpellsLich54C0C0, ret: 0,
			want: MonsterUpdateData{
				SpellPower: 3, SpellCounterspellFlags: 0x08000000, SpellInversionFlags: 0x08000000,
				SpellShockFlags: 0x10000000, SpellSlowFlags: 0x20000000, SpellFumbleFlags: 0x20000000,
				SpellInvisibilityFlags: 0x80000000, SpellFireballFlags: 0x40000000, SpellChainLightningFlags: 0x40000000,
				SpellLightningFlags: 0x40000000, UseDefaultSpells: 1,
			},
		},
		{
			name: "LichLord", kind: monsterAutoSpellsLichLord54C0C0, ret: 30,
			want: MonsterUpdateData{
				SpellPower: 3, SpellCounterspellFlags: 0x08000000, SpellInversionFlags: 0x08000000,
				SpellShockFlags: 0x10000000, RelatedSpellCooldownMin: 90, RelatedSpellCooldownMax: 150,
				SpellForceOfNatureFlags: 0x40000000, SpellInvisibilityFlags: 0x80000000, UseDefaultSpells: 1,
			},
		},
		{
			name: "Demon", kind: monsterAutoSpellsDemon54C0C0, ret: 0,
			want: MonsterUpdateData{
				SpellPower: 3, SpellCounterspellFlags: 0x08000000, SpellStunFlags: 0x20000000,
				SpellFireballFlags: 0x40000000, SpellCleansingFlameFlags: 0x40000000,
				SpellInvisibilityFlags: 0x80000000, UseDefaultSpells: 1,
			},
		},
		{
			name: "WizardGreen", kind: monsterAutoSpellsWizardGreen54C0C0, ret: 0,
			want: MonsterUpdateData{
				SpellPower: 3, SpellInversionFlags: 0x08000000, SpellConfuseFlags: 0x20000000,
				SpellPixieSwarmFlags: 0x40000000, SpellPoisonFlags: 0x40000000, SpellMagicMissileFlags: 0x40000000,
				SpellBlinkFlags: 0x80000000, UseDefaultSpells: 1,
			},
		},
		{
			name: "WillOWisp", kind: monsterAutoSpellsWillOWisp54C0C0, ret: 0x1234,
			want: MonsterUpdateData{SpellPower: 3, SpellChainLightningFlags: 0x40000000, UseDefaultSpells: 1},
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
