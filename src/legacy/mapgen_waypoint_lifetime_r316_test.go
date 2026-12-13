//go:build cgo

package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenWaypointLifetime316TransferredCAllocation(t *testing.T) {
	if noxflags.HasGame(1) {
		t.Fatal("fixture requires the isolated non-host test state")
	}
	var s server.Server
	first := mapgenWaypointRaw316()
	second := mapgenWaypointRaw316()
	if first == nil || second == nil {
		t.Fatal("native generated-waypoint allocator returned nil")
	}
	first.Index, second.Index = 101, 102
	first.WorldPosition = types.Ptf(1079, 1000)
	second.WorldPosition = types.Ptf(1109, 1000)
	first.LinkCount, second.LinkCount = 1, 1
	first.PendingLinkIndices[0], second.PendingLinkIndices[0] = 102, 101
	first.Links[0].LinkFlags, second.Links[0].LinkFlags = 2, 2
	s.StageWaypoint_579E90(first)
	s.StageWaypoint_579E90(second)
	s.WPs.RenumberAndLinkPendingWaypoints_579D20()
	if first.Links[0].Waypoint != second || second.Links[0].Waypoint != first {
		t.Fatal("native generated-waypoint links did not resolve")
	}
	s.PublishPendingWaypoints_5799C0()
	if s.WPs.FirstPendingWaypoint_579890() != nil || s.WPs.ByInd(int(first.Index)) != first || s.WPs.ByInd(int(second.Index)) != second {
		t.Fatal("generated waypoint publication changed identities")
	}
	if first.WorldPosition != types.Ptf(1079, 1000) || second.WorldPosition != types.Ptf(1109, 1000) {
		t.Fatal("generated waypoint publication changed positions")
	}
	s.DeleteMapWaypoints_579DD0()
	if s.WPs.First() != nil || s.WPs.FirstPendingWaypoint_579890() != nil {
		t.Fatal("generated waypoint teardown left a list")
	}
}

func TestMapgenWaypointLifetime316MixedAllocators(t *testing.T) {
	if noxflags.HasGame(1) {
		t.Fatal("fixture requires the isolated non-host test state")
	}
	var s server.Server
	ordinary := s.WPs.AllocatePendingWaypoint_579970(41, types.Ptf(1, 2))
	generated := mapgenWaypointRaw316()
	if generated == nil {
		t.Fatal("native generated-waypoint allocator returned nil")
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(generated)) <= 0xffffffff {
		t.Fatal("native generated waypoint must retain its address above 4GiB")
	}
	generated.Index = 42
	s.StageWaypoint_579E90(generated)
	s.PublishPendingWaypoints_5799C0()
	if s.WPs.ByInd(41) != ordinary || s.WPs.ByInd(42) != generated {
		t.Fatal("mixed waypoint identities changed")
	}
	s.DeleteMapWaypoints_579DD0()
	// A second empty teardown must not retain or release either old pointer.
	s.DeleteMapWaypoints_579DD0()
}

func TestMapgenWaypointNativeOwner316(t *testing.T) {
	if noxflags.HasGame(1) {
		t.Fatal("fixture requires the isolated non-host test state")
	}
	probe := mapgenWaypointEntry316()
	if probe == nil {
		t.Fatal("cannot allocate probe waypoint")
	}
	if !alloc.TryFreePtr(unsafe.Pointer(probe)) {
		game4SupportReleaseMemory(unsafe.Pointer(probe))
		t.Fatal("the C entry returned an unregistered allocation")
	}

	for _, publish := range []bool{false, true} {
		wp := mapgenWaypointEntry316()
		if wp == nil || wp.Flags != server.WaypointFlagGenerated || wp.WpNext != nil || wp.WpPrev != nil {
			t.Fatal("waypoint entry did not return a clear prefab waypoint")
		}
		if publish {
			var s server.Server
			wp.Index = 42
			s.StageWaypoint_579E90(wp)
			s.PublishPendingWaypoints_5799C0()
			if s.WPs.ByInd(42) != wp {
				t.Fatal("publication replaced the native pointer")
			}
			s.DeleteMapWaypoints_579DD0()
		} else {
			game4SupportReleaseMemory(unsafe.Pointer(wp))
		}
		if alloc.TryFreePtr(unsafe.Pointer(wp)) {
			t.Fatal("waypoint storage retained an owner after cleanup")
		}
	}
}
