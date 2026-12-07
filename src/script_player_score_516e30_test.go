package opennox

import (
	"encoding/hex"
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptScoreUsesSignedDeltaAndOriginalTeamLookup(t *testing.T) {
	flags := noxflags.GetGame()
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeCoopTeam)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(flags)
	})
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Server.Close)
	world.noxScript.Init(world)
	if !world.Objs.InitHigh(1) {
		t.Fatal("initialize object pool")
	}
	unit := world.Objs.NewObject(&server.ObjectType{})
	if unit == nil {
		t.Fatal("allocate player object")
	}
	unit.ObjClass, unit.ScriptIDVal, unit.NetCode = object.ClassPlayer, 21, 0x4f34125a
	world.Objs.List = unit

	player, freePlayer := alloc.NewHigh(server.Player{})
	t.Cleanup(freePlayer)
	update, freeUpdate := alloc.NewHigh(server.PlayerUpdateData{})
	t.Cleanup(freeUpdate)
	player.Score, player.DeathCount = math.MaxInt32, 0xfa123456
	update.Player = player
	unit.UpdateData = unsafe.Pointer(update)
	team := world.Teams.Create(3)
	if team == nil {
		t.Fatal("create team")
	}
	team.IDVal, team.Score = 0, -1
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	var recipients []int
	var payloads []string
	world.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, mode int) int {
		if related != nil || remove != 1 || mode != server.ImportantPacketSequenced {
			t.Fatalf("unexpected score report arguments: %p %d %d", related, remove, mode)
		}
		recipients = append(recipients, recipient)
		payloads = append(payloads, hex.EncodeToString(packet))
		return 1
	}
	runClassicMapTargetBuiltin(t, world, "ChangeScore", "", asm.BuiltinChangeScore, 0, 21, 0x80000000)
	if player.Score != -1 || team.Score != math.MaxInt32 {
		t.Fatalf("score delta produced player %d and team %d", player.Score, team.Score)
	}
	if !slices.Equal(recipients, []int{0x9f, 0xff}) ||
		!slices.Equal(payloads, []string{"c40800000000ffffff7f", "4e5a12ffffffff563412fa"}) {
		t.Fatalf("score reports went to %v with payloads %v", recipients, payloads)
	}
	if got := runClassicMapTargetBuiltin(t, world, "ReadScore", "", asm.BuiltinGetScore, 1, 21); got != 0xffffffff {
		t.Fatalf("GetScore = %#08x, want 0xffffffff", got)
	}
}
