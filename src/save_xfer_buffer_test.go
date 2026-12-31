package opennox

import (
	"bytes"
	"net"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/noxnet/netxfer"
	"github.com/opennox/libs/player"
	crypt "github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func characterSaveHandoffFixture(t *testing.T) (*server.Server, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "character.plr")
	file, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.SaveKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.WriteU32(0); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	core := server.New(nil, nil, strMan)
	previousServer, previousFlags := noxServer, noxflags.GetGame()
	pending := memmap.PtrUint32(0x5D4594, legacy.PendingCharacterSaveTransfersOffset_6552F8)
	previousPending := *pending
	t.Cleanup(func() {
		noxServer = previousServer
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
		*pending = previousPending
		core.Close()
	})
	noxServer = &Server{Server: core}
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	*pending = 0
	return core, path
}

func TestCharacterSaveHandoffUsesGoBuffers(t *testing.T) {
	core, path := characterSaveHandoffFixture(t)
	var sent []netxfer.Action
	core.NetXferLocal = func(transfer netxfer.Data) {
		sent = append(sent, transfer.Action)
		wantSize := 4
		if transfer.Action == server.NetXferSaveServer {
			wantSize += 4
		}
		if !bytes.Equal(transfer.Data, make([]byte, wantSize)) {
			t.Fatalf("action %d sent %x, want %d zero bytes", transfer.Action, transfer.Data, wantSize)
		}
		if _, live := alloc.AllocationSize(unsafe.Pointer(&transfer.Data[0])); live {
			t.Errorf("action %d used a manually managed transfer buffer", transfer.Action)
		}
	}
	sendServerPlayerSave_41CC00(path)
	if !sendPlayerSaveToClient_41CFA0(path, server.HostPlayerIndex) {
		t.Fatal("local save delivery was rejected")
	}
	if len(sent) != 2 || sent[0] != server.NetXferSaveServer || sent[1] != server.NetXferSavedata {
		t.Fatalf("save handoffs = %v", sent)
	}
}

func writeCharacterSaveOfSize(t *testing.T, path string, size int) []byte {
	t.Helper()
	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.SaveKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := cf.WriteU32(2); err != nil {
		t.Fatal(err)
	}
	if err := cf.BeginSection_426C90(); err != nil {
		t.Fatal(err)
	}
	// Section ID, aligned length and terminator take 20 bytes.
	payload := bytes.Repeat([]byte{0xAB}, size-20)
	if _, err := cf.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := cf.EndSection_426D40(); err != nil {
		t.Fatal(err)
	}
	if err := cf.WriteU32(0); err != nil {
		t.Fatal(err)
	}
	if err := cf.Close(); err != nil {
		t.Fatal(err)
	}
	return payload
}

func TestCharacterSaveHandoffLength41CFA0(t *testing.T) {
	for _, size := range []int{65535, 65536, 65537, 131072, 131073} {
		core, path := characterSaveHandoffFixture(t)
		payload := writeCharacterSaveOfSize(t, path, size)
		var delivered []byte
		core.NetXferLocal = func(transfer netxfer.Data) {
			delivered = bytes.Clone(transfer.Data)
		}
		if !sendPlayerSaveToClient_41CFA0(path, server.HostPlayerIndex) || len(delivered) != size {
			t.Fatalf("save length %d: delivered %d", size, len(delivered))
		}
		if !bytes.Equal(delivered[16:size-4], payload) || !bytes.Equal(delivered[size-4:], []byte{0, 0, 0, 0}) {
			t.Fatalf("truncated payload or terminator at %d", size)
		}
	}
}

func TestCharacterSaveRemoteLength41CFA0(t *testing.T) {
	for _, tc := range []struct {
		name     string
		extended bool
		layout   player.InputWireLayout
	}{
		{"westwood", false, player.InputWireWestwood},
		{"opennox", true, player.InputWireOpenNox},
	} {
		t.Run(tc.name, func(t *testing.T) {
			core, path := characterSaveHandoffFixture(t)
			core.NetStr.GetMaxPlayers = func() int { return 4 }
			core.NetStr.Xor = false
			probe, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			port := probe.LocalAddr().(*net.UDPAddr).Port
			if err := probe.Close(); err != nil {
				t.Fatal(err)
			}
			options := &netstr.Options{Port: port, Max: 4, BufferSize: 2048, ExtendedPlayerInput: true}
			listener, err := core.NetStr.Listen(options)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = listener.Close() })
			streams := netstr.NewStreams(nil)
			streams.Xor = false
			streams.Sleep = func(time.Duration) {
				core.NetStr.Update()
				listener.RecvLoop(false)
				time.Sleep(time.Millisecond)
			}
			client, err := streams.NewClient(&netstr.Options{BufferSize: 2048, ExtendedPlayerInput: tc.extended})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = client.Close() })
			if err := client.Dial("127.0.0.1", options.Port, 0, &PlayerOpts{}); err != nil {
				t.Fatal(err)
			}
			const slot = 0
			peer := core.NetStr.ConnByPlayerInd(slot)
			if peer == nil || peer.PlayerInputLayout() != tc.layout {
				t.Fatalf("missing peer with layout %v", tc.layout)
			}
			core.NetXfer.Reset(5)
			for _, size := range []int{65536, 65537, 131072, 131073, 65535} {
				writeCharacterSaveOfSize(t, path, size)
				before := noxServer.characterSaveGeneration[slot]
				want := tc.extended || size < 65536
				started := sendPlayerSaveToClient_41CFA0(path, slot)
				pending := legacy.CharacterSaveTransferPending_419EE0(slot)
				if started != want || pending != want || (noxServer.characterSaveGeneration[slot] != before) != want {
					t.Fatalf("size %d: started=%v pending=%v generation=%d, want transfer=%v", size, started, pending, noxServer.characterSaveGeneration[slot], want)
				}
				legacy.SetCharacterSaveTransferPending_419EB0(slot, 0)
			}
		})
	}
}

