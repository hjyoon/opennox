package alloc

import (
	"bytes"
	"strings"
	"sync"
	"unsafe"
)

var (
	allocMu sync.Mutex
	allocs  = make(map[unsafe.Pointer]uintptr)
	// Only explicitly requested high-address mappings have a custom release.
	allocReleases = make(map[unsafe.Pointer]func())
)

// PointerFromNativeWord decodes an address supplied by a native ABI.
// The caller owns its lifetime independently of the numeric value.
func PointerFromNativeWord(word uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&word))
}

func Malloc(size uintptr) (unsafe.Pointer, func()) {
	if size == 0 {
		panic("zero alloc")
	}
	ptr := callocHeap(1, size)
	if ptr == nil {
		panic("cannot allocate")
	}
	return ptr, func() {
		FreePtr(ptr)
	}
}

type number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~uintptr
}

// New is an analog of builtin new that allocates outside the Go heap.
// Since passing types as parameters is not supported, the first argument must be a value, instead of a type.
func New[T comparable](zero T) (*T, func()) {
	ptr, free := Malloc(unsafe.Sizeof(zero))
	return (*T)(ptr), free
}

// Make is an analog of builtin make that allocates outside the Go heap.
// Since passing types as parameters is not supported, the first argument must be a slice value, instead of a type.
// If the slice value is not empty, the content of it will be copied to the beginning of a new slice.
func Make[T comparable, N number](src []T, n N) ([]T, func()) {
	if n < 0 {
		panic("negative size")
	}
	var elem T
	ptr, free := Calloc(int(n), unsafe.Sizeof(elem))
	out := unsafe.Slice((*T)(ptr), n)
	copy(out, src)
	return out, free
}

// CloneSlice copies the slice to foreign memory.
func CloneSlice[T comparable](src []T) ([]T, func()) {
	return Make(src, len(src))
}

func Realloc(ptr unsafe.Pointer, size uintptr) unsafe.Pointer {
	if size == 0 {
		panic("zero alloc")
	}
	allocMu.Lock()
	oldSize := allocs[ptr]
	ordinary, high := nativeBlocks[ptr] != nil, allocReleases[ptr] != nil
	allocMu.Unlock()
	if ptr == nil || ordinary || high {
		var next unsafe.Pointer
		switch {
		case high:
			next, _ = MallocHigh(size)
		case ordinary:
			next = callocNative(1, size)
		default:
			next = callocHeap(1, size)
		}
		if next != nil && ptr != nil {
			copyNativeBytes(next, ptr, min(oldSize, size))
			FreePtr(ptr)
		}
		return next
	}
	next := reallocCRT(ptr, size)
	if next == nil {
		return nil
	}
	allocMu.Lock()
	delete(allocs, ptr)
	allocs[next] = size
	allocMu.Unlock()
	return next
}

func Calloc(num int, size uintptr) (unsafe.Pointer, func()) {
	if uintptr(num)*size == 0 {
		panic("zero alloc")
	}
	ptr := callocHeap(uintptr(num), size)
	return ptr, func() {
		if ptr != nil {
			FreePtr(ptr)
		}
	}
}

// AdoptCAllocation transfers an existing C-heap allocation to this allocator's
// ownership. The caller must stop releasing it directly with C.free. Repeated
// adoption of the same allocation is harmless only when its size agrees.
func AdoptCAllocation(ptr unsafe.Pointer, size uintptr) {
	if ptr == nil || size == 0 {
		panic("invalid C allocation")
	}
	allocMu.Lock()
	defer allocMu.Unlock()
	if old, ok := allocs[ptr]; ok && old != size {
		panic("conflicting C allocation size")
	}
	allocs[ptr] = size
}

// AllocationSize reports the requested size of a live allocation at its base.
func AllocationSize(ptr unsafe.Pointer) (uintptr, bool) {
	allocMu.Lock()
	size, ok := allocs[ptr]
	allocMu.Unlock()
	return size, ok
}

func FreePtr(ptr unsafe.Pointer) {
	if !TryFreePtr(ptr) {
		panic("incorrect free")
	}
}

// TryFreePtr releases a registered foreign owner, including an explicit high
// mapping. A C destructor can retain its CRT fallback for unregistered memory.
// Unknown pointers are never freed here.
func TryFreePtr(ptr unsafe.Pointer) bool {
	allocMu.Lock()
	_, ok := allocs[ptr]
	if !ok {
		allocMu.Unlock()
		return false
	}
	release := allocReleases[ptr]
	delete(allocs, ptr)
	delete(allocReleases, ptr)
	block := nativeBlocks[ptr]
	if block != nil {
		delete(nativeBlocks, ptr)
		release = block.freeBlock(ptr)
	}
	allocMu.Unlock()
	if release != nil {
		release()
	} else if block == nil {
		freeCRT(ptr)
	}
	return true
}

