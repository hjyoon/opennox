package legacy

import (
	"testing"
	"unsafe"
)

func TestLegacyNativeStringPointers(t *testing.T) {
	if GoStringP(nil) != "" || GoWStringP(nil) != "" {
		t.Fatal("nil string pointer did not decode to an empty string")
	}
	raw := [...]byte{0xff, 0x81, 0, 'z'}
	if got := GoStringP(unsafe.Pointer(&raw[0])); got != string(raw[:2]) {
		t.Fatalf("narrow string = %q, want %q", got, raw[:2])
	}
	wide := [...]uint16{0xac00, 0xd83d, 0xde00, 0, 'z'}
	if got := GoWStringP(unsafe.Pointer(&wide[0])); got != "가😀" {
		t.Fatalf("wide string = %q, want %q", got, "가😀")
	}
	dst := [...]byte{0xa5, 0xa5, 0xa5, 0xa5, 0xa5}
	if n := StrCopyP(unsafe.Pointer(&dst[0]), 4, "abcdef"); n != 3 || dst != [5]byte{'a', 'b', 'c', 0, 0xa5} {
		t.Fatalf("bounded copy length = %d, bytes = %v", n, dst)
	}
}
