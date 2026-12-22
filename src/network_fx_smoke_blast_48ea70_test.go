package opennox

import (
	"fmt"
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

func TestResolveSmokeBlastTypesNative48EA70Cache(t *testing.T) {
	var types smokeBlastFXTypes
	var calls []string
	lookup := func(name string) int {
		calls = append(calls, name)
		if name == "Smoke" {
			return 41
		}
		return 42
	}
	wantTypes := smokeBlastFXTypes{smokeType_6F9898: 41, puffType_6F9894: 42}
	types.resolve_492D39(lookup)
	if types != wantTypes {
		t.Fatalf("resolved types = %+v, want %+v", types, wantTypes)
	}
	types.resolve_492D39(lookup)
	if types != wantTypes {
		t.Fatalf("cached types = %+v, want %+v", types, wantTypes)
	}
	if want := []string{"Smoke", "Puff"}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("type lookups = %v, want %v", calls, want)
	}
}

func TestResolveSmokeBlastTypesNative48EA70RetriesZeroSmoke(t *testing.T) {
	var types smokeBlastFXTypes
	var calls int
	lookup := func(name string) int {
		calls++
		if name == "Puff" {
			return 42
		}
		return 0
	}
	types.resolve_492D39(lookup)
	types.resolve_492D39(lookup)
	if calls != 4 {
		t.Fatalf("type lookups = %d, want 4 when Smoke remains unresolved", calls)
	}
}

func TestHandleSmokeBlastNative48EA70Disconnected(t *testing.T) {
	var calls []string
	hooks := smokeBlastHooks48EA70{
		connected: func() bool {
			calls = append(calls, "connected")
			return false
		},
		lookup: func(name string) int {
			calls = append(calls, "lookup:"+name)
			return 0
		},
	}
	var types smokeBlastFXTypes
	if got := handleSmokeBlastNative48EA70([]byte{0x8a, 1, 0, 2, 0, 0x99}, &types, hooks); got != 5 {
		t.Fatalf("consumed bytes = %d, want 5", got)
	}
	if want := []string{"connected"}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("callback order = %v, want %v", calls, want)
	}
}