// FreeWithCRT also accepts an unregistered allocation from the external CRT.
func FreeWithCRT(ptr unsafe.Pointer) {
	if ptr != nil && !TryFreePtr(ptr) {
		freeCRT(ptr)
	}
}

func Free[T comparable](ptr *T) {
	FreePtr(unsafe.Pointer(ptr))
}

func FreeSlice[T comparable](b []T) {
	b = b[:1]
	Free(&b[0])
}

func Memset(ptr unsafe.Pointer, v byte, size uintptr) unsafe.Pointer {
	logMemWrite(ptr, size)
	buf := unsafe.Slice((*byte)(ptr), size)
	if v == 0 {
		clear(buf)
	} else {
		for i := range buf {
			buf[i] = v
		}
	}
	return ptr
}

func copyNativeBytes(dst, src unsafe.Pointer, size uintptr) {
	copy(unsafe.Slice((*byte)(dst), size), unsafe.Slice((*byte)(src), size))
}

func Memcpy(dst, src unsafe.Pointer, size uintptr) unsafe.Pointer {
	logMemRead(src, size)
	logMemWrite(dst, size)
	copyNativeBytes(dst, src, size)
	return dst
}

func Memcmp(ptr1, ptr2 unsafe.Pointer, size uintptr) int {
	logMemRead(ptr1, size)
	logMemRead(ptr2, size)
	return bytes.Compare(unsafe.Slice((*byte)(ptr1), size), unsafe.Slice((*byte)(ptr2), size))
}

func strlen[T comparable](s *T) int {
	if s == nil {
		return 0
	}
	var zero T
	elem := unsafe.Sizeof(zero)
	n := 0
	for *s != zero {
		n++
		s = (*T)(unsafe.Add(unsafe.Pointer(s), elem))
	}
	return n
}

func strlenN[T comparable](s *T, max int) int {
	if s == nil {
		return 0
	}
	var zero T
	elem := unsafe.Sizeof(zero)
	n := 0
	for *s != zero {
		s = (*T)(unsafe.Add(unsafe.Pointer(s), elem))
		if n == max {
			return n
		}
		n++
	}
	return n
}

func strlenS[T comparable](s []T) int {
	if s == nil {
		return 0
	}
	var zero T
	for i, v := range s {
		if v == zero {
			return i
		}
	}
	return len(s)
}

func ZeroTermLen[T comparable](s *T) int {
	return strlen(s)
}

func StrLen[T number](s *T) int {
	if s == nil {
		return 0
	}
	n := strlen(s)
	logMemReadString(unsafe.Pointer(s), uintptr(n+1))
	return n
}

func StrLenN[T number](s *T, max int) int {
	if s == nil {
		return 0
	}
	n := strlenN(s, max)
	logMemReadString(unsafe.Pointer(s), uintptr(max))
	return n
}

func StrLenS[T number](s []T) int {
	if len(s) == 0 {
		return 0
	}
	n := strlenS(s)
	logMemReadString(unsafe.Pointer(&s[0]), uintptr(len(s)))
	return n
}

func Strlen(ptr unsafe.Pointer) int {
	return StrLen((*byte)(ptr))
}

func Strcpy(dst, src unsafe.Pointer) unsafe.Pointer {
	n := uintptr(strlen((*byte)(src)))
	logMemReadString(src, n+1)
	logMemWriteString(dst, n+1)
	copyNativeBytes(dst, src, n+1)
	return dst
}

func Strcat(dst, src unsafe.Pointer) unsafe.Pointer {
	ns := uintptr(strlen((*byte)(src)))
	nd := uintptr(strlen((*byte)(dst)))
	logMemReadString(src, ns+1)
	logMemWriteString(dst, nd+ns+1)
	copyNativeBytes(unsafe.Add(dst, nd), src, ns+1)
	return dst
}

func Strcmp(str1, str2 unsafe.Pointer) int {
	n1 := uintptr(strlen((*byte)(str1)))
	n2 := uintptr(strlen((*byte)(str2)))
	logMemReadString(str1, n1+1)
	logMemReadString(str2, n2+1)
	return strings.Compare(unsafe.String((*byte)(str1), n1+1), unsafe.String((*byte)(str2), n2+1))
}
