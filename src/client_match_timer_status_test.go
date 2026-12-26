package opennox

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestMatchTimerReportsFollowTheirClient48F229(t *testing.T) {
	const isolated = "OPENNOX_TEST_TIMER_REPORT_WORLD"
	if os.Getenv(isolated) != "1" {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestMatchTimerReportsFollowTheirClient48F229$", "-test.timeout=30s")
		cmd.Env = append(os.Environ(), isolated+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated timer report: %v\n%s", err, out)
		}
		return
	}

	handles.Init()
	t.Cleanup(handles.Release)
	newClient := func() *Client {
		world := &Server{Server: server.New(nil, nil, nil)}
		t.Cleanup(world.Server.Close)
		t.Cleanup(world.ownedImportantPackets.ReleaseOwned)
		world.SetTickRate(30)
		world.NetList.Init()
		t.Cleanup(world.NetList.Free)
		return &Client{Client: &client.Client{Server: world.Server, Log: world.Log}, srv: world}
	}
	active, other := newClient(), newClient()
	noxClient, noxServer = active, active.srv
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeArena)
	legacy.SwapClientConnectionWord_69B828(0)
	const now = 0x100000040
	clockReads := 0
	legacy.PlatformTicks = func() uint64 {
		clockReads++
		return now
	}
	other.connectionWord_69B828 = 1
	active.srv.SetFrame(100)
	other.srv.SetFrame(5)
	active.srv.MatchTimer.SetDeadlineMillis(now + 15000)
	activeBefore := active.srv.MatchTimer
	send := func(client *Client, report [server.MatchTimerStatusPacketSize]byte) {
		t.Helper()
		if got := client.receiveClientDatagram_48EA70(server.HostPlayerIndex, report[:]); got != 1 {
			t.Fatalf("timer status datagram result = %d, want 1", got)
		}
	}

	// The separate client is connected. The active client is still disconnected.
	// The sender's frame is 29 ticks behind after DWORD wraparound.
	send(other, server.EncodeMatchTimerStatus_4D8F50(-2147483648, -128, 0xffffffe8))
	otherTimer := &other.srv.MatchTimer
	if clockReads != 1 || otherTimer.Enabled_588234 != 1 || otherTimer.DeadlineMillis() != now-128 {
		t.Errorf("fresh owned report: reads=%d enabled=%d deadline=%#x", clockReads, otherTimer.Enabled_588234, otherTimer.DeadlineMillis())
	}
	if active.srv.MatchTimer != activeBefore {
		t.Error("the separate timer changed the active countdown")
	}
	otherBefore := *otherTimer

	other.connectionWord_69B828 = 0
	send(other, server.EncodeMatchTimerStatus_4D8F50(0, 0, 5))
	if clockReads != 1 || *otherTimer != otherBefore {
		t.Error("a disconnected client's timer report changed the countdown")
	}

	// At 30 ticks request another report in the receiving client's transport.
	// The active app is hosting a different world and must not handle this send.
	noxflags.SetGame(noxflags.GameHost)
	legacy.SwapClientConnectionWord_69B828(1)
	other.connectionWord_69B828 = 1
	queue := other.srv.ImportantPackets()
	queue.SetRecipientMask_85B404(1 << server.HostPlayerIndex)
	send(other, server.EncodeMatchTimerStatus_4D8F50(1, 9000, 0xffffffe7))
	if clockReads != 1 || *otherTimer != otherBefore {
		t.Error("the stale report changed the receiving world's countdown")
	}
	if got := active.srv.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0); len(got) != 0 {
		t.Errorf("active host consumed the separate client's refresh: %x", got)
	}
	if got := other.srv.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0); len(got) != 0 {
		t.Errorf("the remote refresh bypassed the important queue: %x", got)
	}
	queue.Flush_4E5770(server.HostPlayerIndex, int(netlist.Kind0))
	want := []byte{byte(netmsg.MSG_IMPORTANT), 5, 0, 0, 0, byte(netmsg.MSG_REQUEST_TIMER_STATUS)}
	if got := other.srv.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0); !bytes.Equal(got, want) {
		t.Errorf("separate client's refresh = %x, want %x", got, want)
	}

	noxflags.UnsetGame(noxflags.GameHost)
	send(active, server.EncodeMatchTimerStatus_4D8F50(0, 6000, 100))
	if active.srv.MatchTimer.Enabled_588234 != 0 || active.srv.MatchTimer.DeadlineMillis() != now+15000 || *otherTimer != otherBefore {
		t.Error("the active client's disable changed a deadline or the other world")
	}
}
