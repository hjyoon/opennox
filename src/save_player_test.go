package opennox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/server"
)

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
