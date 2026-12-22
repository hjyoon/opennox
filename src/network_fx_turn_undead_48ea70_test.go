package opennox

import (
	"encoding/binary"
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func turnUndeadTypeCacheForTest(t *testing.T) *uint32 {
	t.Helper()
	cache := memmap.PtrUint32(0x5D4594, 0x6FD978-0x5D4594)
	old := *cache
	t.Cleanup(func() { *cache = old })
	return cache
}

func TestHandleTurnUndeadFXNative48EA70HighAddress(t *testing.T) {
	const (
		typeID = 91
		frame  = 0x12345678
	)
	pos := image.Pt(-32768, 32767)
	data := make([]byte, turnUndeadFXPacketSize48EA70)
	data[0] = 0xa0
	binary.LittleEndian.PutUint16(data[1:3], uint16(int16(pos.X)))
	binary.LittleEndian.PutUint16(data[3:5], uint16(int16(pos.Y)))

	drawMarker := new(byte)
	updateMarker := new(byte)
	*turnUndeadTypeCacheForTest(t) = 0
	directions := make(map[*client.Drawable]int, turnUndeadFXDrawableCount48EA70)
	activated := make(map[*client.Drawable]bool, turnUndeadFXDrawableCount48EA70)
	var drawables []*client.Drawable
	spawnCount := 0
	lookupCount := 0
	frameCount := 0
	sightCount := 0
	hooks := legacy.TurnUndeadEffectHooks499880{
		Lookup: func(name string) int {
			lookupCount++
			if name != "UndeadKiller" {
				t.Fatalf("Turn Undead type = %q", name)
			}
			return typeID
		},
		Spawn: func(gotType int, gotPos image.Point) *client.Drawable {
			if gotType != typeID || gotPos != pos {
				t.Fatalf("spawn %d = type %d at %v, want type %d at %v", spawnCount, gotType, gotPos, typeID, pos)
			}
			direction := spawnCount * 6
			dr := &client.Drawable{
				EffectDirectionWord:   0xabcd0000,
				PredictionDampingBits: 0xffffffff,
				DrawFuncPtr:           unsafe.Pointer(drawMarker),
				ClientUpdateFuncPtr:   unsafe.Pointer(updateMarker),
			}
			if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
				t.Skipf("allocator returned a low address: %p", dr)
			}
			directions[dr] = direction
			drawables = append(drawables, dr)
			spawnCount++
			return dr
		},
		Frame: func() uint32 {
			frameCount++
			return frame
		},
		Activate: func(dr *client.Drawable) {
			if _, ok := directions[dr]; !ok {
				t.Fatalf("activated unknown drawable %p", dr)
			}
			activated[dr] = true
		},
		SightDestroy: func(dr *client.Drawable) {
			if !activated[dr] {
				t.Fatalf("sight-destroy registration preceded activation for %p", dr)
			}
			sightCount++
		},
	}

	if got := handleTurnUndeadFXNative48EA70(data, func() bool { return true }, hooks); got != turnUndeadFXPacketSize48EA70 {
		t.Fatalf("consumed bytes = %d, want %d", got, turnUndeadFXPacketSize48EA70)
	}
	if lookupCount != 1 || spawnCount != turnUndeadFXDrawableCount48EA70 || frameCount != spawnCount || sightCount != spawnCount {
		t.Fatalf("callback counts = lookup:%d spawn:%d frame:%d sight:%d, want one lookup and %d drawables",
			lookupCount, spawnCount, frameCount, sightCount, turnUndeadFXDrawableCount48EA70)
	}
	for _, dr := range drawables {
		direction := directions[dr]
		if dr.EffectDirectionWord != 0xabcd0000|uint32(direction) {
			t.Errorf("direction %d field 127 = %#x", direction, dr.EffectDirectionWord)
		}
		cosine, sine := server.SinCosDir(byte(direction))
		if got, want := math.Float32frombits(dr.PredictionVelocityXBits), cosine*4; got != want {
			t.Errorf("direction %d velocity X = %g, want %g", direction, got, want)
		}
		if got, want := math.Float32frombits(dr.PredictionVelocityYBits), sine*4; got != want {
			t.Errorf("direction %d velocity Y = %g, want %g", direction, got, want)
		}
		if dr.PredictionDampingBits != 0 || dr.AnimationStartFrame != frame || dr.EffectReferenceX != uint32(pos.X) || dr.EffectReferenceY != uint32(pos.Y) {
			t.Errorf("direction %d state = damping:%#x frame:%#x origin:(%#x,%#x)",
				direction, dr.PredictionDampingBits, dr.AnimationStartFrame, dr.EffectReferenceX, dr.EffectReferenceY)
		}
		if want := legacy.Get_nox_xxx_sprite_4CA540(); dr.SecondaryClientUpdateFuncPtr != want {
			t.Errorf("direction %d secondary update = %p, want %p", direction, dr.SecondaryClientUpdateFuncPtr, want)
		}
		if dr.DrawFuncPtr != unsafe.Pointer(drawMarker) || dr.ClientUpdateFuncPtr != unsafe.Pointer(updateMarker) {
			t.Errorf("direction %d callbacks corrupted: draw=%p update=%p", direction, dr.DrawFuncPtr, dr.ClientUpdateFuncPtr)
		}
	}
}

func TestHandleTurnUndeadFXNative48EA70Guards(t *testing.T) {
	for n := 0; n < turnUndeadFXPacketSize48EA70; n++ {
		if got := handleTurnUndeadFXNative48EA70(make([]byte, n), nil, legacy.TurnUndeadEffectHooks499880{}); got != -1 {
			t.Fatalf("%d-byte packet consumed = %d, want -1", n, got)
		}
	}

	connectedCalls := 0
	disconnected := func() bool {
		connectedCalls++
		return false
	}
	packet := make([]byte, turnUndeadFXPacketSize48EA70)
	if got := handleTurnUndeadFXNative48EA70(packet, disconnected, legacy.TurnUndeadEffectHooks499880{}); got != turnUndeadFXPacketSize48EA70 || connectedCalls != 1 {
		t.Fatalf("disconnected result = consumed:%d connected:%d", got, connectedCalls)
	}

	spawnCount := 0
	*turnUndeadTypeCacheForTest(t) = 1
	hooks := legacy.TurnUndeadEffectHooks499880{
		Spawn: func(int, image.Point) *client.Drawable {
			spawnCount++
			return nil
		},
		Frame: func() uint32 {
			t.Fatal("frame lookup ran for a nil drawable")
			return 0
		},
		Activate: func(*client.Drawable) { t.Fatal("nil drawable was activated") },
		SightDestroy: func(*client.Drawable) {
			t.Fatal("nil drawable entered sight-destroy list")
		},
	}
	if got := handleTurnUndeadFXNative48EA70(packet, func() bool { return true }, hooks); got != turnUndeadFXPacketSize48EA70 || spawnCount != turnUndeadFXDrawableCount48EA70 {
		t.Fatalf("nil-spawn result = consumed:%d spawns:%d", got, spawnCount)
	}
}
