package opennox

import (
	"encoding/binary"
	"os"
	"os/exec"
	"testing"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestJoinIdentityAndTimestampsFollowTheirClient(t *testing.T) {
	const isolated = "OPENNOX_TEST_CLIENT_JOIN_IDENTITY_OWNER"
	if os.Getenv(isolated) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestJoinIdentityAndTimestampsFollowTheirClient$", "-test.timeout=30s")
		cmd.Env = append(os.Environ(), isolated+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated join identity test: %v\n%s", err, out)
		}
		return
	}

	newClient := func() *Client {
		world := &Server{Server: server.New(nil, nil, nil)}
		t.Cleanup(world.Server.Close)
		return &Client{Client: &client.Client{Server: world.Server, Log: world.Log}, srv: world}
	}
	active, other := newClient(), newClient()
	noxClient, noxServer = active, active.srv

	join := func(c *Client, code uint16, team uint32) *server.Player {
		t.Helper()
		packet, err := netmsg.Append(nil, &noxnet.MsgJoinData{NetCode: noxnet.NetCode(code | 0x8000), Unk2: team})
		if err != nil {
			t.Fatal(err)
		}
		if got := c.receiveLocalPlayerJoinIdentity_48F664(packet); got != len(packet) {
			t.Fatalf("join identity consumed %d bytes, want %d", got, len(packet))
		}
		p := c.srv.Players.ByNetCode_417040(uint32(code))
		if p == nil || p.PrivateTeamID != team {
			t.Fatalf("client did not associate code %d with team %d", code, team)
		}
		p.StatusFlags = server.PlayerStatusFullTimestampPending
		return p
	}
	activePlayer := join(active, 17, 0x11223344)
	legacy.SetClientGameSettingsAcquired_4169D0(1)
	legacy.SetClientNameChangeNoticePending_6F9854(7)
	other.srv.ClientSettings.Acquired_62F18C = 0x80000000
	other.srv.ClientSettings.NameNoticePending_6F9854 = 1
	other.srv.ClientSettings.Changed_6F9814 = 1
	other.srv.ClientSettings.PreviousRules_6F97D8[server.SettingsArmorMaskOffset] = 0x45
	otherPlayer := join(other, 29, 0x87654321)

	if getCurPlayer() != activePlayer || legacy.ClientPlayerNetCode() != 17 {
		t.Errorf("legacy local player after the second join = %p, code %d, want %p, code 17",
			getCurPlayer(), legacy.ClientPlayerNetCode(), activePlayer)
	}
	if other.currentPlayer_853BB0() != otherPlayer || other.playerNetCode_85319C() != 29 {
		t.Error("the separate client did not keep its joined player and net code")
	}
	if got := legacy.ClientGameSettingsAcquired_4169C0(); got != 1 {
		t.Errorf("separate join changed active settings state to %d, want 1", got)
	}
	if active.srv.ClientSettings.NameNoticePending_6F9854 != 7 ||
		other.srv.ClientSettings.Acquired_62F18C != 0 || other.srv.ClientSettings.NameNoticePending_6F9854 != 0 ||
		other.srv.ClientSettings.Changed_6F9814 != 1 || other.srv.ClientSettings.PreviousRules_6F97D8[server.SettingsArmorMaskOffset] != 0x45 {
		t.Error("join did not reset just the receiving world's acquired and name-notice words")
	}

	other.srv.ClientSettings.Acquired_62F18C = 0x80000000
	other.setClientConnected_43C720(false)
	if other.srv.ClientSettings.Acquired_62F18C != 0x80000000 {
		t.Error("an already disconnected client cleared the acquired word")
	}
	other.setClientConnected_43C720(true)
	other.setClientConnected_43C720(false)
	if other.srv.ClientSettings.Acquired_62F18C != 0 || legacy.ClientGameSettingsAcquired_4169C0() != 1 {
		t.Error("disconnect did not clear just the receiving world's acquired word")
	}

	full := [5]byte{byte(netmsg.MSG_FULL_TIMESTAMP)}
	binary.LittleEndian.PutUint32(full[1:], 102)
	if got := active.receiveFullServerTimestamp_48EADF(full[:], new(clientDatagramTimestamps48EA70)); got != len(full) {
		t.Fatalf("active full timestamp consumed %d bytes, want %d", got, len(full))
	}
	if activePlayer.StatusFlags != 0 || otherPlayer.StatusFlags != server.PlayerStatusFullTimestampPending {
		t.Errorf("full timestamp cleared the wrong status: active %#x, separate %#x", activePlayer.StatusFlags, otherPlayer.StatusFlags)
	}
	other.srv.SetFrame(100)
	short := [3]byte{byte(netmsg.MSG_TIMESTAMP), 101, 0}
	if got := other.receiveShortServerTimestamp_48EB1E(short[:], new(clientDatagramTimestamps48EA70)); got != 0 || other.srv.Frame() != 100 {
		t.Errorf("separate client awaiting a full timestamp consumed %d bytes and reached frame %d", got, other.srv.Frame())
	}
	if got := other.receiveFullServerTimestamp_48EADF(full[:], new(clientDatagramTimestamps48EA70)); got != len(full) || otherPlayer.StatusFlags != 0 {
		t.Errorf("separate full timestamp consumed %d bytes and left status %#x", got, otherPlayer.StatusFlags)
	}
}
