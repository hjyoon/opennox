package opennox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestBalanceBuffDurationsFollowOriginalBinary32(t *testing.T) {
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	s := &Server{Server: world}
	oldServer, oldGetServer := noxServer, legacy.GetServer
	noxServer, legacy.GetServer = s, func() legacy.Server { return s }
	t.Cleanup(func() { noxServer, legacy.GetServer = oldServer, oldGetServer })

	dir, oldData := t.TempDir(), datapath.Data()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	data := []byte(`SlowEnchantDuration: 16777219
HasteEnchantDuration: 2147483904
VampirismEnchantDuration: 10.75
QuestVampDurMultiplier: 0.7
`)
	if err := os.WriteFile(filepath.Join(dir, "gamedata.yml"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := world.Balance.Read(); err != nil {
		t.Fatal(err)
	}
	const targetType = "BalanceBuffTarget"
	world.FreeObjectTypes()
	t.Cleanup(world.FreeObjectTypes)
	if err := world.Types.ReadObjectType(&things.Thing{Name: targetType}); err != nil {
		t.Fatal(err)
	}
	if !world.Objs.InitHigh(8) {
		t.Fatal("object pool")
	}
	t.Cleanup(world.Objs.FreeObjects)

	oldGame := noxflags.GetGame()
	noxflags.UnsetGame(oldGame)
	t.Cleanup(func() {
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(oldGame)
	})
	tests := []struct {
		name     string
		id       spell.ID
		buff     server.EnchantID
		mode     noxflags.GameFlag
		duration int
	}{
		{"slow binary32 duration", spell.SPELL_SLOW, server.ENCHANT_SLOWED, noxflags.GameModeArena, 2},
		{"haste DWORD overflow", spell.SPELL_HASTE, server.ENCHANT_HASTED, noxflags.GameModeArena, 0},
		{"arena vampirism", spell.SPELL_VAMPIRISM, server.ENCHANT_VAMPIRISM, noxflags.GameModeArena, 10},
		{"quest vampirism", spell.SPELL_VAMPIRISM, server.ENCHANT_VAMPIRISM, noxflags.GameModeQuest, 6},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			noxflags.SetGame(tc.mode)
			t.Cleanup(func() { noxflags.UnsetGame(tc.mode) })
			target := world.NewObjectByTypeID(targetType)
			if target == nil {
				t.Fatal("target allocation")
			}
			args := &server.SpellAcceptArg{Obj: target}
			if got := s.spellAcceptInstant4FD400(tc.id, nil, nil, nil, args, 3); got != 1 {
				t.Fatalf("cast result = %d, want 1", got)
			}
			if !target.HasEnchant(tc.buff) || target.EnchantDur(tc.buff) != tc.duration || target.EnchantPower(tc.buff) != 3 {
				t.Fatalf("enchant flags %#x, duration %d, power %d, want %d ticks and power 3",
					target.Buffs, target.EnchantDur(tc.buff), target.EnchantPower(tc.buff), tc.duration)
			}
		})
	}
}
