package alloc

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestNativeByteCopyAndFill(t *testing.T) {
	ptr, release := MallocHigh(8)
	t.Cleanup(release)
	buf := unsafe.Slice((*byte)(ptr), 8)
	copy(buf, bytes.Repeat([]byte{0xa5}, len(buf)))
	dst := unsafe.Add(ptr, 2)
	src := []byte{0x80, 0, 0xff}

	if got := Memcpy(dst, unsafe.Pointer(&src[0]), uintptr(len(src))); got != dst ||
		!bytes.Equal(buf, []byte{0xa5, 0xa5, 0x80, 0, 0xff, 0xa5, 0xa5, 0xa5}) {
		t.Fatalf("native copy returned %p and wrote %x", got, buf)
	}
	if got := Memset(dst, 0xc3, 3); got != dst ||
		!bytes.Equal(buf, []byte{0xa5, 0xa5, 0xc3, 0xc3, 0xc3, 0xa5, 0xa5, 0xa5}) {
		t.Fatalf("native fill returned %p and wrote %x", got, buf)
	}
	if got := Memset(dst, 0, 2); got != dst ||
		!bytes.Equal(buf, []byte{0xa5, 0xa5, 0, 0, 0xc3, 0xa5, 0xa5, 0xa5}) {
		t.Fatalf("native clear returned %p and wrote %x", got, buf)
	}
}

func TestNativeCStringCopyAndAppend(t *testing.T) {
	ptr, release := MallocHigh(8)
	t.Cleanup(release)
	buf := unsafe.Slice((*byte)(ptr), 8)
	copy(buf, bytes.Repeat([]byte{0xa5}, len(buf)))
	dst := unsafe.Add(ptr, 1)
	word := []byte{0xff, 'x', 0, 'y'}
	suffix := []byte{0x80, 0, 'z'}

	if got := Strcpy(dst, unsafe.Pointer(&word[0])); got != dst ||
		!bytes.Equal(buf, []byte{0xa5, 0xff, 'x', 0, 0xa5, 0xa5, 0xa5, 0xa5}) {
		t.Fatalf("native string copy returned %p and wrote %x", got, buf)
	}
	if got := Strcat(dst, unsafe.Pointer(&suffix[0])); got != dst ||
		!bytes.Equal(buf, []byte{0xa5, 0xff, 'x', 0x80, 0, 0xa5, 0xa5, 0xa5}) {
		t.Fatalf("native string append returned %p and wrote %x", got, buf)
	}
}

func TestNativeHeapReusesClearedSlots(t *testing.T) {
	const extent = 1 << nativeMaxSlotLog
	const slots = nativeSlabSize / extent
	var blocks [slots]unsafe.Pointer
	for i := range blocks {
		blocks[i] = callocNative(1, extent)
		if uintptr(blocks[i])%16 != 0 {
			t.Fatalf("slot %d has an unaligned address %p", i, blocks[i])
		}
	}
	want := blocks[0]
	Memset(want, 0xa5, extent)
	FreePtr(want)
	blocks[0] = callocNative(1, extent)
	if blocks[0] != want || !bytes.Equal(unsafe.Slice((*byte)(blocks[0]), extent), make([]byte, extent)) {
		t.Fatal("the released slot was not reused with zeroed storage")
	}
	for _, ptr := range blocks {
		FreePtr(ptr)
	}
}

func TestNativeHeapResizesAndPreservesOwnerOnFailure(t *testing.T) {
	p := callocNative(1, 3)
	copy(unsafe.Slice((*byte)(p), 3), []byte{0x80, 0x02, 0xff})
	for _, size := range []uintptr{nativeSlabSize + 1, 3} {
		old := p
		p = Realloc(old, size)
		if p == nil || !bytes.Equal(unsafe.Slice((*byte)(p), 3), []byte{0x80, 0x02, 0xff}) {
			t.Fatal("resize lost the original payload")
		}
		if TryFreePtr(old) {
			t.Fatal("resize retained the previous owner")
		}
	}
	if Realloc(p, ^uintptr(0)) != nil || *(*byte)(p) != 0x80 {
		t.Fatal("failed resize did not preserve the existing allocation")
	}
	FreePtr(p)
	if p := callocNative(1, 0); p == nil || !TryFreePtr(p) {
		t.Fatal("zero-size calloc did not create a freeable owner")
	}
	if p := callocNative(2, ^uintptr(0)); p != nil {
		t.Fatal("overflowing calloc returned an allocation")
	}
}

func TestNativeCompareUnsignedAndBounded(t *testing.T) {
	a, b := []byte{0x7f, 0, 0xff}, []byte{0x80, 0, 0}
	left, right := unsafe.Pointer(&a[0]), unsafe.Pointer(&b[0])
	if Memcmp(left, right, 1) >= 0 || Memcmp(right, left, 1) <= 0 || Memcmp(nil, nil, 0) != 0 {
		t.Fatal("memory comparison lost unsigned byte ordering or the empty extent")
	}
	a[0] = b[0]
	if Memcmp(left, right, 2) != 0 || Memcmp(left, right, 3) <= 0 || Strcmp(left, right) != 0 {
		t.Fatal("memory or string comparison crossed its input boundary")
	}
	a[0] = 0xff
	if Strcmp(left, right) <= 0 || Strcmp(right, left) >= 0 {
		t.Fatal("string comparison lost unsigned byte ordering")
	}
}
