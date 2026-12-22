package opennox

import (
	"encoding/binary"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

func testDurationRayStart_49C160(slots *[96]clientDurationRay48EA70, hooks durationRayConstructor49C160) func(*[7]byte) *client.Drawable {
	var cache [12]int
	return func(packet *[7]byte) *client.Drawable {
		return createDurationRay_49C160(packet, slots, &cache, 0, hooks)
	}
}

// Independently decoded from GAME.EXE 0049C160's jump table, not copied
// from the production array. In particular wire kind 2 is CharmRay; OrbRay
// has a different updater and cannot display the CharmCreature stream.
func TestDurationRayNative48EA70AllWireKinds(t *testing.T) {
	names := []string{"PlasmaRay", "CharmRay", "DynamicChainLightning", "DynamicEnergyBolt", "DrainManaRay", "HealRay", "HarpoonRope"}
	for index, expected := range names {
		t.Run(expected, func(t *testing.T) {
			from, to, ray := new(client.Drawable), new(client.Drawable), new(client.Drawable)
			var slots [96]clientDurationRay48EA70
			spawned := false
			start := testDurationRayStart_49C160(&slots, durationRayConstructor49C160{
				byCode: func(code uint16) *client.Drawable {
					if code == 0x1234 {
						return from
					}
					if code == 0x9234 {
						return to
					}
					t.Fatalf("unexpected endpoint %#x", code)
					return nil
				},
				lookupType: func(name string) int {
					if name == expected {
						return 100 + index
					}
					return 1
				},
				spawn: func(typ int, pos image.Point) *client.Drawable {
					if typ != 100+index {
						t.Fatalf("spawn type %d", typ)
					}
					spawned = true
					return ray
				},
			})
			hooks := durationRayHooks48EA70{connected: func() bool { return true }, start: start}
			if n := handleDurationRayNative48EA70([]byte{0x9e, byte(index + 1), 3, 0x34, 0x12, 0x34, 0x92}, &slots, hooks); n != 7 || !spawned || slots[0].drawable != ray {
				t.Fatalf("wire ray not registered: consumed=%d spawned=%t slot=%+v", n, spawned, slots[0])
			}
			data := unsafe.Slice((*byte)(unsafe.Pointer(&ray.Union)), 13)
			if data[0] != 1 || binary.LittleEndian.Uint32(data[1:]) != 3 || binary.LittleEndian.Uint32(data[5:]) != 0x1234 || binary.LittleEndian.Uint32(data[9:]) != 0x9234 {
				t.Fatalf("ray endpoints/level payload %x", data)
			}
		})
	}
}

func TestDurationRayNative48EA70HighAddressLifecycle(t *testing.T) {
	from := &client.Drawable{WorldPosition: image.Pt(10, 20)}
	to := &client.Drawable{WorldPosition: image.Pt(51, 61)}
	ray := new(client.Drawable)
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(ray)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", ray)
	}
	var slots [96]clientDurationRay48EA70
	var removed *client.Drawable
	startRay := testDurationRayStart_49C160(&slots, durationRayConstructor49C160{
		byCode: func(code uint16) *client.Drawable {
			switch code {
			case 0x1234:
				return from
			case 0x9234:
				return to
			default:
				t.Fatalf("unexpected net code %#x", code)
				return nil
			}
		},
		lookupType: func(name string) int {
			if name == "DynamicChainLightning" {
				return 77
			}
			return 1
		},
		spawn: func(typ int, pos image.Point) *client.Drawable {
			if typ != 77 || pos != (image.Pt(30, 40)) {
				t.Fatalf("spawn = %d/%v", typ, pos)
			}
			return ray
		},
	})
	hooks := durationRayHooks48EA70{
		connected: func() bool { return true },
		start:     startRay,
		remove:    func(dr *client.Drawable) { removed = dr },
	}
	start := []byte{0x9e, 3, 5, 0x34, 0x12, 0x34, 0x92}
	if got := handleDurationRayNative48EA70(start, &slots, hooks); got != 7 {
		t.Fatalf("start consumed %d bytes", got)
	}
	if slots[0].drawable != ray || slots[0].source != 0x1234 || slots[0].target != 0x9234 || slots[0].kind != 3 {
		t.Fatalf("ray slot = %+v", slots[0])
	}
	payload := unsafe.Slice((*byte)(unsafe.Pointer(&ray.Union)), 13)
	if payload[0] != 1 || binary.LittleEndian.Uint32(payload[1:]) != 5 ||
		binary.LittleEndian.Uint32(payload[5:]) != 0x1234 ||
		binary.LittleEndian.Uint32(payload[9:]) != 0x9234 {
		t.Fatalf("drawable ray payload = %x", payload)
	}
	// The server's stop packet reverses the two wire codes.
	stop := []byte{0x9e, 10, 0, 0x34, 0x92, 0x34, 0x12}
	if got := handleDurationRayNative48EA70(stop, &slots, hooks); got != 7 {
		t.Fatalf("stop consumed %d bytes", got)
	}
	if removed != ray || slots[0].drawable != nil {
		t.Fatalf("ray removal = %p, slot = %+v", removed, slots[0])
	}
}

