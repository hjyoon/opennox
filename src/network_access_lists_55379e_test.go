package opennox

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/netstr"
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
			decision := world.checkGameJoin_553607(request, false, nil)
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

func TestJoinClassRestrictionsUDP(t *testing.T) {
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

	peer, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = peer.Close() })
	streams := netstr.NewStreams(func() uint32 { return 1 })
	streams.GetMaxPlayers = func() int { return 4 }
	// Listen selects another available port when the requested one is occupied.
	options := &netstr.Options{Port: peer.LocalAddr().(*net.UDPAddr).Port, Max: 4, OnJoin: world.checkGameJoin_553607}
	listener, err := streams.Listen(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	endpoint := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: options.Port}

	for _, class := range []player.Class{player.Warrior, player.Wizard, player.Conjurer} {
		for blocked := server.ServerFlags(0); blocked <= server.ServerRestrictClasses; blocked++ {
			t.Run(fmt.Sprintf("%s/flags-%d", class, blocked), func(t *testing.T) {
				settings.AccessFlags = blocked
				const sequence = 0x36
				request := &noxnet.MsgServerTryJoin{PlayerName: "Join Class", Version: uint32(NOX_CLIENT_VERS_CODE)}
				packet, err := netmsg.Append([]byte{0, sequence}, request)
				if err != nil {
					t.Fatal(err)
				}
				// Use the original client offsets, independently of the Go encoder.
				packet[0x36] = byte(class)
				want := []byte{0, sequence, byte(netmsg.MSG_SERVER_JOIN_OK)}
				if blocked.Has(server.ServerFlags(1 << class)) {
					want = []byte{0, sequence, byte(netmsg.MSG_SERVER_ERROR), byte(noxnet.ErrIllegalClass)}
				}
				for _, level := range []byte{1, 10} {
					packet[0x37] = level
					if _, err := peer.WriteToUDP(packet, endpoint); err != nil {
						t.Fatal(err)
					}
					deadline := time.Now().Add(time.Second)
					for listener.RecvLoop(false) < 0 {
						if time.Now().After(deadline) {
							t.Fatal("listener did not receive the join request")
						}
						time.Sleep(time.Millisecond)
					}
					if err := peer.SetReadDeadline(deadline); err != nil {
						t.Fatal(err)
					}
					var reply [16]byte
					n, from, err := peer.ReadFromUDP(reply[:])
					if err != nil || from.Port != options.Port || !from.IP.IsLoopback() || !bytes.Equal(reply[:n], want) {
						t.Fatalf("level %d UDP reply from %v = %x (%v), want %x", level, from, reply[:n], err, want)
					}
				}
			})
		}
	}
}
