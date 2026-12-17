package opennox

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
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
	pendingQuestHostSavePath_75172C, questHostSavePending_751F40 = "", false
	host := s.Players.ByIndRaw(server.HostPlayerIndex)
	host.Active = 1
	host.PlayerInd = 0
	s.applyPendingQuestHostSave_4DCF20()
	if host.Index() != server.HostPlayerIndex {
		t.Fatal("host was not resolved before the pending save check")
	}

	dataDir := t.TempDir()
	datapath.SetData(dataDir)
	if err := os.MkdirAll(datapath.Save(), 0700); err != nil {
		t.Fatal(err)
	}
	sharedPath := datapath.Save("_temp_.dat")
	transfer := netxfer.Data{Action: server.NetXferSaveServer, Data: []byte("received save")}
	// The selected Quest mode retains the host file even before the live flag
	// is set. Other slots go through the immediate restore and remove the file.
	noxflags.UnsetGame(noxflags.GameModeQuest)
	s.setQuestModeSelection_4D6F60(1)
	handleReceivedTransfer_40AF90(1, transfer)
	if questHostSavePending_751F40 {
		t.Fatal("a remote save was queued for the host")
	}
	if _, err := os.Stat(sharedPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("remote temporary save still exists: %v", err)
	}
	handleReceivedTransfer_40AF90(server.HostPlayerIndex, transfer)
	path := pendingQuestHostSavePath_75172C
	if path == sharedPath || filepath.Dir(path) != filepath.Dir(sharedPath) {
		t.Fatalf("expected an independent host save in the save directory, got %q", path)
	}
	staged, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	guestTransfer := netxfer.Data{Action: server.NetXferSaveServer, Data: []byte("guest save")}
	handleReceivedTransfer_40AF90(1, guestTransfer)
	if saved, err := os.ReadFile(path); err != nil || !bytes.Equal(saved, staged) {
		t.Fatalf("remote save changed the pending host file: %v", err)
	}
	if _, err := os.Stat(sharedPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("remote temporary save still exists: %v", err)
	}
	assertPending := func() {
		t.Helper()
		if !questHostSavePending_751F40 || pendingQuestHostSavePath_75172C != path {
			t.Fatal("pending host save changed before the host was ready")
		}
		if saved, err := os.ReadFile(path); err != nil || !bytes.Equal(saved, staged) {
			t.Fatalf("pending host save data changed: %v", err)
		}
	}
	datapath.SetData(t.TempDir()) // No save directory for the replacement.
	handleReceivedTransfer_40AF90(server.HostPlayerIndex, guestTransfer)
	datapath.SetData(dataDir)
	assertPending()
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
	if questHostSavePending_751F40 || pendingQuestHostSavePath_75172C != "" {
		t.Fatal("save stayed pending after the load attempt")
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("consumed save still exists: %v", err)
	}

	handleReceivedTransfer_40AF90(server.HostPlayerIndex, transfer)
	superseded := pendingQuestHostSavePath_75172C
	handleReceivedTransfer_40AF90(server.HostPlayerIndex, guestTransfer)
	replacement := pendingQuestHostSavePath_75172C
	if !questHostSavePending_751F40 || replacement == superseded {
		t.Fatalf("second host save did not replace %q", superseded)
	}
	if _, err := os.Stat(superseded); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("superseded host save still exists: %v", err)
	}
	if saved, err := os.ReadFile(replacement); err != nil || bytes.Equal(saved, staged) {
		t.Fatalf("replacement host save missing or unchanged: %v", err)
	}
	setPendingQuestHostSavePath_4DCEE0("")
	if questHostSavePending_751F40 || pendingQuestHostSavePath_75172C != "" {
		t.Fatal("unused host save stayed pending after clearing the session")
	}
	if _, err := os.Stat(replacement); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("unused host save still exists: %v", err)
	}
}
