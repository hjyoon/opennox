package opennox

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
)

func TestClassicScriptPrintFormatsMissingLocalizationKey(t *testing.T) {
	world, units, players := newClassicJournalScriptWorld(t)
	world.NetList.Init()
	t.Cleanup(world.NetList.Free)
	originalServer := legacy.GetServer
	legacy.GetServer = func() legacy.Server { return world }
	t.Cleanup(func() { legacy.GetServer = originalServer })

	stringTable := filepath.Join(t.TempDir(), "strings.json")
	if err := os.WriteFile(stringTable, []byte(`{"entries":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := world.Strings().ReadJSON(stringTable); err != nil {
		t.Fatal(err)
	}

	for _, builtin := range []asm.Builtin{asm.BuiltinPrint, asm.BuiltinPrintToAll} {
		world.NetList.ResetAllInd(netlist.Kind1)
		raw := classicBuiltinTestProgram("PrintProgress", "Progress 50%%", builtin, 0, 0)
		vm := &world.Server.NoxScriptVM
		if err := vm.ReadScript(bytes.NewReader(raw)); err != nil {
			t.Fatal(err)
		}
		if err := vm.CallByIndex(0, units[0], nil); err != nil {
			t.Fatal(err)
		}
		for i, player := range players {
			var expected []byte
			if i == 0 || builtin == asm.BuiltinPrintToAll {
				expected = append([]byte{0xa8, 0, 0, 2, 0, 0, 0, 0, 13, 0, 0}, "Progress 50%\x00"...)
			}
			if got := world.NetList.CopyPacketsA(player.PlayerIndex(), netlist.Kind1); !bytes.Equal(got, expected) {
				t.Fatalf("builtin %d slot %d got %x, want %x", builtin, player.PlayerInd, got, expected)
			}
		}
	}
}
