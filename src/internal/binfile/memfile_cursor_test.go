package binfile

import (
	"testing"
	"unsafe"
)

func TestMemFileReadRejectsCursorBeforeBackingRange(t *testing.T) {
	storage := [...]byte{42, 23, 9, 0}
	f := MemFile{
		data: unsafe.Pointer(&storage[1]),
		cur:  unsafe.Pointer(&storage[0]),
		end:  unsafe.Pointer(&storage[3]),
		size: 2,
	}
	prev := f.cur
	if data := f.Data(); len(data) != 0 {
		t.Fatalf("invalid cursor exposed %d bytes", len(data))
	}
	if value := f.ReadU8(); value != 0 || f.cur != prev {
		t.Fatalf("invalid cursor read %#x, offset changed: %t", value, f.cur != prev)
	}
}
