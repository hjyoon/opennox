package netstr

import (
	"bytes"
	"encoding/binary"
	"net"
	"net/netip"
	"runtime"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/common/ntype"
)

// These tests exercise production sendJoinPingProbe_5522E0, processJoinPong_553588 through RecvLoop, and
// ProcessStats with real owned loopback UDP. Only pending-slot setup and the
// existing Now service are controlled; this is not authentication, gameplay,
// a separate-process join, or execution of the original game.
type processStatsWriteR294 struct {
	to   netip.AddrPort
	data []byte
	n    int
	err  error
}

type processStatsSocketR294 struct {
	*net.UDPConn
	writes []processStatsWriteR294
}

func (pc *processStatsSocketR294) WriteTo(data []byte, addr net.Addr) (int, error) {
	n, err := pc.UDPConn.WriteTo(data, addr)
	pc.writes = append(pc.writes, processStatsWriteR294{to: GetAddr(addr), data: append([]byte(nil), data...), n: n, err: err})
	return n, err
}

type processStatsFixtureR294 struct {
	g                             *Streams
	listener                      Server
	pc                            *processStatsSocketR294
	peer, decoy                   *net.UDPConn
	endpoint, peerAddr, decoyAddr netip.AddrPort
	now                           time.Duration
}

func newProcessStatsFixtureR294(t *testing.T) *processStatsFixtureR294 {
	t.Helper()
	if maxStructs != 128 {
		t.Fatal("literal protocol slot matrix requires exactly128 pending records")
	}
	open := func() *net.UDPConn {
		t.Helper()
		pc, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = pc.Close() })
		return pc
	}
	f := &processStatsFixtureR294{now: 5 * time.Second}
	f.pc = &processStatsSocketR294{UDPConn: open()}
	f.peer, f.decoy = open(), open()
	f.endpoint = f.pc.LocalAddr().(*net.UDPAddr).AddrPort()
	f.peerAddr = f.peer.LocalAddr().(*net.UDPAddr).AddrPort()
	f.decoyAddr = f.decoy.LocalAddr().(*net.UDPAddr).AddrPort()
	if f.peerAddr == f.decoyAddr {
		t.Fatal("owned target and canary endpoints must differ")
	}
	f.g = NewStreams(func() uint32 { return 1 })
	f.g.IsHost = func() bool { return true }
	f.g.GetMaxPlayers = func() int { return 4 }
	f.g.Now = func() time.Duration { return f.now }
	f.g.Debug = false // local only: earlier legacy tests leave global DebugSockets enabled
	f.g.Xor = false
	f.g.MaxPacketLoss = 3
	// A real ephemeral socket is attached to the same listener stream shape
	// Listen constructs. No fake transport or protocol callback is installed.
	ns := f.g.newStreamAt(0, -1, &Options{BufferSize: 2048})
	ns.pc = f.pc
	ns.data2hdr()[0] = 0
	f.listener = Server{Conn: ns}
	f.g.lis = f.listener
	return f
}

func (f *processStatsFixtureR294) resetSlots(slot int, selected joinPingProbe) {
	f.pc.writes = nil
	f.now = 5 * time.Second
	for i := range f.g.joinProbes {
		f.g.joinProbes[i] = joinPingProbe{active: false, lostSamples: uint8(i % 4), nextSample: uint8(i % 10), addr: f.decoyAddr,
			samples: [10]time.Duration{1, 2, 3, 4, 5, 6, 7, 8, 9, time.Duration(i + 10)}, lastPingSentAt: time.Duration(i + 1)}
	}
	selected.addr = f.peerAddr
	f.g.joinProbes[slot] = selected
}

// Verify both the attempted destination and the ACTUAL resulting datagram.
// On the unfixed code a valid decoy endpoint makes wrong-slot delivery directly
// observable without hundreds of expected timeouts or an invalid-address send.
func (f *processStatsFixtureR294) checkDatagram(t *testing.T, index int, wantTo netip.AddrPort, want []byte) {
	t.Helper()
	if index >= len(f.pc.writes) {
		t.Fatalf("missing UDP write %d; have %d", index, len(f.pc.writes))
	}
	w := f.pc.writes[index]
	if w.err != nil || w.n != len(w.data) {
		t.Fatalf("UDP write %d: n=%d payload=%x err=%v", index, w.n, w.data, w.err)
	}
	if w.to != wantTo || !bytes.Equal(w.data, want) {
		t.Errorf("UDP write %d destination=%s payload=%x, want %s/%x", index, w.to, w.data, wantTo, want)
	}
	var receiver *net.UDPConn
	switch w.to {
	case f.peerAddr:
		receiver = f.peer
	case f.decoyAddr:
		receiver = f.decoy
	default:
		t.Fatalf("UDP write escaped the two owned endpoints: %s", w.to)
	}
	if err := receiver.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	// One byte of headroom also detects a longer datagram with a matching prefix.
	packet := make([]byte, len(want)+1)
	n, from, err := receiver.ReadFromUDP(packet)
	if err != nil {
		t.Fatal(err)
	}
	if from.AddrPort() != f.endpoint || !bytes.Equal(packet[:n], w.data) || !bytes.Equal(packet[:n], want) {
		t.Errorf("actual UDP write %d from=%s payload=%x, want source=%s payload=%x", index, from, packet[:n], f.endpoint, want)
	}
}

