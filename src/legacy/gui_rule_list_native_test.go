//go:build cgo

package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestRuleListFilename4CF060KeepsNarrowEncoding(t *testing.T) {
	const suffix = 191640
	bytes := memmap.Slice(0x587000, suffix)[:5]
	old := [5]byte(bytes)
	t.Cleanup(func() { copy(bytes, old[:]) })
	copy(bytes, ".rul\x00")
	got, free := ruleListFilename(internWStr("café"), suffix)
	defer free()
	if s := alloc.GoString((*byte)(unsafe.Pointer(got))); s != "caf\xe9.rul" {
		t.Fatalf("legacy filename = %q", s)
	}
}
