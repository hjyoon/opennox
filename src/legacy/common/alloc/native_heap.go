package alloc

import (
	containerlist "container/list"
	"math/bits"
	"unsafe"
)

const (
	nativeSlabSize   = 64 << 10
	nativeMinSlotLog = 4 // malloc alignment on the supported ABIs
	nativeMaxSlotLog = 14
)

// These records are on the Go heap. The payloads stay at stable, non-Go
// addresses for the legacy ABI. allocMu protects both the owners and slabs.
var (
	nativeBlocks    = make(map[unsafe.Pointer]*nativeSlab)
	nativeAvailable [nativeMaxSlotLog - nativeMinSlotLog + 1]containerlist.List
)

type nativeSlab struct {
	base    unsafe.Pointer
	release func()

	// A zero slot size denotes an individually mapped allocation.
	slotSize  uintptr
	available *containerlist.Element
	next      int
	live      int
	freed     []int
}

// callocNative keeps the nullable, zero-size and overflow behavior of the
// native calloc boundary. A zero-size result still has an owner and can be
// released.
func callocNative(count, size uintptr) unsafe.Pointer {
	if size != 0 && count > uintptr(^uint(0)>>1)/size {
		return nil
	}
	extent := count * size
	allocMu.Lock()
	ptr, slab := allocateNativeBlock(max(extent, 1))
	if ptr != nil {
		allocs[ptr] = extent
		nativeBlocks[ptr] = slab
	}
	allocMu.Unlock()
	return ptr
}

func allocateNativeBlock(extent uintptr) (unsafe.Pointer, *nativeSlab) {
	slotLog := max(bits.Len(uint(extent-1)), nativeMinSlotLog)
	if slotLog > nativeMaxSlotLog {
		ptr, release := mapNativePages(extent)
		if ptr == nil {
			return nil, nil
		}
		return ptr, &nativeSlab{base: ptr, release: release}
	}

	available := &nativeAvailable[slotLog-nativeMinSlotLog]
	var slab *nativeSlab
	if front := available.Front(); front != nil {
		slab = front.Value.(*nativeSlab)
	} else {
		ptr, release := mapNativePages(nativeSlabSize)
		if ptr == nil {
			return nil, nil
		}
		slab = &nativeSlab{base: ptr, release: release, slotSize: 1 << slotLog}
		slab.available = available.PushFront(slab)
	}
	var index int
	if last := len(slab.freed) - 1; last >= 0 {
		index = slab.freed[last]
		slab.freed = slab.freed[:last]
		ptr := unsafe.Add(slab.base, uintptr(index)*slab.slotSize)
		clear(unsafe.Slice((*byte)(ptr), extent))
	} else {
		index = slab.next
		slab.next++
	}
	slab.live++
	if slab.live == int(nativeSlabSize/slab.slotSize) {
		available.Remove(slab.available)
		slab.available = nil
	}
	return unsafe.Add(slab.base, uintptr(index)*slab.slotSize), slab
}

func (s *nativeSlab) freeBlock(ptr unsafe.Pointer) (release func()) {
	if s.slotSize == 0 {
		return s.release
	}
	s.live--
	available := &nativeAvailable[bits.TrailingZeros(uint(s.slotSize))-nativeMinSlotLog]
	if s.live == 0 {
		available.Remove(s.available)
		return s.release
	}
	s.freed = append(s.freed, int((uintptr(ptr)-uintptr(s.base))/s.slotSize))
	if s.available == nil {
		s.available = available.PushFront(s)
	}
	return nil
}
