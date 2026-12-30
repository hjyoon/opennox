package legacy

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"testing"
	"time"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestWOLStatsResultsServiceSelection(t *testing.T) {
	oldFlags, oldEndpoints := noxflags.GetGame(), wolServiceList_656EAC
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		wolServiceList_656EAC = oldEndpoints
	})
	wolServiceList_656EAC = testGameresEndpoint("Gameres server", "arena.invalid", 8484)
	wolServiceList_656EAC.Next = testGameresEndpoint("Quest gameres server", "quest.invalid", 8485)

	for _, tc := range []struct {
		flags noxflags.GameFlag
		host  string
		port  uint16
	}{
		{0, "", 0},
		{noxflags.GameModeCoop, "", 0},
		{noxflags.GameOnline, "arena.invalid", 8484},
		{noxflags.GameOnline | noxflags.GameModeArena, "arena.invalid", 8484},
		{noxflags.GameModeQuest, "quest.invalid", 8485},
		{noxflags.GameModeQuest | noxflags.GameOnline, "quest.invalid", 8485},
	} {
		noxflags.ResetGame()
		noxflags.SetGame(tc.flags)
		var host [128]byte
		var port uint16
		got := wolGameresEndpoint_420360(&host[0], &port) != 0
		if got != (tc.host != "") || alloc.GoStringS(host[:]) != tc.host || port != tc.port {
			t.Errorf("flags %#x resolved %s:%d (%t), want %s:%d", tc.flags, alloc.GoStringS(host[:]), port, got, tc.host, tc.port)
		}
	}
}

