//go:build cgo

package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestShadowObjectNativeCEntries(t *testing.T) {
	checkShadowObjectList4DA9A0(t, func(obj *server.Object) {
		if got := addObjectShadowC(obj); got != unsafe.Pointer(obj) {
			t.Fatalf("add returned %p, want %p", got, obj)
		}
	}, func(obj *server.Object) {
		if got := removeObjectShadowC(obj); got != unsafe.Pointer(obj) {
			t.Fatalf("remove returned %p, want %p", got, obj)
		}
	})
}