func TestCharacterSaveTransferFailureReleasesPendingSlot(t *testing.T) {
	const playerIndex = 3
	t.Run("no peer", func(t *testing.T) {
		core, path := characterSaveHandoffFixture(t)
		core.NetXfer.Reset(2)
		started := sendPlayerSaveToClient_41CFA0(path, playerIndex)
		if started || legacy.PendingCharacterSaveTransfers_419F00() {
			t.Fatalf("save without a peer: started=%t pending=%t", started, legacy.PendingCharacterSaveTransfers_419F00())
		}
	})
	t.Run("transfer table full", func(t *testing.T) {
		core, path := characterSaveHandoffFixture(t)
		noxflags.UnsetGame(noxflags.GameHost)
		client, err := core.NetStr.NewClient(&netstr.Options{})
		if err != nil {
			t.Fatal(err)
		}
		core.ClientConn = func() *netstr.Client { return client }
		core.NetXfer.Reset(0)
		started := sendPlayerSaveToClient_41CFA0(path, playerIndex)
		if started || legacy.PendingCharacterSaveTransfers_419F00() {
			t.Fatalf("save with a full transfer table: started=%t pending=%t", started, legacy.PendingCharacterSaveTransfers_419F00())
		}
	})
	t.Run("abort after a replacement has started", func(t *testing.T) {
		core, path := characterSaveHandoffFixture(t)
		noxflags.UnsetGame(noxflags.GameHost)
		client, err := core.NetStr.NewClient(&netstr.Options{})
		if err != nil {
			t.Fatal(err)
		}
		core.ClientConn = func() *netstr.Client { return client }
		core.NetXfer.Reset(2)
		conn := server.XferConn{Conn: client.Conn}
		start := func() {
			t.Helper()
			if !sendPlayerSaveToClient_41CFA0(path, playerIndex) || !legacy.CharacterSaveTransferPending_419EE0(playerIndex) {
				t.Fatal("character save did not start")
			}
		}
		start()
		core.NetXfer.HandleAccept(conn, &netxfer.MsgAccept{SendID: 0, RecvID: 10})
		// The game acknowledgement can be handled before the older transport closes.
		legacy.SetCharacterSaveTransferPending_419EB0(playerIndex, 0)
		start()
		core.NetXfer.HandleAccept(conn, &netxfer.MsgAccept{SendID: 1, RecvID: 11})
		const otherPlayer = 6
		legacy.SetCharacterSaveTransferPending_419EB0(otherPlayer, 1)

		core.NetXfer.HandleAbort(conn, &netxfer.MsgAbort{RecvID: 10, Reason: netxfer.ErrClosed})
		if !legacy.CharacterSaveTransferPending_419EE0(playerIndex) {
			t.Fatal("an older abort cleared the replacement")
		}
		core.NetXfer.HandleAbort(conn, &netxfer.MsgAbort{RecvID: 11, Reason: netxfer.ErrClosed})
		if legacy.CharacterSaveTransferPending_419EE0(playerIndex) || !legacy.CharacterSaveTransferPending_419EE0(otherPlayer) {
			t.Fatal("the current abort did not release only its save slot")
		}

		start()
		core.NetXfer.HandleAccept(conn, &netxfer.MsgAccept{SendID: 0, RecvID: 12})
		core.NetXfer.HandleDone(conn, &netxfer.MsgDone{RecvID: 12})
		if !legacy.CharacterSaveTransferPending_419EE0(playerIndex) {
			t.Fatal("transport completion released the save before the game acknowledgement")
		}
	})
}

