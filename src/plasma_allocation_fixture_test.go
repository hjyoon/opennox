package opennox

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type plasmaNativeFrame531580[T comparable] struct {
	Before [32]byte
	Value  T
	After  [32]byte
}

func plasmaNativeAllocation531580[T comparable](t *testing.T) *T {
	t.Helper()
	f, free := alloc.NewHigh(plasmaNativeFrame531580[T]{})
	*f = plasmaNativeFrame531580[T]{}
	for i := range f.Before {
		f.Before[i], f.After[i] = byte(0x51+i), byte(0xe7-i)
	}
	t.Cleanup(func() {
		defer free()
		for i := range f.Before {
			if f.Before[i] != byte(0x51+i) || f.After[i] != byte(0xe7-i) {
				t.Error("native allocation canary")
			}
		}
	})
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(&f.Value)) <= math.MaxUint32 {
		t.Fatal("native C-owned allocation below 4 GiB")
	}
	return &f.Value
}
