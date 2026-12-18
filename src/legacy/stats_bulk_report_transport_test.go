package legacy

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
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
		got := wolGameresEndpoint(&host[0], &port) != 0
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
	select {
	case <-wolGameresUpload.done:
	case <-time.After(5 * time.Second):
		t.Fatal("Gameres upload remained active after closing the socket")
	}
	PumpWOLNetUtil_40DF90()
	if wolGameresUpload != nil {
		t.Fatal("NetUtil pump did not release the Gameres slot")
	}
}

func TestWOLStatsPumpReleasesExpiredUploadWhileWorkerIsPending(t *testing.T) {
	t.Cleanup(CancelWOLGameresUpload)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	deadline := time.Now().Add(-time.Second)
	workerDone := make(chan struct{})
	req := &wolGameresRequest{deadline: deadline, cancel: cancel, done: workerDone}
	wolGameresUpload = req

	if req.finished(deadline.Add(-time.Microsecond)) || req.finished(deadline) {
		t.Fatal("NetUtil expired an unfinished report before its deadline had passed")
	}
	if !req.finished(deadline.Add(time.Microsecond)) {
		t.Fatal("NetUtil still waited for the worker after the deadline")
	}

	PumpWOLNetUtil_40DF90()
	if wolGameresUpload != nil || ctx.Err() != context.Canceled {
		t.Fatal("NetUtil did not release and cancel the expired report")
	}
}

func testGameresEndpoint(title, host string, port int) *wolServiceEntry {
	entry := &wolServiceEntry{}
	copy(entry.Kind[:], "GAM")
	copy(entry.Title[:], title)
	copy(entry.Args[:], fmt.Sprintf("results;%s;%d", host, port))
	return entry
}