func TestDurationRayNative48EA70ProtectsHighAddressDrawable(t *testing.T) {
	ray := new(client.Drawable)
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(ray)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", ray)
	}
	var slots [96]clientDurationRay48EA70
	slots[37] = clientDurationRay48EA70{drawable: ray, source: 0x1234, target: 0x9234, kind: 3}

	if !durationRayContainsDrawable_49C525(&slots, ray) {
		t.Fatalf("duration ray registry lost native pointer %p", ray)
	}
	if durationRayContainsDrawable_49C525(&slots, new(client.Drawable)) {
		t.Fatal("duration ray registry matched an unrelated drawable")
	}
	if durationRayContainsDrawable_49C525(&slots, nil) {
		t.Fatal("duration ray registry matched nil")
	}
}

func TestDurationRayGreaterHealStopUsesStartOrder(t *testing.T) {
	const target, caster = 0x1122, 0x9134
	for _, tc := range []struct {
		name       string
		stopKind   byte
		removeSlot int
	}{
		{name: "greater heal", stopKind: 13, removeSlot: 0},
		{name: "ordinary stop", stopKind: 9, removeSlot: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var rays [2]client.Drawable
			var slots [96]clientDurationRay48EA70
			spellKind := tc.stopKind - durationRayStopKindOffset
			slots[0] = clientDurationRay48EA70{drawable: &rays[0], source: target, target: caster, kind: spellKind}
			slots[1] = clientDurationRay48EA70{drawable: &rays[1], source: caster, target: target, kind: spellKind}
			packet := [7]byte{0x9e, tc.stopKind, 1, 0x22, 0x11, 0x34, 0x91}
			var removed *client.Drawable
			consumed := handleDurationRayNative48EA70(packet[:], &slots, durationRayHooks48EA70{
				connected: func() bool { return true },
				remove:    func(drawable *client.Drawable) { removed = drawable },
			})
			remaining := 1 - tc.removeSlot
			if consumed != len(packet) || removed != &rays[tc.removeSlot] ||
				slots[tc.removeSlot].drawable != nil || slots[remaining].drawable != &rays[remaining] {
				t.Fatalf("stop consumed %d bytes and removed %p, want %p", consumed, removed, &rays[tc.removeSlot])
			}
		})
	}
}

func TestDurationRayNative48EA70PacketGuards(t *testing.T) {
	var slots [96]clientDurationRay48EA70
	for n := 0; n < 7; n++ {
		if got := handleDurationRayNative48EA70(make([]byte, n), &slots, durationRayHooks48EA70{}); got != -1 {
			t.Fatalf("short packet %d consumed %d bytes", n, got)
		}
	}
	for _, kind := range []byte{0, 15, 255} {
		if got := handleDurationRayNative48EA70([]byte{0x9e, kind, 0, 1, 0, 2, 0}, &slots, durationRayHooks48EA70{}); got != -1 {
			t.Fatalf("invalid kind %d consumed %d bytes", kind, got)
		}
	}
	packet := []byte{0x9e, 3, 0, 1, 0, 2, 0}
	if got := handleDurationRayNative48EA70(packet, &slots, durationRayHooks48EA70{
		connected: func() bool { return false },
	}); got != 7 {
		t.Fatalf("disconnected packet consumed %d bytes", got)
	}
	spawned := 0
	start := testDurationRayStart_49C160(&slots, durationRayConstructor49C160{
		lookupType: func(string) int { return 1 },
		byCode:     func(uint16) *client.Drawable { return nil },
		spawn:      func(int, image.Point) *client.Drawable { spawned++; return nil },
	})
	hooks := durationRayHooks48EA70{
		connected: func() bool { return true },
		start:     start,
	}
	if got := handleDurationRayNative48EA70(packet, &slots, hooks); got != 7 || spawned != 0 {
		t.Fatalf("missing endpoints consumed %d bytes and spawned %d rays", got, spawned)
	}
	for i := range slots {
		slots[i].drawable = new(client.Drawable)
	}
	if got := handleDurationRayNative48EA70(packet, &slots, hooks); got != 7 || spawned != 0 {
		t.Fatalf("full list consumed %d bytes and spawned %d rays", got, spawned)
	}
}

func TestDurationRayConstructor49C160ReleasesUnregisteredDrawable(t *testing.T) {
	var slots [96]clientDurationRay48EA70
	for i := range slots[:95] {
		slots[i].drawable = new(client.Drawable)
	}
	endpoint := new(client.Drawable)
	nestedRay := new(client.Drawable)
	ray := new(client.Drawable)
	var discarded []*client.Drawable
	start := testDurationRayStart_49C160(&slots, durationRayConstructor49C160{
		lookupType: func(string) int { return 1 },
		byCode:     func(uint16) *client.Drawable { return endpoint },
		spawn: func(int, image.Point) *client.Drawable {
			slots[95].drawable = nestedRay
			return ray
		},
		discard: func(drawable *client.Drawable) { discarded = append(discarded, drawable) },
	})
	packet := [7]byte{0x9e, 3, 1, 1, 0, 2, 0}
	if got := start(&packet); got != nil || len(discarded) != 1 || discarded[0] != ray {
		t.Fatalf("returned %p, discarded %p; want nil and only the unregistered drawable %p", got, discarded, ray)
	}
	if slots[95].drawable != nestedRay || durationRayContainsDrawable_49C525(&slots, ray) {
		t.Fatal("full registry did not keep the drawable created by the nested call")
	}
}
