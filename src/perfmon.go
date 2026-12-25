package opennox

import (
	"time"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/log"
	"github.com/opennox/libs/platform"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

var (
	noxPerfmon = newPerfmon()
	bandLog    = log.New("bandwidth")
)

func newPerfmon() *Perfmon {
	return &Perfmon{nextCnt: 10, logger: bandLog}
}

type clientNetworkDiagnostics struct {
	lastServerDatagramBytes_69B7F4  int           // GAME.EXE 0043C86A records the callback's byte count.
	serverFrameGapCount_853BA8      int32         // GAME.EXE 0048EBD4 adds the frame gap and 004942AA counts a rejection.
	rejectedServerTimestamps_85B474 int32         // GAME.EXE 004942B0 increments it and 0043677D reads it for LatePackets.
	clientRoundTripTime_85298C      time.Duration // GAME.EXE 0043C8A2 stores the ping callback in milliseconds.
}

type clientNetworkGraphs struct {
	bandwidthHistory_69A938 [128]int32
	bandwidthIndex_69AB38   int
	pingHistory_69B144      [128]int32
	pingIndex_69B344        int
}

type Perfmon struct {
	enabled      bool
	nextCnt      uint
	cnt          uint
	prevTicks    time.Duration
	transfer     [common.MaxPlayers]uint32
	transferTick [common.MaxPlayers]time.Duration

	logger      *log.Logger
	loggerHdr   bool
	logBandLast time.Duration

	profInd int

	profClient     time.Duration
	profClientHist [128]int

	profServer     time.Duration
	profServerHist [128]int

	fps        int
	fpsInd     int
	fpsHistory [128]int
}

func (m *Perfmon) Toggle() {
	m.enabled = !m.enabled
}

// sampleFPS_4365DF follows GAME.EXE's ten-frame millisecond sampling.
func (m *Perfmon) sampleFPS_4365DF(clock func() time.Duration) {
	if m.cnt < m.nextCnt {
		return
	}
	sampleAt := m.nextCnt
	m.nextCnt = m.cnt + 10
	ticks := clock()
	elapsed := (ticks - m.prevTicks) / time.Millisecond
	if elapsed == 0 {
		// At 00436607 the original divides by zero when the clock stays
		// in the same millisecond. Keep this sample due for the next frame.
		m.nextCnt = sampleAt
		return
	}
	m.fps = int(10000 / uint64(elapsed))
	m.prevTicks = ticks
}

func (m *Perfmon) LogBandwidth(s *Server, nets netlib.Streams) {
	ticks := platform.Ticks()
	if ticks-m.logBandLast <= time.Second {
		return
	}
	m.logBandLast = ticks

	if !m.loggerHdr {
		m.loggerHdr = true
		m.logger.Print("Player,\tBPS, Frame, Threshold, Resend Interval, Resends Per Update, Sleep Interval\n\n")
	}
	m.logger.Print("\n")
	important := s.ImportantPackets()
	for _, pl := range s.Players.List() {
		d := importantBandwidthData(important, pl.PlayerIndex())
		frame := s.Frame()
		var bps uint32
		if pl.Index() == server.HostPlayerIndex {
			bps = m.TransferStats(nets.HostStream())
		} else {
			bps = m.TransferStats(nets.StreamByPlayerInd(pl.PlayerIndex()))
		}
		m.logger.Printf("%s, %d, %d, %d, %d, %d\n", pl.Name(), bps, frame, d.th, d.ri, d.rpu)
	}
}

type playerBandData struct {
	rpu, ri, th uint32
}

func importantBandwidthData(queue *legacy.ImportantPacketQueue, ind ntype.PlayerInd) playerBandData {
	_, threshold, resendInterval, resendsPerUpdate := queue.ReadRateControl_4E5630(ind)
	return playerBandData{
		rpu: resendsPerUpdate,
		ri:  resendInterval,
		th:  threshold,
	}
}

func (m *Perfmon) TransferStats(conn netlib.StreamStats) uint32 {
	ticks := platform.Ticks()
	var ri int
	if conn.IsHost() {
		ri = 0
	} else {
		ri = int(conn.Player()) - 1
	}
	prev := m.transferTick[ri]
	if ticks < prev+time.Second {
		return m.transfer[ri]
	}
	m.transferTick[ri] = ticks
	stat := conn.TransferStats()
	m.transfer[ri] = stat
	return stat
}

func (c *Client) networkPacketSize() int {
	if !noxflags.HasGame(noxflags.GameHost) {
		// GAME.EXE 0043C788 reads the size of the last server datagram.
		return c.networkDiagnostics.lastServerDatagramBytes_69B7F4
	}
	l := c.srv.NetList
	return l.ByInd(server.HostPlayerIndex, netlist.Kind1).Size() + l.ByInd(server.HostPlayerIndex, netlist.Kind2).Size()
}

func (m *Perfmon) startProfileClient() func() {
	start := platform.Ticks()
	return func() {
		m.profClient = platform.Ticks() - start
	}
}

func (m *Perfmon) startProfileServer() func() {
	start := platform.Ticks()
	return func() {
		m.profServer = platform.Ticks() - start
	}
}
