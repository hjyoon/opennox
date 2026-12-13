package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func selfWeaponElectricNativeAlloc[T comparable](t *testing.T, value T) *T {
	t.Helper()
	p, free := alloc.NewHigh(value)
	*p = value
	t.Cleanup(free)
	return p
}