func checkProcessStatsSlotsR294(t *testing.T, got, want [maxStructs]joinPingProbe) {
	t.Helper()
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("pending slot %d changed unexpectedly: got=%+v want=%+v", i, got[i], want[i])
		}
	}
}

func TestJoinPingProbeSequence(t *testing.T) {
	for _, sequence := range []byte{0, 0x36, 0x80, 0xff} {
		f := newProcessStatsFixtureR294(t)
		f.listener.onJoin = func(request *noxnet.MsgServerTryJoin, _ bool, _ func(ntype.PlayerInd) bool) netmsg.Message {
			if request.PlayerName != "Local player" {
				t.Fatalf("unexpected join request: %+v", request)
			}
			return nil
		}
		request := &noxnet.MsgServerTryJoin{PlayerName: "Local player", Version: 0x1039a}
		packet, err := netmsg.Append([]byte{anyID, sequence}, request)
		if err != nil {
			t.Fatal(err)
		}
		send := func(packet []byte) {
			t.Helper()
			if _, err := f.peer.WriteToUDPAddrPort(packet, f.endpoint); err != nil {
				t.Fatal(err)
			}
			deadline := time.Now().Add(time.Second)
			for f.listener.RecvLoop(false) < 0 {
				if time.Now().After(deadline) {
					t.Fatalf("server did not receive %x", packet)
				}
				runtime.Gosched()
			}
		}
		send(packet)
		f.checkDatagram(t, 0, f.peerAddr, []byte{0, sequence, 16, 0, 0x88, 0x13, 0, 0})
		f.now += 20 * time.Millisecond
		send([]byte{0, sequence, 18, 0, 0x88, 0x13, 0, 0})
		f.checkDatagram(t, 1, f.peerAddr, []byte{2, 0, 16, 1, 0x9c, 0x13, 0, 0})
	}
}

