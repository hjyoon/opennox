package opennox

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestImportantPacketsFollowTheOwningServer(t *testing.T) {
	const isolated = "OPENNOX_TEST_IMPORTANT_PACKET_WORLD"
	if os.Getenv(isolated) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestImportantPacketsFollowTheOwningServer$", "-test.timeout=45s")
		cmd.Env = append(os.Environ(), isolated+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated important packet test: %v\n%s", err, out)
		}
		return
	}
	legacy.InitBlobData()
	handles.InitHigh()
	t.Cleanup(handles.Release)
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameHost)
	legacy.SetServerUpdateRate_40A6D0(3)
	legacy.SetInternetGameFlag_85B7B0(0)
	const recipient = 7
	const recipientBit = 1 << recipient
	const pe32PoolOffset = 0x7528D8 - 0x5D4594
	newWorld := func(frame, tickRate uint32) *Server {
		s := NewServer(nil, nil, strman.New())
		t.Cleanup(s.Close)
		s.SetFrame(frame)
		s.SetTickRate(tickRate)
		s.NetList.Init()
		t.Cleanup(s.NetList.Free)
		player := s.Players.ResetInd(recipient)
		player.StatusFlags |= server.PlayerStatusMapReady
		update := &server.PlayerUpdateData{Player: player}
		player.PlayerUnit = &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
		return s
	}
	active, other := newWorld(101, 30), newWorld(728, 60)
	noxServer = active
	activeQueue, otherQueue := active.ImportantPackets(), other.ImportantPackets()
	activeQueue.Reset_4E4DE0()
	t.Cleanup(func() { activeQueue.Reset_4E4DE0() })
	activeQueue.SetRecipientMask_85B404(recipientBit)
	if got := otherQueue.RecipientMask_85B404(); got != 0 {
		t.Fatalf("new server already has recipients %#x", got)
	}
	otherQueue.SetRecipientMask_85B404(recipientBit | 1<<8)
	if got := *legacy.ImportantRecipientMaskPtr_85B404(); got != recipientBit {
		t.Fatalf("registering another server's recipient changed the PE32 mask to %#x", got)
	}
	for _, tc := range []struct {
		queue *legacy.ImportantPacketQueue
		fps   uint32
	}{{activeQueue, 30}, {otherQueue, 60}} {
		_, threshold, interval, resends := tc.queue.ReadRateControl_4E5630(recipient)
		if threshold != 2*tc.fps || interval != 2 || resends != 1 {
			t.Fatalf("%d FPS resend state = %d/%d/%d", tc.fps, threshold, interval, resends)
		}
	}

	queueReports := func(s *Server, code byte) {
		t.Helper()
		if got := s.QueueUnsequencedImportantPacket_4E5420(recipient, []byte{byte(netmsg.MSG_DESTROY_OBJECT), code, 0}, nil, 1); got != 1 {
			t.Fatal("could not queue destroy report")
		}
		s.ImportantPackets().SendFadeBeginPlayer(recipient, code == 11, false)
	}
	queueReports(active, 11)
	pe32Pool := memmap.Uint32(0x5D4594, pe32PoolOffset)
	queueReports(other, 22)
	if got := memmap.Uint32(0x5D4594, pe32PoolOffset); got != pe32Pool {
		t.Fatalf("allocating another server's queue changed the PE32 pool from %#x to %#x", pe32Pool, got)
	}
	expectPackets := func(s *Server, want []byte) {
		t.Helper()
		var buf [64]byte
		n := s.writeServerUpdate_4DF630(updateStreamTestRecipient{index: recipient}, buf[:])
		if !bytes.Equal(buf[:n], want) {
			t.Fatalf("frame %d sent %x, want %x", s.Frame(), buf[:n], want)
		}
	}
	const header = byte(netmsg.MSG_IMPORTANT)
	const destroy = byte(netmsg.MSG_DESTROY_OBJECT)
	const sequence = byte(netmsg.MSG_SEQ_IMPORTANT)
	const fade = byte(netmsg.MSG_FADE_BEGIN)
	activeReports := []byte{header, destroy, 11, 0, sequence, 0, 0, 3, fade, 1, 0}
	otherReports := []byte{header, destroy, 22, 0, sequence, 0, 0, 3, fade, 0, 0}
	expectPackets(other, otherReports)
	expectPackets(active, activeReports)

	ackPacket := func(frame uint32) []byte {
		return binary.LittleEndian.AppendUint32([]byte{byte(netmsg.MSG_IMPORTANT_ACK)}, frame)
	}
	player := other.Players.ByInd(ntype.PlayerInd(recipient))
	if ack := ackPacket(other.Frame()); !other.processClientPacket_51BAD0(recipient, ack) {
		t.Fatal("server did not consume the other server's acknowledgment")
	}
	// At 30 FPS, interval 2 and update rate 3, the first retry follows
	// twenty intervening flushes, with one retried packet per flush.
	for i := 0; i < 20; i++ {
		active.IncFrame()
		expectPackets(active, nil)
	}
	active.IncFrame()
	expectPackets(active, activeReports[:4])
	active.IncFrame()
	expectPackets(active, append([]byte{header}, activeReports[4:]...))
	for i := 0; i < 42; i++ {
		other.IncFrame()
		expectPackets(other, nil)
	}

	// Client acknowledgments also retire only the messages owned by that server.
	front := &Client{Client: &client.Client{Server: active.Server}, srv: active}
	noxClient = front
	legacy.SetClientConnectionWord_43C720(1)
	var timestamps clientDatagramTimestamps48EA70
	for _, frame := range []uint32{active.Frame() - 1, active.Frame()} {
		ack := ackPacket(frame)
		if used := front.decodeClientPacket_48EA70(recipient, netmsg.MSG_IMPORTANT_ACK, ack, &timestamps); used != len(ack) {
			t.Fatalf("client consumed %d bytes of an acknowledgment", used)
		}
	}
	for i := 0; i < 21; i++ {
		active.IncFrame()
		expectPackets(active, nil)
	}

	// Slot reuse and map cleanup do not reset another server's sequence.
	queueReports(other, 22)
	otherQueue.ClearRecipient_4E55F0(recipient)
	otherQueue.ResetPlayerCounter_4E4F30(player.PlayerIndex())
	queueReports(other, 22)
	otherQueue.PurgeObjectPackets_4E4F80()
	queueReports(active, 11)
	otherQueue.Reset_4E4DE0()
	expectPackets(other, nil)
	activeReports[5] = 1
	expectPackets(active, activeReports)
}