func TestWOLStatsReportSendsEnvelopeAndRejectsConcurrentUpload(t *testing.T) {
	oldFlags, oldEndpoints := noxflags.GetGame(), wolServiceList_656EAC
	t.Cleanup(func() {
		CancelWOLGameresUpload()
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		wolServiceList_656EAC = oldEndpoints
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameOnline | noxflags.GameModeArena)

	deadline := time.Now().Add(5 * time.Second)
	relay, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer relay.Close()
	if err := relay.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}

	var fields statsFields
	fields.addString("GNAM", "A local Westwood results test")
	fields.addUint32("IDNO", 235142)
	var length uint32
	plain := fields.packet(&length)
	wolServiceList_656EAC = nil
	if result := encodeStatsReportNative(plain, &length); result != 1 || length < 12 || length == ^uint32(1) || wolGameresUpload != nil {
		t.Fatalf("without a Gameres endpoint: result %d, length %d", result, length)
	}
	wolServiceList_656EAC = testGameresEndpoint("Gameres server", "127.0.0.1", relay.Addr().(*net.TCPAddr).Port)
	if result := encodeStatsReportNative(plain, &length); result != 1 || wolGameresUpload == nil {
		t.Fatal("failed to enqueue Gameres report")
	}
	packetSize := length
	if result := encodeStatsReportNative(plain, &length); result != 0 {
		t.Fatal("busy Gameres socket accepted a second report")
	}
	conn, err := relay.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetReadDeadline(time.Now().Add(25 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	var oneByte [1]byte
	if n, err := conn.Read(oneByte[:]); n != 0 || !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("Gameres wrote before the NetUtil pump: n = %d, err = %v", n, err)
	}
	PumpWOLNetUtil_40DF90()
	if wolGameresUpload != nil {
		t.Fatal("one NetUtil pump did not release the ready Gameres slot")
	}
	if err := conn.SetReadDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	packet, err := io.ReadAll(conn)
	if err != nil {
		t.Fatal(err)
	}
	if got := uint32(len(packet)); got != packetSize || got < 12 ||
		binary.BigEndian.Uint16(packet[:2]) != uint16(packetSize) || binary.BigEndian.Uint16(packet[8:10]) != 20 {
		t.Fatalf("invalid Gameres envelope %x, want a %d-byte binary field", packet, packetSize)
	}
	const finalWire = "\x00\x1c\x00\x00CNTL\x00\x14\x00\x0dFinal fixture\x00\x00\x00"
	finalPacket := []byte(finalWire)
	if !startWOLGameresUpload_40DEA0(relay.Addr().String(), finalPacket) {
		t.Fatal("Gameres did not accept the next report after one pump")
	}
	clear(finalPacket)
	finalConn, err := relay.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	defer finalConn.Close()
	PumpWOLNetUtil_40DF90()
	if err := finalConn.SetReadDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	final, err := io.ReadAll(finalConn)
	if err != nil || string(final) != finalWire {
		t.Fatalf("second report = %x (%v), want %x", final, err, finalWire)
	}
}

func TestWOLStatsPumpReleasesExpiredLookup(t *testing.T) {
	t.Cleanup(CancelWOLGameresUpload)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	deadline := time.Now().Add(-time.Second)
	req := &wolGameresRequest{
		wolNetUtilConnection: wolNetUtilConnection{cancelLookup: cancel, lookup: make(chan netip.Addr)},
		deadline:             deadline,
	}
	wolGameresUpload = req

	if req.advance(deadline.Add(-time.Microsecond)) || req.advance(deadline) {
		t.Fatal("NetUtil expired an unfinished report before its deadline had passed")
	}
	if !req.advance(deadline.Add(time.Microsecond)) {
		t.Fatal("NetUtil still waited for the worker after the deadline")
	}

	PumpWOLNetUtil_40DF90()
	if wolGameresUpload != nil || ctx.Err() != context.Canceled {
		t.Fatal("NetUtil did not release and cancel the expired report")
	}
}

func TestWOLStatsPumpDefersNewConnectionAndRetainsUnsentBytes(t *testing.T) {
	now := time.Now()
	socket := &testGameresSocket{connectsImmediately: true}
	req := &wolGameresRequest{
		wolNetUtilConnection: wolNetUtilConnection{socket: socket},
		deadline:             now.Add(wolGameresTimeout),
		packet:               []byte("first report"),
	}
	if req.advance(now) || socket.connects != 1 || len(socket.sent) != 0 {
		t.Fatal("NetUtil wrote during the pump that completed the connection")
	}

	socket.budget = 4
	if req.advance(now) || string(socket.sent) != "firs" || string(req.packet) != "t report" {
		t.Fatalf("after partial send: wrote %q, remaining %q", socket.sent, req.packet)
	}

	socket.budget = 32
	if !req.advance(now) || string(socket.sent) != "first report" {
		t.Fatalf("after resuming: wrote %q, remaining %q", socket.sent, req.packet)
	}
}

func TestWOLStatsPumpRetriesConnectingSocketAtNativeInterval(t *testing.T) {
	now := time.Now()
	socket := &testGameresSocket{}
	req := &wolGameresRequest{
		wolNetUtilConnection: wolNetUtilConnection{socket: socket},
		deadline:             now.Add(wolGameresTimeout),
	}
	req.connect()
	firstRetry := now.Add(time.Microsecond)
	for _, step := range []struct {
		at       time.Time
		connects int
	}{
		{firstRetry, 2},
		{firstRetry.Add(wolNetUtilConnectInterval - time.Microsecond), 2},
		{firstRetry.Add(wolNetUtilConnectInterval), 3},
	} {
		if req.advance(step.at) || socket.connects != step.connects {
			t.Fatalf("after %v: connect calls = %d, want %d", step.at.Sub(now), socket.connects, step.connects)
		}
	}
}

type testGameresSocket struct {
	connectsImmediately bool
	connects            int
	budget              int
	sent                []byte
}

func (s *testGameresSocket) connect(netip.AddrPort) (bool, error) {
	s.connects++
	return s.connectsImmediately, nil
}

func (*testGameresSocket) ready() bool              { return false }
func (*testGameresSocket) read([]byte) (int, error) { return 0, nil }
func (*testGameresSocket) close()                   {}

func (s *testGameresSocket) write(packet []byte) (int, error) {
	n := min(len(packet), s.budget)
	s.sent = append(s.sent, packet[:n]...)
	s.budget -= n
	return n, nil
}

func testGameresEndpoint(title, host string, port int) *wolServiceEntry {
	entry := &wolServiceEntry{}
	copy(entry.Kind[:], "GAM")
	copy(entry.Title[:], title)
	copy(entry.Args[:], fmt.Sprintf("results;%s;%d", host, port))
	return entry
}
