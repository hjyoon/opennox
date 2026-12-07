package opennox

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/dialog"
)

func TestClassicChatTimerSecondsUsesOriginalDurationAndVoice(t *testing.T) {
	world, units, players := newClassicJournalScriptWorld(t)
	noxflags.SetGame(noxflags.GameModeCoop)
	world.NetList.Init()
	t.Cleanup(world.NetList.Free)
	world.Rand.Logic.Reset(27)
	world.SetTickRate(0x2fffff)
	units[0].NetCode = 0x1234

	stringTable := filepath.Join(t.TempDir(), "strings.json")
	const data = `{"entries":[{"id":"CScrFunc.c:Many","vals":[{"str":"One"},{"str":"Two"},{"str":"Three"},{"str":"Four","str2":"four.wav"},{"str":"Five"}]}]}`
	if err := os.WriteFile(stringTable, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := world.Strings().ReadJSON(stringTable); err != nil {
		t.Fatal(err)
	}

	previousDialog := legacy.Dialogs
	t.Cleanup(func() { legacy.Dialogs = previousDialog })
	enabled := uint32(1)
	legacy.Dialogs = dialog.NewDialog("dialog", &enabled, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil)

	runClassicMapTargetBuiltin(t, world, "ChatForSeconds", "Many", asm.BuiltinChatTimerSeconds, 0, uint32(units[0].ScriptIDVal), 0, 0xffff0021)
	want := []byte{0xa8, 0x34, 0x12, 2, 0, 0, 0, 0, 5, 0xdf, 0xff, 'F', 'o', 'u', 'r', 0}
	if got := world.NetList.CopyPacketsA(players[0].PlayerIndex(), netlist.Kind1); !bytes.Equal(got, want) {
		t.Fatalf("chat packet = %x, want %x", got, want)
	}
	if voice, index := legacy.Dialogs.RequestedFile(), world.Rand.Logic.Index(); voice != "four.wav" || index != 28 {
		t.Fatalf("voice = %q, RNG index = %d, want four.wav and 28", voice, index)
	}
}

func TestClassicChatRemovalFollowsTheOriginalPlayerUnitWalk(t *testing.T) {
	world, units, players := newClassicJournalScriptWorld(t)
	world.NetList.Init()
	t.Cleanup(world.NetList.Free)
	units[0].NetCode = 0x1234
	units[0].ObjClass = object.ClassMonster

	for _, tc := range []struct {
		builtin asm.Builtin
		args    []uint32
		packet  [3]byte
	}{
		{asm.BuiltinDestroyChat, []uint32{uint32(units[0].ScriptIDVal)}, [3]byte{0xca, 0x34, 0x12}},
		{asm.BuiltinDestroyEveryChat, nil, [3]byte{0xca, 0xad, 0xde}},
	} {
		world.NetList.ResetAllInd(netlist.Kind1)
		runClassicMapTargetBuiltin(t, world, "RemoveSpeech", "", tc.builtin, 0, tc.args...)
		if got := world.NetList.CopyPacketsA(players[0].PlayerIndex(), netlist.Kind1); !bytes.Equal(got, tc.packet[:]) {
			t.Fatalf("builtin %d sent %x to the first slot, want %x", tc.builtin, got, tc.packet)
		}
		if got := world.NetList.CopyPacketsA(players[1].PlayerIndex(), netlist.Kind1); len(got) != 0 {
			t.Fatalf("builtin %d continued after the non-player unit and sent %x", tc.builtin, got)
		}
	}
}
