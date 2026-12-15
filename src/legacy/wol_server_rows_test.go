package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestWOLMapPingTier437320UsesUnsignedDwords(t *testing.T) {
	thresholds := memmap.PtrT[[3]uint32](0x587000, 0x59C5BC-0x587000)
	oldThresholds := *thresholds
	t.Cleanup(func() { *thresholds = oldThresholds })
	*thresholds = [3]uint32{250, 500, 1000}
	for _, tc := range []struct {
		ping int32
		tier int
	}{
		{0, 0}, {250, 0}, {251, 1}, {500, 1}, {501, 2}, {1000, 2}, {9999, 2}, {-1, 2}, {-1 << 31, 2},
	} {
		if got := wolMapPingTier_437327(tc.ping); got != tc.tier {
			t.Errorf("ping %#08x chose tier %d, want %d", uint32(tc.ping), got, tc.tier)
		}
	}
}
