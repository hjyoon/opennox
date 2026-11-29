package legacy

import (
	"math"
	"testing"
	"unsafe"
)

func TestLegacyTypedFormatCore(t *testing.T) {
	wide := []uint16{'가', 0}
	narrow := []byte{'r', 0xf6, 0}
	format := []uint16{'%', '0', '5', 'd', '/', '%', 's', '/', '%', 'S', '/', '%', 'c', '/', '%', 'f', '/', '%', '!', 0}
	out := make([]uint16, 32)
	args := formatArguments{values: []formatValue{
		{number: -17},
		{text: unsafe.Pointer(&wide[0])},
		{text: unsafe.Pointer(&narrow[0])},
		{number: 'B'},
		{doubleBits: math.Float64bits(1.25)},
	}}
	const want = "00-17/가/rö/B/1.25000/!"
	n := formatWithArgs(&out[0], uintptr(len(out)), &format[0], args)
	if got := GoWStringP(unsafe.Pointer(&out[0])); n != int32(len([]rune(want))) || got != want {
		t.Fatalf("formatted %q with length %d", got, n)
	}
}
