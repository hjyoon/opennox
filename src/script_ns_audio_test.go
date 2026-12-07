package opennox

import (
	"bytes"
	"testing"

	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/music"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicMusicPopRestoresOneRequest(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	noxflags.SetGame(noxflags.GameModeCoop)
	previousModule := legacy.MusicModule
	legacy.MusicModule = new(music.Module)
	legacy.PushScriptMusicScope_43DB60()
	t.Cleanup(func() {
		legacy.PopScriptMusicScope_43DBA0()
		legacy.MusicModule = previousModule
	})

	runClassicMapTargetBuiltin(t, world, "Play", "", asm.BuiltinMusic, 0, 3, 80)
	runClassicMapTargetBuiltin(t, world, "Save", "", asm.BuiltinMusicPushEvent, 0)
	runClassicMapTargetBuiltin(t, world, "Play", "", asm.BuiltinMusic, 0, 4, 0xffffffff)
	runClassicMapTargetBuiltin(t, world, "Save", "", asm.BuiltinMusicPushEvent, 0)
	runClassicMapTargetBuiltin(t, world, "Play", "", asm.BuiltinMusic, 0, 5, 23)

	for _, want := range []music.MusicState{{TrackIndex: 4, Volume: 0}, {TrackIndex: 3, Volume: 80}} {
		runClassicMapTargetBuiltin(t, world, "Restore", "", asm.BuiltinMusicPopEvent, 0)
		if got := legacy.MusicModule.CurrentMusicRequest_43DD10(); got != want {
			t.Fatalf("restored request = %+v, want %+v", got, want)
		}
	}
}

func TestQualifiedClassicMusicControlPackets(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	noxflags.UnsetGame(noxflags.GameModeCoop)
	var packet []byte
	world.NetSendPacketXxx = func(recipient int, data []byte, related *server.Object, remove, mode int) int {
		if recipient != 0xff || related != nil || remove != 1 || mode != server.ImportantPacketSequenced {
			t.Fatalf("music queue arguments %d %p %d %d", recipient, related, remove, mode)
		}
		packet = bytes.Clone(data)
		return 1
	}
	for _, tc := range []struct {
		opcode asm.Builtin
		packet [3]byte
	}{
		{asm.BuiltinMusicPushEvent, [3]byte{0xe6, 0x34, 0x5c}},
		{asm.BuiltinMusicPopEvent, [3]byte{0xe7, 0x34, 0x5c}},
		{asm.BuiltinMusicEvent, [3]byte{0xe5, 0, 0x5c}},
	} {
		packet = nil
		runClassicMapTargetBuiltin(t, world, "Music%7%13%-29", "", tc.opcode, 0)
		if !bytes.Equal(packet, tc.packet[:]) {
			t.Fatalf("opcode %d sent %x, want %x", tc.opcode, packet, tc.packet)
		}
	}
}