func TestProcessStatsAverageRecipientAllSlotsR294(t *testing.T) {
	// Literal existing 8-byte MSG_SERVER_PING packets: 5000..5180ms,
	// 20ms between actual PONGs, producing TEN strictly positive samples.
	// No cnt==0, arithmetic-wrap, sign-policy or packet-loss policy is added.
	pings := [10][8]byte{
		{0, 0, 0x10, 0, 0x88, 0x13, 0, 0}, {2, 0, 0x10, 1, 0x9c, 0x13, 0, 0},
		{2, 0, 0x10, 2, 0xb0, 0x13, 0, 0}, {2, 0, 0x10, 3, 0xc4, 0x13, 0, 0},
		{2, 0, 0x10, 4, 0xd8, 0x13, 0, 0}, {2, 0, 0x10, 5, 0xec, 0x13, 0, 0},
		{2, 0, 0x10, 6, 0, 0x14, 0, 0}, {2, 0, 0x10, 7, 0x14, 0x14, 0, 0},
		{2, 0, 0x10, 8, 0x28, 0x14, 0, 0}, {2, 0, 0x10, 9, 0x3c, 0x14, 0, 0},
	}
	cases := []struct {
		name     string
		min, max time.Duration
		packets  [][]byte
	}{
		{"accept-inclusive-equality", 20 * time.Millisecond, 20 * time.Millisecond, [][]byte{{0, 0, 0x14}}},
		{"low-error-then-OK", 21 * time.Millisecond, -1, [][]byte{{0, 0, 0x13, 0}, {0, 0, 0x14}}},
		{"high-error-then-OK", -1, 19 * time.Millisecond, [][]byte{{0, 0, 0x13, 1}, {0, 0, 0x14}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newProcessStatsFixtureR294(t)
			for slot := 0; slot < 128; slot++ {
				f.resetSlots(slot, joinPingProbe{active: true})
				if _, err := f.g.sendJoinPingProbe_5522E0(slot); err != nil {
					t.Fatal(err)
				}
				for i, ping := range pings {
					if len(f.pc.writes) != i+1 {
						t.Fatalf("slot %d ping %d writes=%d", slot, i, len(f.pc.writes))
					}
					f.checkDatagram(t, i, f.peerAddr, ping[:])
					pong := ping
					pong[2] = 0x12
					f.now += 20 * time.Millisecond
					if n, err := f.peer.WriteToUDP(pong[:], net.UDPAddrFromAddrPort(f.endpoint)); err != nil || n != len(pong) {
						t.Fatalf("slot %d pong %d write=%d/%d err=%v", slot, i, n, len(pong), err)
					}
					deadline := time.Now().Add(2 * time.Second)
					for f.g.joinProbes[slot].nextSample == uint8(i) && time.Now().Before(deadline) {
						f.listener.RecvLoop(false)
						runtime.Gosched()
					}
					if f.g.joinProbes[slot].nextSample != uint8(i+1) {
						t.Fatalf("slot %d real PONG %d did not reach production decoder", slot, i)
					}
				}
				if len(f.pc.writes) != 10 {
					t.Fatalf("slot %d ten positive PONGs produced %d ping writes", slot, len(f.pc.writes))
				}
				positive := [10]time.Duration{20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond}
				if f.g.joinProbes[slot].samples != positive || !f.g.joinProbes[slot].active {
					t.Fatalf("slot %d did not reach complete active ten-positive-sample state", slot)
				}
				before := f.g.joinProbes
				want := before
				want[slot].active = false
				f.g.ProcessStats(tc.min, tc.max)
				if len(f.pc.writes) != 10+len(tc.packets) {
					t.Fatalf("slot %d completion writes=%d want=%d", slot, len(f.pc.writes)-10, len(tc.packets))
				}
				for i, packet := range tc.packets {
					f.checkDatagram(t, 10+i, f.peerAddr, packet)
				}
				checkProcessStatsSlotsR294(t, f.g.joinProbes, want)
			}
			t.Log("all literal pending slots 0..127 completed ten actual UDP PONGs; response destination/order and all 128 slot records checked")
		})
	}
}

