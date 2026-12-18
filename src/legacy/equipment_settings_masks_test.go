package legacy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func newEquipmentRuleWorld(t *testing.T, names []string) *server.Server {
	t.Helper()
	if !noxflags.HasGame(noxflags.GameHost) {
		noxflags.SetGame(noxflags.GameHost)
		t.Cleanup(func() { noxflags.UnsetGame(noxflags.GameHost) })
	}
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	world.FreeObjectTypes()
	t.Cleanup(world.FreeObjectTypes)
	for _, name := range names {
		if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	world.InitializeWeaponTypeTable_4157C0()
	world.InitializeArmorTypeTable_415AB0()
	previous := GetServer
	GetServer = func() Server { return mapRuleTestServer{world: world} }
	t.Cleanup(func() { GetServer = previous })
	return world
}

func TestEquipmentRulesPreserveOriginalBits(t *testing.T) {
	world := newEquipmentRuleWorld(t, []string{
		"Bow", "WarHammer", "LesserFireballWand", "DemonsBreathWand", "OblivionOrb", "SteelShield",
	})
	const armorBits uint32 = 0xfdffffff
	weaponBits := server.WeaponAllowanceMask{0xfb, 0xbf, 0xff, 0xfb}

	t.Run("file overrides affect only the requested bit", func(t *testing.T) {
		priorMode := legacyWords.mapRuleSectionMode_83C808
		t.Cleanup(func() { legacyWords.mapRuleSectionMode_83C808 = priorMode })
		path := filepath.Join(t.TempDir(), "match.rul")
		rules := mapRuleHeaderForMode_57A1B0(noxflags.GameModeArena) + "\n" + `set weapon "Bow" off
set weapon "WarHammer" off
set weapon "DemonsBreathWand" off
set weapon "LesserFireballWand" on
set weapon "OblivionOrb" off
set armor "SteelShield" off
`
		if err := os.WriteFile(path, []byte(rules), 0600); err != nil {
			t.Fatal(err)
		}
		settings := server.GameSettingsRecord{
			AllowedArmorMask:  0xffffffff,
			AllowedWeaponMask: server.WeaponAllowanceMaskFromWord(0xffffffff),
		}
		settings.AllowedSpellMask.Words[4] = 0xcafe1234
		if !loadMapRuleFileWith(os.Open, path, &settings, nil, noxflags.GameModeArena) {
			t.Fatal("could not load the map rules")
		}
		if settings.AllowedWeaponMask != weaponBits || settings.AllowedArmorMask != armorBits ||
			settings.AllowedSpellMask.Words[4] != 0xcafe1234 {
			t.Fatalf("unexpected rules: weapons=%x armor=%08x spells=%v",
				settings.AllowedWeaponMask, settings.AllowedArmorMask, settings.AllowedSpellMask)
		}
	})

	t.Run("live equipment and the last weapon lookup", func(t *testing.T) {
		for _, name := range []string{"Bow", "WarHammer", "DemonsBreathWand", "OblivionOrb", "SteelShield"} {
			world.Types.ByID(name).SetAllowed(false)
		}
		var mask server.WeaponAllowanceMask
		if result := gameSettingsWeaponMask4536B0(&mask); mask != weaponBits || result != 0xfb {
			t.Fatalf("weapon mask=%x return=%x, want %x and fb", mask, result, weaponBits)
		}
		if armor := gameSettingsArmorMask453710(); armor != armorBits {
			t.Fatalf("armor mask=%08x, want %08x", armor, armorBits)
		}
		world.Types.ByID("LesserFireballWand").SetAllowed(false)
		world.Types.ByID("OblivionOrb").SetAllowed(true)
		want := server.WeaponAllowanceMask{0xfb, 0xbf, 0xf7, 0xff}
		if result := gameSettingsWeaponMask4536B0(&mask); mask != want || result != 1 {
			t.Fatalf("weapon mask=%x return=%x, want %x and 1", mask, result, want)
		}
	})
}
