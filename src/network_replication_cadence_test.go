package opennox

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestReplicationCadenceFollowsTheSendingMatch_518F35(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	handles.InitHigh()
	t.Cleanup(handles.Release)
	previousServer := noxServer
	previousMode, previousRate := legacy.InternetGameFlag_85B7B0(), legacy.ServerUpdateRate_40A6C0()
	active, match := newObserverTestWorld(t), newObserverTestWorld(t)
	noxServer = active
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	defer func() {
		legacy.SetInternetGameFlag_85B7B0(previousMode)
		legacy.SetServerUpdateRate_40A6D0(int(previousRate))
		noxServer = previousServer
	}()
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	legacy.SetInternetGameFlag_85B7B0(1)
	legacy.SetServerUpdateRate_40A6D0(3)
	match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	match.ServerUpdateRate_588278 = 4
	match.SetTickRate(60)
	const slot ntype.PlayerInd = 7
	match.Players.ResetInd(slot).StatusFlags = server.PlayerStatusMapReady
	q := match.ImportantPackets()
	t.Cleanup(q.ReleaseOwned)
	ray := []byte{byte(netmsg.MSG_FX_SENTRY_RAY), 1, 0, 3, 0, 4, 0, 5, 0}
	important := []byte{byte(netmsg.MSG_REPORT_INVENTORY_LOADED)}
	report := []byte{byte(netmsg.MSG_IMPORTANT), important[0]}

	for _, tc := range []struct {
		name            string
		frame, internet uint32
		activeEnded     bool
		roundEnded      bool
		threshold       uint32
		want            []byte
	}{
		{"own interval divides the frame", 8, 1, false, false, 30, append(bytes.Clone(ray), report...)},
		{"only the active interval divides the frame", 9, 1, false, false, 30, nil},
		{"a nonzero mode word other than one", 9, 2, false, false, 120, ray},
		{"the sending match ended its round", 9, 1, false, true, 30, report},
		{"only the active match ended its round", 7, 1, true, false, 30, nil},
		{"unsigned frame arithmetic", 0xfffffffc, 1, false, false, 30, append(bytes.Clone(ray), report...)},
		{"LAN match", 9, 0, false, false, 120, append(bytes.Clone(ray), report...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active.GameFlags.Flags_5D53A4 &^= noxflags.GameRoundEnded
			if tc.activeEnded {
				active.GameFlags.Flags_5D53A4 |= noxflags.GameRoundEnded
			}
			match.SetFrame(tc.frame)
			match.InternetGameFlag_85B7B0 = tc.internet
			match.GameFlags.Flags_5D53A4 &^= noxflags.GameRoundEnded
			if tc.roundEnded {
				match.GameFlags.Flags_5D53A4 |= noxflags.GameRoundEnded
			}
			q.Reset_4E4DE0()
			q.SetRecipientMask_85B404(1 << slot)
			match.NetList.ResetAll()
			if _, got, _, _ := q.ReadRateControl_4E5630(slot); got != tc.threshold {
				t.Errorf("retry threshold = %d, want %d", got, tc.threshold)
			}
			if !match.NetList.AddToMsgListCli(slot, netlist.Kind1, ray) || q.Queue_4E5030(int(slot), important, nil, 1, server.ImportantPacketUnsequenced) != 1 {
				t.Fatal("could not queue sentry and important packets")
			}
			var packet [64]byte
			n := match.writeServerUpdate_4DF630(updateStreamTestRecipient{index: slot}, packet[:])
			if !bytes.Equal(packet[:n], tc.want) {
				t.Errorf("frame %d sent %x, want %x", tc.frame, packet[:n], tc.want)
			}
		})
	}
}

func TestMapConnectionQualityChangesOnlyItsMatch_40A6D0(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	handles.InitHigh()
	t.Cleanup(handles.Release)
	previousServer, previousExec := noxServer, legacy.ExecConsoleCmd
	previousMode, previousRate, previousType := legacy.InternetGameFlag_85B7B0(), legacy.ServerUpdateRate_40A6C0(), legacy.ServerConnectionType_5D53A0()
	active, match := newObserverTestWorld(t), newObserverTestWorld(t)
	noxServer = active
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	defer func() {
		legacy.SetInternetGameFlag_85B7B0(previousMode)
		legacy.SetServerUpdateRate_40A6D0(int(previousRate))
		legacy.SetServerConnectionType_5D53A0(previousType)
		noxServer, legacy.ExecConsoleCmd = previousServer, previousExec
	}()
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	legacy.SetInternetGameFlag_85B7B0(0)
	legacy.SetServerUpdateRate_40A6D0(2)
	legacy.SetServerConnectionType_5D53A0(1)
	match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena | noxflags.GameInitialMapLoaded
	const oldRate = 4
	match.ServerUpdateRate_588278 = oldRate
	notifications := 0
	match.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequenceMode int) int {
		notifications++
		if recipient != 159 || !bytes.Equal(packet, []byte{0xEC, oldRate}) || related != nil || remove != 1 || sequenceMode != server.ImportantPacketSequenced ||
			match.ServerUpdateRate_588278 != oldRate || match.InternetGameFlag_85B7B0 != 1 || match.ServerConnectionType_5D53A0 != 0 {
			t.Errorf("rate change announcement = %d/%x/%p/%d/%d, interval = %d", recipient, packet, related, remove, sequenceMode, match.ServerUpdateRate_588278)
		}
		return 1
	}
	c, _ := consoleCommandTestConsole(t)
	executed := 0
	legacy.ExecConsoleCmd = func(ctx context.Context, text string) bool {
		executed++
		if !c.Exec(console.AsServer(ctx), text) {
			t.Fatalf("could not execute connection quality rule %q", text)
		}
		return true
	}
	mapFile := filepath.Join(t.TempDir(), "cadence.map")
	if err := os.WriteFile(filepath.Join(filepath.Dir(mapFile), "cadence.rul"), []byte("[COMMON]\nset quality modem\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	legacy.LoadMapRulesInWorld_4D0550(match, mapFile)
	legacy.LoadMapRulesInWorld_4D0550(match, mapFile)
	if executed != 2 || notifications != 1 || match.ServerUpdateRate_588278 != 3 ||
		match.InternetGameFlag_85B7B0 != 1 || match.ServerConnectionType_5D53A0 != 4 {
		t.Errorf("match rule runs = %d, announcements = %d, quality = %d/%d/%d", executed, notifications, match.InternetGameFlag_85B7B0, match.ServerUpdateRate_588278, match.ServerConnectionType_5D53A0)
	}
	if legacy.InternetGameFlag_85B7B0() != 0 || legacy.ServerUpdateRate_40A6C0() != 2 || legacy.ServerConnectionType_5D53A0() != 1 {
		t.Fatal("match rule changed the active app's quality")
	}
}
