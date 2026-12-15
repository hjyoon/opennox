package opennox

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netxfer"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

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
