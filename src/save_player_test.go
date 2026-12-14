package opennox

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/strman"
	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

func TestWriteReceivedCharacterBodyKeepsFullTransfer41C996(t *testing.T) {
	previousData := datapath.Data()
	datapath.SetData(t.TempDir())
	t.Cleanup(func() { datapath.SetData(previousData) })

	// This would become one byte using the original length WORD.
	want := make([]byte, 65_537)
	for i := range want {
		want[i] = byte(i) ^ 0xa5
	}
	path := datapath.Save("player.plr")
	if !writeReceivedCharacterBody_41C996(path, want) {
		t.Fatal("character body write failed")
	}
	file, err := binfile.BinfileOpen(path, binfile.ReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := file.SetKey(crypt.SaveKey); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, len(want))
	if n, err := io.ReadFull(file, got); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("received character body read %d bytes: %v", n, err)
	}
}

func TestSavePlayerServerValidatesBindingBeforeOpening41A140(t *testing.T) {
	previous := noxServer
	srv := server.New(nil, nil, strman.New())
	noxServer = &Server{Server: srv}
	t.Cleanup(func() {
		noxServer = previous
		srv.Close()
	})
	path := filepath.Join(t.TempDir(), "player.plr")
	const existingSave = "existing player save"
	if err := os.WriteFile(path, []byte(existingSave), 0o600); err != nil {
		t.Fatal(err)
	}
	const index = 1
	checkUnchanged := func(binding string) {
		t.Helper()
		if savePlayerServerData_41A140(path, index) {
			t.Fatalf("saved player with %s", binding)
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != existingSave {
			t.Fatalf("save with %s changed the existing file: content = %q, err = %v", binding, got, err)
		}
	}
	checkUnchanged("an inactive slot")
	srv.Players.ResetInd(index)
	checkUnchanged("an active slot without a unit")
}
