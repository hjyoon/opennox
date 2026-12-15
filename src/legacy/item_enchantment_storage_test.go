package legacy

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestItemEnchantmentStorage413420And413480(t *testing.T) {
	const base = 0x587000
	const table = 0x58DAC0 - base
	flags := [6]byte{8, 16, 1, 4, 2, 32}
	fixtures, free := alloc.NewHigh(struct {
		names, keys, images [6]byte
		texts               [6]uint16
	}{})
	t.Cleanup(free)
	oldImageLoader, oldTooltipLoader := itemEnchantmentIconLoad413420, itemEnchantmentTooltipLoad413480
	ready := memmap.PtrUint32(0x5D4594, 0x611C7C-0x5D4594)
	oldReady := *ready
	t.Cleanup(func() {
		itemEnchantmentIconLoad413420, itemEnchantmentTooltipLoad413480 = oldImageLoader, oldTooltipLoader
		*ready = oldReady
	})
	*ready = 0
	for row, flag := range flags {
		offset := table + 0x14*uintptr(row)
		flagSlot := memmap.PtrUint8(base, offset+4)
		nameSlot, imageSlot, keySlot := memmap.PtrPtr(base, offset+8), memmap.PtrPtr(base, offset+12), memmap.PtrPtr(base, offset+16)
		oldFlag, oldName, oldImage, oldKey := *flagSlot, *nameSlot, *imageSlot, *keySlot
		t.Cleanup(func() { *flagSlot, *nameSlot, *imageSlot, *keySlot = oldFlag, oldName, oldImage, oldKey })
		*flagSlot = flag
		*nameSlot, *imageSlot, *keySlot = unsafe.Pointer(&fixtures.names[row]), nil, unsafe.Pointer(&fixtures.keys[row])
	}
	packed := memmap.Slice(base, table)[:0x14*len(flags)]
	before := bytes.Clone(packed)
	loads := 0
	itemEnchantmentIconLoad413420 = func(name *byte) unsafe.Pointer {
		if loads >= len(flags) || name != &fixtures.names[loads] || *ready != 0 {
			t.Fatalf("unexpected image load %d for name %p with ready=%d", loads, name, *ready)
		}
		image := unsafe.Pointer(&fixtures.images[loads])
		loads++
		if loads == 4 {
			return nil
		}
		return image
	}
	itemEnchantmentTooltipLoad413480 = func(key *byte, _ string, _ int32) unsafe.Pointer {
		for row := range flags {
			if key == &fixtures.keys[row] {
				return unsafe.Pointer(&fixtures.texts[row])
			}
		}
		t.Fatalf("unknown tooltip key %p", key)
		return nil
	}
	for query := range 256 {
		var wantImage, wantTooltip unsafe.Pointer
		for row, flag := range flags {
			if byte(query) == flag {
				if row != 3 {
					wantImage = unsafe.Pointer(&fixtures.images[row])
				}
				wantTooltip = unsafe.Pointer(&fixtures.texts[row])
			}
		}
		image, tooltip := itemEnchantmentIconCall413420(byte(query)), itemEnchantmentTooltipCall413480(byte(query))
		if image != wantImage || tooltip != wantTooltip {
			t.Errorf("flag %#02x: image %p and tooltip %p, want %p and %p", query, image, tooltip, wantImage, wantTooltip)
		}
	}
	if loads != 6 || *ready != 1 {
		t.Errorf("loaded %d images with ready=%d, want loads=6 and ready=1", loads, *ready)
	}
	if unsafe.Sizeof(uintptr(0)) > 4 && !bytes.Equal(packed, before) {
		t.Error("native image pointers changed the packed PE32 records")
	}
}
