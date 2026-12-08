package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client"
)

func TestDrawableHasActiveSummon4C3220NativeDrawable(t *testing.T) {
	for index := 0; index < summonRecordCount; index++ {
		record := summonRecordAt(index)
		previous := *record
		t.Cleanup(func() { *record = previous })
		*record = summonRecord{}
	}
	drawable := &client.Drawable{NetCode32: 0x81234567}
	record := allocateSummonRecord_4C2F20()
	record.netCode = drawable.NetCode32
	if got := DrawableHasActiveSummon_4C3220(drawable); got != 1 {
		t.Fatalf("result = %d, want 1", got)
	}
	drawable.NetCode32 ^= 0x80000000
	if got := DrawableHasActiveSummon_4C3220(drawable); got != 0 {
		t.Fatalf("missing result = %d, want 0", got)
	}
}