func TestHandleSmokeBlastNative48EA70HighAddress(t *testing.T) {
	const (
		smokeType = 41
		puffType  = 42
	)
	base := image.Pt(-32768, 32767)
	randomValues := []int{1, -2, 5, 3, -4, 6, 5, -6, 7, 7, -8, 8, 9, -10, 9, 11, -12, 10}
	wantPos := []image.Point{
		base,
		base.Add(image.Pt(-2, 1)),
		base.Add(image.Pt(-4, 3)),
		base.Add(image.Pt(-6, 5)),
		base.Add(image.Pt(-8, 7)),
		base.Add(image.Pt(-10, 9)),
		base.Add(image.Pt(-12, 11)),
	}
	drawables := make([]*client.Drawable, len(wantPos))
	indices := make(map[*client.Drawable]int, len(wantPos))
	for i := range drawables {
		drawables[i] = new(client.Drawable)
		indices[drawables[i]] = i
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(drawables[i])) <= uintptr(^uint32(0)) {
			t.Skipf("allocator returned a low address: %p", drawables[i])
		}
	}

	var calls []string
	spawnIndex := 0
	randomIndex := 0
	var activated []*client.Drawable
	hooks := smokeBlastHooks48EA70{
		connected: func() bool {
			calls = append(calls, "connected")
			return true
		},
		lookup: func(name string) int {
			calls = append(calls, "lookup:"+name)
			if name == "Smoke" {
				return smokeType
			}
			return puffType
		},
		spawn: func(typ int, pos image.Point) *client.Drawable {
			calls = append(calls, fmt.Sprintf("spawn:%d:%d:%d", typ, pos.X, pos.Y))
			wantType := puffType
			if spawnIndex == 0 {
				wantType = smokeType
			}
			if typ != wantType || pos != wantPos[spawnIndex] {
				t.Fatalf("spawn %d = type %d at %v, want type %d at %v", spawnIndex, typ, pos, wantType, wantPos[spawnIndex])
			}
			dr := drawables[spawnIndex]
			spawnIndex++
			return dr
		},
		random: func(min, max int) int {
			calls = append(calls, fmt.Sprintf("random:%d:%d", min, max))
			if randomIndex >= len(randomValues) {
				t.Fatalf("unexpected random call %d", randomIndex)
			}
			if randomIndex%3 == 2 {
				if min != 5 || max != 25 {
					t.Fatalf("Z random range = (%d, %d), want (5, 25)", min, max)
				}
			} else if min != -15 || max != 15 {
				t.Fatalf("position random range = (%d, %d), want (-15, 15)", min, max)
			}
			v := randomValues[randomIndex]
			randomIndex++
			return v
		},
		activate: func(dr *client.Drawable) {
			calls = append(calls, fmt.Sprintf("activate:%d", indices[dr]))
			activated = append(activated, dr)
		},
	}

	data := []byte{0x8a, 0x00, 0x80, 0xff, 0x7f, 0xaa, 0xbb}
	before := append([]byte(nil), data...)
	var types smokeBlastFXTypes
	if got := handleSmokeBlastNative48EA70(data, &types, hooks); got != 5 {
		t.Fatalf("consumed bytes = %d, want 5", got)
	}
	if spawnIndex != len(drawables) || randomIndex != len(randomValues) {
		t.Fatalf("spawn/random calls = %d/%d, want %d/%d", spawnIndex, randomIndex, len(drawables), len(randomValues))
	}
	if !reflect.DeepEqual(activated, drawables) {
		t.Fatalf("activated drawables = %p, want %p", activated, drawables)
	}
	for i, dr := range drawables {
		wantZ := uint16(20)
		if i != 0 {
			wantZ = uint16(randomValues[(i-1)*3+2])
		}
		if dr.Elevation != wantZ {
			t.Fatalf("drawable %d Z = %d, want %d", i, dr.Elevation, wantZ)
		}
	}
	if !reflect.DeepEqual(data, before) {
		t.Fatalf("packet mutated: got %x, want %x", data, before)
	}

	wantCalls := []string{"connected", "lookup:Smoke", "lookup:Puff", "spawn:41:-32768:32767", "activate:0"}
	for i := 1; i < len(drawables); i++ {
		wantCalls = append(wantCalls,
			"random:-15:15",
			"random:-15:15",
			fmt.Sprintf("spawn:42:%d:%d", wantPos[i].X, wantPos[i].Y),
			"random:5:25",
			fmt.Sprintf("activate:%d", i),
		)
	}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("callback order = %v, want %v", calls, wantCalls)
	}
}

func TestHandleSmokeBlastNative48EA70NilPuffsSkipZRandom(t *testing.T) {
	smoke := new(client.Drawable)
	spawnCalls := 0
	randomCalls := 0
	activateCalls := 0
	hooks := smokeBlastHooks48EA70{
		connected: func() bool { return true },
		spawn: func(int, image.Point) *client.Drawable {
			spawnCalls++
			if spawnCalls == 1 {
				return smoke
			}
			return nil
		},
		random: func(min, max int) int {
			randomCalls++
			if min != -15 || max != 15 {
				t.Fatalf("random range = (%d, %d), want (-15, 15)", min, max)
			}
			return 0
		},
		activate: func(dr *client.Drawable) {
			activateCalls++
			if dr != smoke || dr.Elevation != 20 {
				t.Fatalf("activated drawable = %p with Z %d, want smoke %p with Z 20", dr, dr.Elevation, smoke)
			}
		},
	}
	types := smokeBlastFXTypes{smokeType_6F9898: 41, puffType_6F9894: 42}
	if got := handleSmokeBlastNative48EA70([]byte{0x8a, 1, 0, 2, 0}, &types, hooks); got != 5 {
		t.Fatalf("consumed bytes = %d, want 5", got)
	}
	if spawnCalls != 7 || randomCalls != 12 || activateCalls != 1 {
		t.Fatalf("spawn/random/activate calls = %d/%d/%d, want 7/12/1", spawnCalls, randomCalls, activateCalls)
	}
}

func TestHandleSmokeBlastNative48EA70RejectsShortPacket(t *testing.T) {
	data := []byte{0x8a, 1, 0, 2}
	for n := 0; n <= len(data); n++ {
		if got := handleSmokeBlastNative48EA70(data[:n], nil, smokeBlastHooks48EA70{}); got != -1 {
			t.Fatalf("%d-byte packet consumed bytes = %d, want -1", n, got)
		}
	}
}
