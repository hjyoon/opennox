//go:build cgo

package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
	"github.com/opennox/opennox/v1/server"
)

func TestGame5PendingWaypointLinkResolutionCABI(t *testing.T) {
	var world server.Server
	oldGet := GetServer
	GetServer = func() Server { return waypointSectionReadTestServer506260{world: &world} }
	t.Cleanup(func() { GetServer = oldGet })
	if got := cfixture.Game5RenumberPendingWaypointsC(); got != 1 {
		t.Fatalf("C renumbering an empty pending list returned %d, want 1", got)
	}

	duplicateIndex := uint32(0xf0000001)
	tail := world.WPs.AllocatePendingWaypoint_579970(0, types.Pointf{})
	duplicate := world.WPs.AllocatePendingWaypoint_579970(int(int32(duplicateIndex)), types.Pointf{})
	head := world.WPs.AllocatePendingWaypoint_579970(int(int32(duplicateIndex)), types.Pointf{})
	t.Cleanup(func() {
		alloc.Free(head)
		alloc.Free(duplicate)
		alloc.Free(tail)
	})
	duplicate.OriginalIndex, head.OriginalIndex = duplicateIndex, duplicateIndex
	for _, test := range []struct {
		index uint32
		point *server.Waypoint
	}{
		{index: 0, point: tail},
		{index: duplicateIndex, point: head},
		{index: 99, point: nil},
	} {
		if got := cfixture.Game5PendingWaypointBySavedIndexC(test.index); got != unsafe.Pointer(test.point) {
			t.Errorf("C lookup %#x returned %p, want %p", test.index, got, test.point)
		}
	}
	head.LinkCount = 3
	head.PendingLinkIndices[0], head.PendingLinkIndices[1], head.PendingLinkIndices[2] = 99, 0, duplicateIndex
	head.Links[0].LinkFlags, head.Links[1].LinkFlags, head.Links[2].LinkFlags = 0x11, 0x22, 0x44
	if got := cfixture.Game5RenumberPendingWaypointsC(); got != 1 {
		t.Fatalf("C renumbering a populated pending list returned %d, want 1", got)
	}
	if head.Index != 1 || duplicate.Index != 2 || tail.Index != 3 ||
		head.OriginalIndex != duplicateIndex || duplicate.OriginalIndex != duplicateIndex || tail.OriginalIndex != 0 {
		t.Fatal("the C renumbering entry changed saved index identity or pending list order")
	}
	if head.LinkCount != 2 || head.Links[0].Waypoint != tail || head.Links[1].Waypoint != head ||
		head.Links[0].LinkFlags != 0x11 || head.Links[1].LinkFlags != 0x22 || head.Links[2].LinkFlags != 0x44 {
		t.Fatal("the C renumbering entry changed pointer compaction or per-slot masks")
	}
}
