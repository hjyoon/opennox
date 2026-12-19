package opennox

import (
	"encoding/binary"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestCharmRayUpdateNativeWidth4CD400(t *testing.T) {
	from := &client.Drawable{WorldPosition: image.Pt(1000, 2000)}
	to := &client.Drawable{WorldPosition: image.Pt(1100, 2100)}
	ray := &client.Drawable{Elevation: 10}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(ray)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", ray)
	}
	setDurationRayPayload_49C342(ray, 0, 0x1234, 0x9234)
	vp := &noxrender.Viewport{
		Screen: image.Rect(0, 0, 640, 480),
		World:  image.Rect(1000, 2000, 1640, 2480),
		Size:   image.Pt(640, 480),
	}
	random := []int{0, 2, -3, 7, 4, 0, 5, 16, 8, 3}
	index := 0
	var orbs []*client.Drawable
	var positions []image.Point
	hooks := rayOrbRuntime{
		typeID: func(name string) int {
			if name != "CharmOrb" {
				t.Fatalf("orb type %q", name)
			}
			return 73
		},
		random: func(_, _ int) int {
			v := random[index]
			index++
			return v
		},
		byCode: func(code uint32) *client.Drawable {
			switch code {
			case 0x1234:
				return from
			case 0x9234:
				return to
			default:
				t.Fatalf("ray net code %#x", code)
				return nil
			}
		},
		spawn: func(typ int, pos image.Point) *client.Drawable {
			if typ != 73 {
				t.Fatalf("spawn type = %d", typ)
			}
			orb := new(client.Drawable)
			orbs = append(orbs, orb)
			positions = append(positions, pos)
			return orb
		},
	}
	if got := updateCharmRay4CD400(vp, ray, new(int), hooks); got != 1 {
		t.Fatalf("update returned %d", got)
	}
	if index != len(random) {
		t.Fatalf("used %d random values", index)
	}
	if len(orbs) != 2 {
		t.Fatalf("spawned %d orbs", len(orbs))
	}
	if positions[0] != (image.Pt(1102, 2097)) || positions[1] != (image.Pt(1005, 2016)) {
		t.Fatalf("spawn positions = %v", positions)
	}
	assertRayOrbPayload(t, orbs[0], image.Pt(1000, 2000), 7, 4)
	assertRayOrbPayload(t, orbs[1], image.Pt(1100, 2100), 8, 3)
}

func TestCharmRayUpdateFixedCoordinatesAndClipping4CD400(t *testing.T) {
	ray := &client.Drawable{Elevation: 10}
	payload := ray.UnionRay()
	binary.LittleEndian.PutUint32(payload.SourceEndpoint[:], 300|400<<16)
	binary.LittleEndian.PutUint32(payload.TargetEndpoint[:], 500|600<<16)
	vp := &noxrender.Viewport{Screen: image.Rect(0, 0, 640, 480), Size: image.Pt(640, 480)}
	random := []int{0, 0, 0, 6, 3, 50}
	index := 0
	orb := new(client.Drawable)
	hooks := rayOrbRuntime{
		typeID: func(name string) int {
			if name != "CharmOrb" {
				t.Fatalf("orb type %q", name)
			}
			return 74
		},
		random: func(_, _ int) int {
			v := random[index]
			index++
			return v
		},
		byCode: func(uint32) *client.Drawable {
			t.Fatal("fixed-coordinate ray looked up net code")
			return nil
		},
		spawn: func(typ int, pos image.Point) *client.Drawable {
			if typ != 74 || pos != (image.Pt(500, 469)) {
				t.Fatalf("spawn = %d/%v", typ, pos)
			}
			return orb
		},
	}
	if got := updateCharmRay4CD400(vp, ray, new(int), hooks); got != 1 {
		t.Fatalf("update returned %d", got)
	}
	if index != len(random) {
		t.Fatalf("used %d random values", index)
	}
	assertRayOrbPayload(t, orb, image.Pt(300, 400), 6, 3)
}

func assertRayOrbPayload(t *testing.T, orb *client.Drawable, destination image.Point, speed, radius byte) {
	t.Helper()
	payload := orb.UnionGlowOrb()
	if got := image.Pt(int(uint16(payload.DestinationXY)), int(payload.DestinationXY>>16)); got != destination {
		t.Fatalf("orb destination = %v, want %v", got, destination)
	}
	if byte(payload.TravelSpeedWord>>24) != speed || byte(payload.RadiusAndFade) != radius {
		t.Fatalf("orb speed/radius = %d/%d, want %d/%d", payload.TravelSpeedWord>>24, byte(payload.RadiusAndFade), speed, radius)
	}
}
