package server

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/opennox/libs/modifiers"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
)

func loadModifierDefinitionFixture(t *testing.T, text string) (*serverModifiers, error) {
	t.Helper()
	s := new(serverModifiers)
	s.init(strman.New())
	t.Cleanup(s.FreeModifierDefinitions_413060)
	return s, s.loadModifierDefinitionText_4129AF(strings.NewReader(text))
}

func TestModifierDefinitionFileOrder412930(t *testing.T) {
	s, err := loadModifierDefinitionFixture(t, `
// Definitions in different sections share one ID sequence.
ENCHANTMENT
	First
		DESC = FirstLabel;
		PRIMARYDESC = Replacement;
		ALLOWED_POSITION = primary+unknown+Secondary;
	END
END
MATERIAL Second END END
EFFECTIVENESS Third END END
ENCHANTMENT Fourth END END
`)
	if err != nil {
		t.Fatal(err)
	}
	for index, name := range []string{"First", "Second", "Third", "Fourth"} {
		effect := s.ModifierEffectByIndex_413330(index)
		if effect == nil || effect.Name() != name {
			t.Fatalf("effect %d: got %v, want %s", index, effect, name)
		}
	}
	last := s.effectsByCategory_611C54[2]
	first := last.Next()
	if first == nil || first.prev != last || first.AllowedSlotMask != 3 ||
		s.descriptions[&first.description].id != "Replacement" {
		t.Fatal("enchantment list, ordered description aliases or position flags differ from GAME.EXE")
	}
}

func TestEquipmentDefinitionDefaultsAndLastAssignment412D40(t *testing.T) {
	s, err := loadModifierDefinitionFixture(t, `
WEAPON_DEFINITIONS
	Empty END
	Configured
		COLOR2 = 30 -1 256 (sample);
		MATERIAL = UNUSED;
		SECONDARYENCHANTMENT = COLOR2;
		DURABILITY = 80000;
		REQUIRED_STRENGTH = 65539;
		CLASSUSE = Warrior+Unknown+Conjurer;
		DAMAGE_COEFFICIENT = 2.5;
		ARMOR_VALUE = 0;
		DAMAGE_TYPE = DAMAGE_CRUSH;
	END
END
ARMOR_DEFINITIONS
	Rounding ARMOR_VALUE = 0.14; END
END
`)
	if err != nil {
		t.Fatal(err)
	}
	head := s.WeaponDefinitions_611C64
	wantColors := [8]types.RGB{2: {R: 30, G: 255, B: 0}}
	if head.Name() != "Configured" || head.Colors != wantColors ||
		*head.ColorIndexes() != [4]int32{0, 0, 0, 2} ||
		head.Durability != 80000 || head.RequiredStrength != 3 ||
		head.AllowedClassMask != 5 || head.DamageCoefficientOrArmor != 0 ||
		head.DamageType != uint32(object.DamageCrush) {
		t.Fatalf("configured weapon differs from GAME.EXE: %+v", head)
	}
	empty := head.Next
	if empty == nil || empty.Name() != "Empty" || empty.Prev != head ||
		empty.Colors != [8]types.RGB{} || *empty.ColorIndexes() != [4]int32{} {
		t.Fatalf("default weapon differs from GAME.EXE: %+v", empty)
	}
	if got := math.Float32bits(s.ArmorDefinitions_611C6C.DamageCoefficientOrArmor); got != 0x3E0F5C28 {
		t.Fatalf("armor value rounded to %#08x, want 0x3e0f5c28", got)
	}
}

func TestModifierDefinitionUnknownPropertyInGameAndLibrary412930(t *testing.T) {
	const input = "WEAPON_DEFINITIONS\nProbe\nCUSTOM_FIELD = 17;\nEND\nEND\n"
	if _, err := loadModifierDefinitionFixture(t, input); err == nil {
		t.Fatal("the game accepted an unknown property")
	}
	file, err := modifiers.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	weapon := file.WeaponByName("Probe")
	if weapon == nil || len(weapon.Unknown) != 1 || weapon.Unknown[0].Key != "CUSTOM_FIELD" {
		t.Fatalf("unknown property missing from %+v", weapon)
	}
}

func TestModifierDefinitionStopsAtUnregisteredProperty412930(t *testing.T) {
	for _, section := range []string{"WEAPON_DEFINITIONS", "ARMOR_DEFINITIONS", "EFFECTIVENESS", "MATERIAL", "ENCHANTMENT"} {
		t.Run(section, func(t *testing.T) {
			s, err := loadModifierDefinitionFixture(t, fmt.Sprintf(`
%s
	Before END
	Faulty
		DESC = WrittenBeforeFailure;
		color = 0 0 0;
		DESC = Unreached;
	END
	Unreached END
END
`, section))
			if err == nil || !strings.Contains(err.Error(), "Faulty.color") {
				t.Fatalf("expected property dispatch to stop loading, got %v", err)
			}
			head := s.WeaponDefinitions_611C64
			if section == "ARMOR_DEFINITIONS" {
				head = s.ArmorDefinitions_611C6C
			}
			if head != nil {
				if head.Name() != "Faulty" || head.Next.Name() != "Before" ||
					s.descriptions[&head.DescriptionPtr].id != "WrittenBeforeFailure" {
					t.Fatal("the failed property discarded or changed the loaded equipment prefix")
				}
				return
			}
			faulty := s.ModifierEffectByIndex_413330(1)
			before := s.ModifierEffectByIndex_413330(0)
			if faulty == nil || before == nil || faulty.Name() != "Faulty" || before.Name() != "Before" ||
				s.descriptions[&faulty.description].id != "WrittenBeforeFailure" || s.nextEffectIndex_611C60 != 2 {
				t.Fatal("the failed property discarded or changed the loaded effect prefix")
			}
		})
	}
}

func TestModifierDefinitionTruncatedRecordFails412930(t *testing.T) {
	for _, input := range []string{
		"ARMOR_DEFINITIONS\nUnfinished\n",
		"ARMOR_DEFINITIONS\nUnfinished\nDURABILITY = 7\n",
	} {
		_, err := loadModifierDefinitionFixture(t, input)
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("truncated modifier data got %v, want unexpected EOF", err)
		}
	}
}

func TestModifierDefinitionEmptyEquipmentMaskResets412760(t *testing.T) {
	for _, property := range []string{"ALLOWED_WEAPONS", "ALLOWED_ARMOR"} {
		t.Run(property, func(t *testing.T) {
			s, err := loadModifierDefinitionFixture(t, fmt.Sprintf(`
ENCHANTMENT
	First
		%s = ALL_WEAPONS;
		%s = ;
	END
END
`, property, property))
			if err == nil {
				t.Fatal("GAME.EXE rejects the empty mask value")
			}
			effect := s.ModifierEffectByIndex_413330(0)
			if effect == nil || effect.AllowedWeaponMask != 0 || effect.AllowedArmorMask != 0 {
				t.Fatal("the rejected property must clear the previously assigned mask")
			}
		})
	}
}
