package legacy

import (
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestInventoryIdentifyTitleStaysBeforeAmmoTypes(t *testing.T) {
	const titleUnits = 260
	var storage struct {
		title       [titleUnits]uint16
		arrow, bolt uint32
	}
	storage.arrow, storage.bolt = 0x12345678, 0x87654321
	prefix := [258]uint16{}
	for i := range len(prefix) - 1 {
		prefix[i] = 'A'
	}
	name := [...]uint16{0xd83d, 'B', 'C', 'D', 0}
	startIdentifyTitle_4629A4(&storage.title, &prefix[0])
	end := alloc.StrLenS(storage.title[:titleUnits-1])
	alloc.StrCopyZero16P(storage.title[end:], &name[0])

	if !slices.Equal(storage.title[257:], []uint16{' ', 0xd83d, 0}) {
		t.Fatalf("title tail = %04x, want space, original code unit and terminator", storage.title[257:])
	}
	if storage.arrow != 0x12345678 || storage.bolt != 0x87654321 {
		t.Fatalf("projectile types changed to %08x and %08x", storage.arrow, storage.bolt)
	}
}
