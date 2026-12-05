package opennox

import (
	"os"
	"testing"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestJoinAccessLists55379E(t *testing.T) {
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Server.Close)
	previousServer := noxServer
	noxServer = world
	t.Cleanup(func() { noxServer = previousServer })
	settings := getServerSettings()
	previousSettings := *settings
	t.Cleanup(func() { *settings = previousSettings })
	settings.RestrictedPingMin = [2]byte{0xff, 0xff}
	settings.RestrictedPingMax = [2]byte{0xff, 0xff}

	t.Chdir(t.TempDir())
	const accessFile = "ban.txt"
	accessPath := memmap.PtrT[[len(accessFile) + 1]byte](0x587000, 0x594408-0x587000)
	previousPath := *accessPath
	copy(accessPath[:], accessFile+"\x00")
	t.Cleanup(func() { *accessPath = previousPath })
	const lists = "[Banned Users]\nName Ban\n0\nSerial Ban\nfixed-serial\nBoth Lists\n0\n\n[Allowed Users]\nInvite\nBoth Lists\n"
	if err := os.WriteFile(accessFile, []byte(lists), 0600); err != nil {
		t.Fatal(err)
	}
	legacy.LoadServerAccessLists_416920()
	t.Cleanup(legacy.SaveAndReleaseServerAccessLists_416950)

	tests := []struct {
		name, serial, description string
		closed                    bool
		rejection                 *noxnet.MsgServerError
	}{
		{name: "name ban", serial: "any-serial", description: "name-only ban ignores case", rejection: &noxnet.MsgServerError{Err: noxnet.ErrBanned}},
		{name: "Somebody Else", description: "blank serial alone allows an unrelated name"},
		{name: "Somebody Else", serial: "FIXED-SERIAL", description: "serial ban applies after a name change", rejection: &noxnet.MsgServerError{Err: noxnet.ErrBanned}},
		{name: "Serial Ban", serial: "different", description: "serial ban leaves an unrelated serial eligible"},
		{name: "invite", serial: "any-serial", closed: true, description: "closed game admits allowed names without case restrictions"},
		{name: "Somebody Else", serial: "fixed-serial", closed: true, description: "closed game rejects names absent from the allowed list", rejection: &noxnet.MsgServerError{Err: noxnet.ErrClosed}},
		{name: "Both Lists", serial: "any-serial", closed: true, description: "closed game uses the allowed list"},
		{name: "Both Lists", serial: "any-serial", description: "open game uses the banned list", rejection: &noxnet.MsgServerError{Err: noxnet.ErrBanned}},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			settings.AccessFlags = 0
			if tt.closed {
				settings.AccessFlags = server.ServerClosed
			}
			request := &noxnet.MsgServerTryJoin{PlayerName: tt.name, Serial: tt.serial, Version: uint32(NOX_CLIENT_VERS_CODE)}
			decision := noxnetJoinCheck(request, false, nil)
			if tt.rejection == nil {
				if _, ok := decision.(*noxnet.MsgJoinOK); !ok {
					t.Fatalf("decision = %T %v, want join accepted", decision, decision)
				}
				return
			}
			if got, ok := decision.(*noxnet.MsgServerError); !ok || got.Err != tt.rejection.Err {
				t.Fatalf("decision = %T %v, want %v", decision, decision, tt.rejection.Err)
			}
		})
	}
}
