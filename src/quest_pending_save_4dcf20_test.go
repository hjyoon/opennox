package opennox

import (
	"errors"
	"io/fs"
	"os"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet/netxfer"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestPendingQuestHostSaveUsesOriginalReadyOrder_4DCF20(t *testing.T) {
	s := &Server{Server: server.New(nil, nil, strMan)}
	t.Cleanup(s.Server.Close)
	previousServer := noxServer
	previousPath, previousPending := pendingQuestHostSavePath_75172C, questHostSavePending_751F40
	previousFlags, previousSelected := noxflags.GetGame(), s.questModeSelected_4D6F50()
	previousData := datapath.Data()
	t.Cleanup(func() {
		noxServer = previousServer
		pendingQuestHostSavePath_75172C, questHostSavePending_751F40 = previousPath, previousPending
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
		s.setQuestModeSelection_4D6F60(bool2int(previousSelected))
		datapath.SetData(previousData)
	})
	noxServer = s
	questHostSavePending_751F40 = false
	host := s.Players.ByIndRaw(server.HostPlayerIndex)
	host.Active = 1
	host.PlayerInd = 0
	s.applyPendingQuestHostSave_4DCF20()
	if host.Index() != server.HostPlayerIndex {
		t.Fatal("host was not resolved before the pending save check")
	}

	datapath.SetData(t.TempDir())
	if err := os.MkdirAll(datapath.Save(), 0700); err != nil {
		t.Fatal(err)
	}
	path := datapath.Save("_temp_.dat")
	transfer := netxfer.Data{Action: server.NetXferSaveServer, Data: []byte("received save")}
	// The selected Quest mode retains the host file even before the live flag
	// is set. Other slots go through the immediate restore and remove the file.
	noxflags.UnsetGame(noxflags.GameModeQuest)
	s.setQuestModeSelection_4D6F60(1)
	handleReceivedTransfer_40AF90(1, transfer)
	if questHostSavePending_751F40 {
		t.Fatal("a remote save was queued for the host")
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("remote temporary save still exists: %v", err)
	}
	handleReceivedTransfer_40AF90(server.HostPlayerIndex, transfer)
	if pendingQuestHostSavePath_75172C != path {
		t.Fatalf("host pending path = %q, want %q", pendingQuestHostSavePath_75172C, path)
	}
	assertPending := func() {
		t.Helper()
		if !questHostSavePending_751F40 {
			t.Fatal("save was consumed before the host was ready")
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	s.setQuestStartDelay_4D6FB0(1)
	host.StatusFlags = server.PlayerStatusMapReady
	s.applyPendingQuestHostSave_4DCF20()
	assertPending()
	s.setQuestStartDelay_4D6FB0(0)
	host.Active = 0
	s.applyPendingQuestHostSave_4DCF20()
	assertPending()
	host.Active = 1
	host.StatusFlags = 0
	s.applyPendingQuestHostSave_4DCF20()
	assertPending()

	// A missing player unit makes the loader return an error. The original
	// still clears the pending flag and removes the consumed temporary save.
	host.StatusFlags = server.PlayerStatusMapReady
	s.applyPendingQuestHostSave_4DCF20()
	if questHostSavePending_751F40 {
		t.Fatal("save stayed pending after the load attempt")
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("consumed save still exists: %v", err)
	}
}
