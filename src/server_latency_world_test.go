package opennox

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMatchLatencyReportsUseTheMatchClockAndPlayerSamples(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	oldServer, oldLatency := noxServer, legacy.PlayerLatency_554240
	lastReport := memmap.PtrUint64(0x5D4594, lastLatencyReportTickOffset_74E728)
	oldReport, oldPending := *lastReport, legacy.LatencyCompensationReportPending_40A6B0()
	t.Cleanup(func() {
		noxServer, legacy.PlayerLatency_554240, *lastReport = oldServer, oldLatency, oldReport
		legacy.SetLatencyCompensationReportPending_40A6A0(oldPending)
	})
	*lastReport = 0
	const host = server.HostPlayerIndex
	const remote ntype.PlayerInd = 4
	newMatch := func(code uint32, delay uint32) *Server {
		t.Helper()
		s := &Server{Server: server.New(nil, nil, strman.New())}
		t.Cleanup(s.Server.Close)
		s.NetList.Init()
		t.Cleanup(s.NetList.Free)
		for i, slot := range [...]ntype.PlayerInd{host, remote} {
			player := s.Players.ByIndRaw(slot)
			player.Active, player.PlayerInd, player.NetCodeVal = 1, byte(slot), code+uint32(i)
		}
		published := s.PublishedSettings_62F0D0()
		published.SetLatencyMode(server.LatencyCompensationFixed)
		published.SetLatencyDelay(delay)
		s.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
		return s
	}
	active, other := newMatch(0x1234, 0x468a), newMatch(0x4321, 0x3579)
	noxServer = active
	t.Cleanup(noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360))
	legacy.PlayerLatency_554240 = func(ind ntype.PlayerInd) int {
		if ind != host {
			return 0
		}
		return int(active.PublishedSettings_62F0D0().LatencyDelay())
	}
	check := func(s *Server, want []byte) {
		t.Helper()
		for _, slot := range [...]ntype.PlayerInd{host, remote} {
			if got := s.NetList.CopyPacketsA(slot, netlist.Kind1); !bytes.Equal(got, want) {
				t.Errorf("match %p player %d latency packet = %x, want %x", s, slot, got, want)
			}
		}
	}
	a := []byte{0xd7, 0x34, 0x12, 0x8a, 0x46}
	b := []byte{0xd7, 0x21, 0x43, 0x79, 0x35}
	legacy.SetLatencyCompensationReportPending_40A6A0(1)
	other.updateServerMatch_4D2DA0(500)
	check(active, nil)
	check(other, nil)
	if got := legacy.LatencyCompensationReportPending_40A6B0(); got != 1 {
		t.Errorf("another match consumed the active compensation notice, pending = %d", got)
	}
	other.updateServerMatch_4D2DA0(501)
	check(active, nil)
	check(other, b)
	if *lastReport != 0 {
		t.Errorf("secondary match changed the active report clock to %d", *lastReport)
	}
	// An invalid compensation mode emits no notice but preserves the active
	// request handling and clears the pending word in the original order.
	active.PublishedSettings_62F0D0().SetLatencyMode(server.LatencyCompensationMode(0xff))
	active.updateServerMatch_4D2DA0(501)
	check(active, a)
	check(other, nil)
	if *lastReport != 501 || legacy.LatencyCompensationReportPending_40A6B0() != 0 {
		t.Error("active match did not update its report clock and clear the pending notice")
	}
	other.updateServerMatch_4D2DA0(1001)
	check(other, nil)
	noxflags.SetGame(noxflags.GameRoundEnded)
	other.updateServerMatch_4D2DA0(1002)
	check(other, b)
	check(active, nil)
	other.GameFlags.Flags_5D53A4 |= noxflags.GameRoundEnded
	other.updateServerMatch_4D2DA0(1503)
	check(other, nil)
}