func TestJoinPingPongUsesWrappingMillisecondClock(t *testing.T) {
	g := NewStreams(func() uint32 { return 1 })
	addr := netip.MustParseAddrPort("127.0.0.1:18590")
	for _, tc := range []struct {
		name      string
		sent      uint32
		now, want time.Duration
	}{
		{"clock-wrap", 0xfffffffb, ((1<<32)+15)*time.Millisecond + 500*time.Microsecond, 20 * time.Millisecond},
		{"low-token-after-wrap", 4, ((1<<32)+19)*time.Millisecond + 500*time.Microsecond, 15 * time.Millisecond},
		{"same-millisecond", 1234, 1234*time.Millisecond + 900*time.Microsecond, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g.Now = func() time.Duration { return tc.now }
			g.joinProbes[0] = joinPingProbe{active: true, addr: addr, nextSample: 9}
			var packet [8]byte
			packet[3] = 9
			binary.LittleEndian.PutUint32(packet[4:], tc.sent)
			if n := g.processJoinPong_553588(nil, packet[:], addr); n != 0 {
				t.Fatalf("last PONG issued another probe of %d bytes", n)
			}
			if got := g.joinProbes[0].samples[9]; got != tc.want {
				t.Fatalf("sample = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestJoinPingZeroMillisecondSamplesComplete(t *testing.T) {
	f := newProcessStatsFixtureR294(t)
	f.resetSlots(0, joinPingProbe{active: true, nextSample: 10})
	f.g.ProcessStats(0, 0)
	if len(f.pc.writes) != 1 || f.g.joinProbes[0].active {
		t.Fatal("a complete zero-millisecond probe did not retire with one response")
	}
	f.checkDatagram(t, 0, f.peerAddr, []byte{0, 0, 0x14})
}

func TestJoinPingTimeoutWaitsForTheNextMillisecond(t *testing.T) {
	f := newProcessStatsFixtureR294(t)
	f.resetSlots(0, joinPingProbe{active: true, nextSample: 1, lastPingSentAt: 3 * time.Second})
	f.now += 500 * time.Microsecond
	f.g.ProcessStats(-1, -1)
	if len(f.pc.writes) != 0 || f.g.joinProbes[0].nextSample != 1 {
		t.Fatal("probe expired at the inclusive 2000ms boundary")
	}
	f.now += 500 * time.Microsecond
	f.g.ProcessStats(-1, -1)
	if len(f.pc.writes) != 1 || f.g.joinProbes[0].nextSample != 2 {
		t.Fatal("probe did not retry in the next millisecond")
	}
	f.checkDatagram(t, 0, f.peerAddr, []byte{0, 0, 0x10, 2, 0x89, 0x13, 0, 0})
}

func TestProcessStatsSiblingBranchesR294(t *testing.T) {
	cases := []struct {
		name     string
		selected joinPingProbe
		packets  [][]byte
		change   func(*joinPingProbe)
	}{
		{"inactive-complete", joinPingProbe{nextSample: 10, lastPingSentAt: 3 * time.Second}, nil, func(*joinPingProbe) {}},
		{"pending-exact-two-seconds", joinPingProbe{active: true, nextSample: 3, lostSamples: 1, lastPingSentAt: 3 * time.Second}, nil, func(*joinPingProbe) {}},
		{"pending-before-two-seconds", joinPingProbe{active: true, nextSample: 9, lostSamples: 3, lastPingSentAt: 3*time.Second + time.Nanosecond}, nil, func(*joinPingProbe) {}},
		{"timeout-retry-under-limit", joinPingProbe{active: true, nextSample: 3, lostSamples: 1, lastPingSentAt: 3*time.Second - time.Nanosecond}, [][]byte{{0, 0, 0x10, 4, 0x88, 0x13, 0, 0}}, func(s *joinPingProbe) {
			s.samples[3] = -1
			s.lostSamples = 2
			s.nextSample = 4
			s.lastPingSentAt = 5 * time.Second
		}},
		{"timeout-retry-equal-limit", joinPingProbe{active: true, nextSample: 4, lostSamples: 2, lastPingSentAt: 3*time.Second - time.Nanosecond}, [][]byte{{0, 0, 0x10, 5, 0x88, 0x13, 0, 0}}, func(s *joinPingProbe) {
			s.samples[4] = -1
			s.lostSamples = 3
			s.nextSample = 5
			s.lastPingSentAt = 5 * time.Second
		}},
		{"timeout-crosses-loss-limit", joinPingProbe{active: true, nextSample: 4, lostSamples: 3, lastPingSentAt: 3*time.Second - time.Nanosecond}, [][]byte{{0, 0, 0x13, 1}}, func(s *joinPingProbe) { s.samples[4] = -1; s.lostSamples = 4; s.active = false }},
		{"complete-over-loss-limit", joinPingProbe{active: true, nextSample: 10, lostSamples: 4, lastPingSentAt: 3 * time.Second}, [][]byte{{0, 0, 0x13, 1}, {0, 0, 0x14}}, func(s *joinPingProbe) { s.active = false }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newProcessStatsFixtureR294(t)
			for _, slot := range []int{0, 10, 127} {
				f.resetSlots(slot, tc.selected)
				want := f.g.joinProbes
				tc.change(&want[slot])
				f.g.ProcessStats(20*time.Millisecond, 20*time.Millisecond)
				if len(f.pc.writes) != len(tc.packets) {
					t.Fatalf("slot %d packets=%d want=%d", slot, len(f.pc.writes), len(tc.packets))
				}
				for i, packet := range tc.packets {
					f.checkDatagram(t, i, f.peerAddr, packet)
				}
				checkProcessStatsSlotsR294(t, f.g.joinProbes, want)
			}
		})
	}
}

func TestProcessStatsIndependentCompletedSlotsR294(t *testing.T) {
	f := newProcessStatsFixtureR294(t)
	positive := [10]time.Duration{20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond}
	f.resetSlots(0, joinPingProbe{active: true, nextSample: 10, samples: positive})
	// Slot10 is deliberately inactive; overwriting the outer index must not
	// retire it or redirect the two unrelated completed peers to its address.
	f.g.joinProbes[127] = joinPingProbe{active: true, nextSample: 10, samples: positive, addr: f.decoyAddr, lastPingSentAt: 1}
	want := f.g.joinProbes
	want[0].active = false
	want[127].active = false
	f.g.ProcessStats(20*time.Millisecond, 20*time.Millisecond)
	if len(f.pc.writes) != 2 {
		t.Fatalf("independent completed peers produced %d writes, want2", len(f.pc.writes))
	}
	f.checkDatagram(t, 0, f.peerAddr, []byte{0, 0, 0x14})
	f.checkDatagram(t, 1, f.decoyAddr, []byte{0, 0, 0x14})
	checkProcessStatsSlotsR294(t, f.g.joinProbes, want)
	if f.g.joinProbes[10].active {
		t.Fatal("inactive slot10 changed")
	}
}
