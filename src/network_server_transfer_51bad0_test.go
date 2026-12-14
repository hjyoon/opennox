package opennox

import (
	"errors"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerSaveRequestRereadsLiveUnit51C5E0(t *testing.T) {
	s := NewServer(nil, nil, strman.New())
	t.Cleanup(s.Close)
	previousServer, previousData, previousFlags := noxServer, datapath.Data(), noxflags.GetGame()
	noxServer = s
	datapath.SetData(t.TempDir())
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeQuest)
	t.Cleanup(func() {
		noxServer = previousServer
		datapath.SetData(previousData)
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
	})
	if err := os.Mkdir(datapath.Save(), 0o755); err != nil {
		t.Fatal(err)
	}
	path := datapath.Save("_temp_.dat")
	if err := os.WriteFile(path, []byte("temporary player save from a prior request"), 0o600); err != nil {
		t.Fatal(err)
	}
	const index = 1
	player := s.Players.ResetInd(index)
	// An earlier message cleared PlayerUnit. The dispatch loop still holds
	// the unit and update record that it read before processing the packet.
	update := &server.PlayerUpdateData{Player: player, QuestSavePending: 1}
	unit := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	op := netmsg.MSG_REQUEST_SAVE_PLAYER
	packet := []byte{byte(op), 0, 0}
	if n, ok := s.onPacketOp(index, op, packet[:2], player, unit, update); n != 0 || ok {
		t.Fatalf("short save request consumed %d, ok = %t", n, ok)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("short request touched the existing temporary file: %v", err)
	}
	if n, ok := s.onPacketOp(index, op, packet, player, unit, update); n != len(packet) || !ok {
		t.Fatalf("save request consumed %d, ok = %t", n, ok)
	}
	if !player.IsActive() {
		t.Fatal("disconnected the player using a stale unit")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("save path cleanup returned %v, want file removed", err)
	}
}
