package opennox

import (
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestClientDefaultNameWritesThroughTerminator4357FD(t *testing.T) {
	var previous [10]byte
	slot := memmap.Slice(0x5D4594, clientDefaultNameOffset_69A6A4)[:len(previous)]
	copy(previous[:], slot)
	t.Cleanup(func() { copy(slot, previous[:]) })
	for i := range slot {
		slot[i] = 0x7f
	}

	storeClientDefaultName_4357FD("Arfingle")
	if got, want := string(slot), "Arfingle\x00\x7f"; got != want {
		t.Fatalf("longest default name bytes = %q, want %q", got, want)
	}
	storeClientDefaultName_4357FD("Qix\x00suffix")
	if got, want := string(slot), "Qix\x00ngle\x00\x7f"; got != want {
		t.Fatalf("short default name bytes = %q, want %q", got, want)
	}
}
