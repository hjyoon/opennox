package legacy

import (
	"testing"
	"unsafe"
)

func TestLegacyByteCompareBoundedCaseFold(t *testing.T) {
	left := [...]byte{'F', 'o', 'o', 0, 'B'}
	right := [...]byte{'f', 'O', 'o', 0, 'a'}
	a, b := unsafe.Pointer(&left[0]), unsafe.Pointer(&right[0])
	if compareLegacyStringBytes(nil, nil, 0) != 0 {
		t.Fatal("zero-length compare reads its input")
	}
	if compareLegacyStringBytes(a, b, -1) != 0 {
		t.Fatal("compare must fold ASCII and stop at NUL")
	}
	right[2] = 'p'
	if compareLegacyStringBytes(a, b, 2) != 0 || compareLegacyStringBytes(a, b, 3) != -1 {
		t.Fatal("compare must honor the byte bound and ordering")
	}
}
