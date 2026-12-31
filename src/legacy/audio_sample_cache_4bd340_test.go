package legacy

import (
	"testing"
	"unsafe"
)

func TestAudioFixedPool4BD280(t *testing.T) {
	const word = unsafe.Sizeof(uintptr(0))
	for _, size := range []int32{0, 1, 3, 4, 7, 16, 37, 84} {
		pool := allocateAudioFixedPool_4BD280(3, size)
		if pool == nil {
			t.Fatalf("payload %d: allocation failed", size)
		}
		t.Cleanup(func() { freeAudioFixedPool_4BD2D0(pool) })
		var items [3]unsafe.Pointer
		for i := range items {
			items[i] = takeAudioPoolRecord_4BD2E0(pool)
			if items[i] == nil || uintptr(items[i])%word != 0 {
				t.Fatalf("size %d, slot %d: missing or unaligned record", size, i)
			}
			for j := range size {
				*(*byte)(unsafe.Add(items[i], j)) = byte(i*93) + byte(j)
			}
		}
		if takeAudioPoolRecord_4BD2E0(pool) != nil {
			t.Fatalf("size %d: fourth record available", size)
		}
		for _, i := range []int{1, 0, 2} {
			if header := returnAudioPoolRecord_4BD300(pool, items[i]); header != unsafe.Add(items[i], -int(word)) {
				t.Fatalf("size %d: invalid link for slot %d", size, i)
			}
		}
		for _, i := range []int{2, 0, 1} {
			if takeAudioPoolRecord_4BD2E0(pool) != items[i] {
				t.Fatalf("size %d: expected slot %d", size, i)
			}
			for j := range size {
				if *(*byte)(unsafe.Add(items[i], j)) != byte(i*93)+byte(j) {
					t.Fatalf("size %d: link overwrote slot %d payload byte %d", size, i, j)
				}
			}
		}
	}
}

func TestAudioFixedPoolFailure4BD280(t *testing.T) {
	old := audioNativeAllocationService
	t.Cleanup(func() { audioNativeAllocationService = old })
	var calls int
	audioNativeAllocationService = func(size uintptr) unsafe.Pointer {
		calls++
		return nil
	}
	for _, in := range [][2]int32{{0, 8}, {-1, 8}, {1, -1}} {
		if allocateAudioFixedPool_4BD280(in[0], in[1]) != nil || calls != 0 {
			t.Fatalf("invalid allocation %v reached the allocator", in)
		}
	}
	if allocateAudioFixedPool_4BD280(3, 8) != nil || calls != 1 {
		t.Fatal("pool ignored allocator failure")
	}
}