func TestXferBufferUsesNativePointer(t *testing.T) {
	const ind = legacy.ClientMOTDTransferSlot
	legacy.ReleaseIncomingTransferBuffer_446580(ind)
	t.Cleanup(func() { legacy.ReleaseIncomingTransferBuffer_446580(ind) })

	want := []byte("arm64 MOTD buffer\nsecond line")
	legacy.StoreIncomingTransferBuffer_446520(ind, want)

	ptr := legacy.IncomingTransferBuffer_69E05C(ind)
	if ptr == nil {
		t.Fatal("native transfer buffer is nil")
	}
	if got := *memmap.PtrPtr(0x5D4594, 826056+4*ind); got != ptr {
		t.Fatalf("Go transfer buffer = %p, native transfer buffer = %p", got, ptr)
	}
	got := unsafe.Slice((*byte)(ptr), len(want))
	if !bytes.Equal(got, want) {
		t.Fatalf("native transfer buffer = %q, want %q", got, want)
	}
	if got := memmap.Uint32(0x5D4594, 826048+4*ind); got != uint32(len(want)) {
		t.Fatalf("transfer length = %d, want %d", got, len(want))
	}
	if got := memmap.Uint32(0x5D4594, 826064+4*ind); got != 1 {
		t.Fatalf("transfer ready flag = %d, want 1", got)
	}

	legacy.ReleaseIncomingTransferBuffer_446580(ind)
	if got := legacy.IncomingTransferBuffer_69E05C(ind); got != nil {
		t.Fatalf("native transfer buffer after free = %p, want nil", got)
	}
	if got := *memmap.PtrPtr(0x5D4594, 826056+4*ind); got != nil {
		t.Fatalf("Go transfer buffer after free = %p, want nil", got)
	}
	if got := memmap.Uint32(0x5D4594, 826048+4*ind); got != 0 {
		t.Fatalf("transfer length after free = %d, want 0", got)
	}
	if got := memmap.Uint32(0x5D4594, 826064+4*ind); got != 0 {
		t.Fatalf("transfer ready flag after free = %d, want 0", got)
	}
}

func TestXferBufferReplacementAndEmptyInput_446520(t *testing.T) {
	const ind = legacy.ClientMOTDTransferSlot
	previous := noxServer
	srv := server.New(nil, nil, strMan)
	noxServer = &Server{Server: srv}
	t.Cleanup(func() {
		noxServer = previous
		srv.Close()
	})
	legacy.ReleaseIncomingTransferBuffer_446580(ind)
	t.Cleanup(func() { legacy.ReleaseIncomingTransferBuffer_446580(ind) })

	receive := func(data []byte) {
		handleReceivedTransfer_40AF90(server.HostPlayerIndex, netxfer.Data{
			Action: server.NetXferMOTD,
			Data:   data,
		})
	}
	receive([]byte("first"))
	first := legacy.IncomingTransferBuffer_69E05C(ind)
	if first == nil {
		t.Fatal("original transfer buffer is nil")
	}
	receive([]byte("replacement"))
	ptr := legacy.IncomingTransferBuffer_69E05C(ind)
	if ptr == nil {
		t.Fatal("replacement transfer buffer is nil")
	}
	if _, live := alloc.AllocationSize(first); live {
		t.Fatal("replacement left the previous allocation live")
	}
	if got := unsafe.Slice((*byte)(ptr), len("replacement")); !bytes.Equal(got, []byte("replacement")) {
		t.Fatalf("replacement transfer buffer = %q", got)
	}

	receive(nil)
	if got := legacy.IncomingTransferBuffer_69E05C(ind); got != ptr {
		t.Fatalf("native transfer buffer after empty replacement = %p, want %p", got, ptr)
	}
	if got := memmap.Uint32(0x5D4594, 826048+4*ind); got != uint32(len("replacement")) {
		t.Fatalf("transfer length after empty replacement = %d", got)
	}
	if got := memmap.Uint32(0x5D4594, 826064+4*ind); got != 1 {
		t.Fatalf("transfer ready flag after empty replacement = %d, want 1", got)
	}
}

func TestXferBufferReleaseKeepsOtherSlotAndEmptyMetadata_446580(t *testing.T) {
	const base = 0x5D4594
	legacy.ReleaseIncomingTransferBuffer_446580(0)
	legacy.ReleaseIncomingTransferBuffer_446580(1)
	length := memmap.PtrUint32(base, 826048)
	ready := memmap.PtrUint32(base, 826064)
	oldLength, oldReady := *length, *ready
	t.Cleanup(func() {
		legacy.ReleaseIncomingTransferBuffer_446580(0)
		legacy.ReleaseIncomingTransferBuffer_446580(1)
		*length, *ready = oldLength, oldReady
	})
	*length, *ready = 0xA1A2A3A4, 0xB1B2B3B4
	legacy.StoreIncomingTransferBuffer_446520(0, nil)
	legacy.StoreIncomingTransferBuffer_446520(1, []byte("next slot"))
	legacy.ReleaseIncomingTransferBuffer_446580(1)
	legacy.ReleaseIncomingTransferBuffer_446580(0)
	if *length != 0xA1A2A3A4 || *ready != 0xB1B2B3B4 {
		t.Fatalf("unoccupied slot words after release = %#x/%#x", *length, *ready)
	}
}
