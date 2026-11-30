package memmap

import (
	"math"
	"testing"
)

func TestScalarReadsAtUnalignedOffset(t *testing.T) {
	const base = uintptr(0x12360000)
	RegisterBlobData(base, "unaligned_scalars", []byte{0x99, 0x80, 0x81, 0x02, 0x83, 0x04, 0x05, 0x06, 0x87})
	const offset = 1

	if got := Uint8(base, offset); got != 0x80 || Int8(base, offset) != -128 {
		t.Fatalf("8-bit values = %#x and %d", got, Int8(base, offset))
	}
	if got := Uint16(base, offset); got != 0x8180 || Int16(base, offset) != -32384 {
		t.Fatalf("16-bit values = %#x and %d", got, Int16(base, offset))
	}
	const want32 = uint32(0x83028180)
	if got := Uint32(base, offset); got != want32 || uint32(Int32(base, offset)) != want32 {
		t.Fatalf("32-bit values = %#x and %#x", got, uint32(Int32(base, offset)))
	}
	const want64 = uint64(0x8706050483028180)
	if got := Uint64(base, offset); got != want64 || uint64(Int64(base, offset)) != want64 {
		t.Fatalf("64-bit values = %#x and %#x", got, uint64(Int64(base, offset)))
	}
	if got := math.Float32bits(Float32(base, offset)); got != want32 {
		t.Fatalf("float32 bits = %#x, want %#x", got, want32)
	}
	if got := math.Float64bits(Float64(base, offset)); got != want64 {
		t.Fatalf("float64 bits = %#x, want %#x", got, want64)
	}
}

func TestScalarReadRequiresCompleteWord(t *testing.T) {
	const base = uintptr(0x12370000)
	RegisterBlobData(base, "short_scalar", []byte{0x78, 0x56, 0x34, 0x12})
	if got := Uint32(base, 0); got != 0x12345678 {
		t.Fatalf("last complete word = %#x", got)
	}
	defer func() {
		if recover() == nil {
			t.Error("reading a truncated word should fail")
		}
	}()
	Uint32(base, 1)
}
