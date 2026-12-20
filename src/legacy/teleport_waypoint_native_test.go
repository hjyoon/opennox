//go:build cgo

package legacy

import (
	"encoding/binary"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/prand"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
	"github.com/opennox/opennox/v1/server"
)

func TestGame5TeleportWaypointOverlappingOutputCABI(t *testing.T) {
	var world server.Server
	world.Rand.Logic = prand.New(4095)
	oldGet := GetServer
	GetServer = func() Server { return waypointSectionReadTestServer506260{world: &world} }
	t.Cleanup(func() { GetServer = oldGet })

	if status := cfixture.Game5TeleportWaypointC(nil, nil); status != 0 || world.Rand.Logic.Index() != 4095 {
		t.Fatalf("empty native call returned %d at RNG index %d, want 0 at 4095", status, world.Rand.Logic.Index())
	}

	waypoint, release := alloc.NewHigh(server.Waypoint{})
	t.Cleanup(release)
	waypoint.WorldPosition = types.Ptf(33.25, 87.5)
	waypoint.Flags, waypoint.LinkFlags = server.WaypointFlagEnabled, server.WaypointLinkTeleport
	world.WPs.List = waypoint

	destination := unsafe.Pointer(&waypoint.WorldPosition.Y)
	if status := cfixture.Game5TeleportWaypointC(destination, nil); status != 1 || world.Rand.Logic.Index() != 0 {
		t.Fatalf("native call returned %d at RNG index %d, want 1 at 0", status, world.Rand.Logic.Index())
	}
	if first, second := waypoint.WorldPosition.Y, math.Float32frombits(binary.LittleEndian.Uint32(waypoint.NameBuf[:])); first != 33.25 || second != 33.25 {
		t.Fatalf("overlapping destination = (%v, %v), want (33.25, 33.25)", first, second)
	}
}
