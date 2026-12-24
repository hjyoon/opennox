//go:build !server

package opennox

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func TestBubbleVortexDrawKindFor4B7540(t *testing.T) {
	tests := []struct {
		name string
		fn   unsafe.Pointer
		want bubbleVortexDrawKind4B7540
	}{
		{"bubble", legacy.Get_nox_thing_bubble_draw(), bubbleVortexDrawBubble4B7540},
		{"vortex", legacy.Get_nox_thing_vortex_draw(), bubbleVortexDrawVortex4B9F50},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.fn == nil {
				t.Fatal("callback pointer is nil")
			}
			if got := bubbleVortexDrawKindFor4B7540(tc.fn); got != tc.want {
				t.Fatalf("kind = %d, want %d", got, tc.want)
			}
		})
	}
	if got := bubbleVortexDrawKindFor4B7540(nil); got != bubbleVortexDrawUnknown4B7540 {
		t.Fatalf("nil kind = %d", got)
	}
}

func TestBubbleDrawNativeState4B7540HighAddress(t *testing.T) {
	dr := &client.Drawable{WorldPosition: image.Pt(150, 260), Elevation: 12, ExpiryFrame: 100}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", dr)
	}
	effect := dr.UnionBubble()
	effect.GlowColor = 0x11112222
	effect.CenterColor = 0x33334444
	effect.Radius, effect.Phase = 4, client.BubbleGrowing
	effect.RadiusTimer, effect.RadiusInterval = 1, 7
	effect.HeightInterval, effect.HeightTimer, effect.HeightStep = 3, 1, -2
	vp := &noxrender.Viewport{
		Screen: image.Rect(10, 20, 650, 500),
		World:  image.Rect(100, 200, 740, 680),
	}
	if point := projectEffectPosition4B7540(vp, dr.WorldPosition, int16(dr.Elevation)); point != image.Pt(60, 68) {
		t.Fatalf("bubble position = %v", point)
	}
	if !startBubbleDecay4B7540(dr, 100) || effect.Radius != 4 || effect.Phase != client.BubbleDecaying ||
		effect.RadiusTimer != 4 || effect.RadiusInterval != 4 {
		t.Fatalf("decay state = %+v", effect)
	}
}

func TestBubbleScreenPosition4B7540WrapsNativeCoordinate(t *testing.T) {
	dr := &client.Drawable{WorldPosition: image.Pt(2147483644, 2147483644), Elevation: 2}
	vp := &noxrender.Viewport{
		Screen: image.Rectangle{Min: image.Pt(22, 18)},
		World:  image.Rectangle{Min: image.Pt(-2147483648, -2147483648)},
	}
	// GAME.EXE 004B75AB projects this to (18, 12) before the glow call.
	if got, want := projectEffectPosition4B7540(vp, dr.WorldPosition, int16(dr.Elevation)), image.Pt(18, 12); got != want {
		t.Fatalf("bubble position = %v, want %v", got, want)
	}
}

func TestAdvanceBubbleDraw4B7540StateMachine(t *testing.T) {
	t.Run("grow and reverse", func(t *testing.T) {
		dr := &client.Drawable{Elevation: 10}
		effect := dr.UnionEffect()
		effect.WordAt1B8 = 4 | 1<<8 | 1<<16 | 7<<24
		if advanceBubbleDraw4B7540(dr, 4) {
			t.Fatal("growing bubble was removed")
		}
		if got := effect.WordAt1B8; got != 5|2<<8|7<<16|7<<24 {
			t.Fatalf("grow state = %#x", got)
		}
	})
	t.Run("shrink and reverse", func(t *testing.T) {
		dr := &client.Drawable{Elevation: 10}
		effect := dr.UnionEffect()
		effect.WordAt1B8 = 1 | 2<<8 | 1<<16 | 6<<24
		if advanceBubbleDraw4B7540(dr, 4) {
			t.Fatal("oscillating bubble was removed")
		}
		if got := effect.WordAt1B8; got != 0|1<<8|6<<16|6<<24 {
			t.Fatalf("shrink state = %#x", got)
		}
	})
	t.Run("decay removal", func(t *testing.T) {
		dr := &client.Drawable{Elevation: 10}
		dr.UnionEffect().WordAt1B8 = 1 | 3<<8 | 1<<16 | 4<<24
		if !advanceBubbleDraw4B7540(dr, 4) {
			t.Fatal("zero-radius decaying bubble survived")
		}
	})
	t.Run("vertical oscillation and signed altitude", func(t *testing.T) {
		dr := &client.Drawable{Elevation: 1}
		effect := dr.UnionBubble()
		effect.HeightInterval, effect.HeightTimer, effect.HeightStep = 3, 1, -1
		if advanceBubbleDraw4B7540(dr, 1) {
			t.Fatal("zero-altitude bubble was removed")
		}
		if dr.Elevation != 0 || effect.HeightTimer != 3 || effect.HeightStep != 1 {
			t.Fatalf("vertical state = z %d effect %+v", dr.Elevation, effect)
		}
		effect.HeightStep = -1
		if !advanceBubbleDraw4B7540(dr, 1) || int16(dr.Elevation) != -1 {
			t.Fatalf("negative altitude = %d", int16(dr.Elevation))
		}
	})
}

func TestVortexDrawStateFor4B9F50HighAddress(t *testing.T) {
	dr := &client.Drawable{WorldPosition: image.Pt(100, 200), Elevation: 8}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", dr)
	}
	effect := dr.UnionVortex()
	effect.GlowColor = 0x11112222
	effect.PointColor = 0x33334444
	effect.CenterX = 100
	effect.CenterY = 200
	effect.Spin, effect.Radius, effect.Rise = 2, 50, 1
	vp := &noxrender.Viewport{
		Screen: image.Rect(10, 20, 650, 500),
		World:  image.Rect(50, 100, 690, 580),
	}
	state := vortexDrawStateFor4B9F50(dr, vp)
	wantPoint := vp.ToScreenPos(image.Pt(150, 200)).Add(image.Pt(0, -8))
	tailDir := sincosTable16[252]
	wantTail := vp.ToScreenPos(image.Pt(100+50*tailDir.X/16, 200+50*tailDir.Y/16)).Add(image.Pt(0, -8))
	if !state.inside || !state.alive || state.point != wantPoint || state.tail != wantTail ||
		state.glowColor != effect.GlowColor || state.pointColor != effect.PointColor || state.tailColor != vortexGray4B9F50 ||
		state.glowRadius != 3 || state.nextAngle != 2 ||
		state.nextRadius != 49 || state.nextZ != 9 {
		t.Fatalf("vortex state = %+v, want point %v tail %v", state, wantPoint, wantTail)
	}
	applyVortexDrawState4B9F50(dr, state)
	if motion := dr.UnionEffect().WordAt1C0; dr.Elevation != 9 || motion != 2|2<<8|49<<16|1<<24 {
		t.Fatalf("applied vortex = z %d motion %#x", dr.Elevation, motion)
	}
}

func TestVortexDrawStateFor4B9F50BoundsAndExpiry(t *testing.T) {
	dr := &client.Drawable{Elevation: 399}
	effect := dr.UnionVortex()
	effect.CenterX = 100
	effect.CenterY = 100
	effect.Spin, effect.Radius, effect.Rise = -2, 50, 1
	vp := &noxrender.Viewport{
		Screen: image.Rect(-1000, -1000, 1000, 1000),
		World:  image.Rect(-1000, -1000, 1000, 1000),
	}
	state := vortexDrawStateFor4B9F50(dr, vp)
	if !state.inside || !state.alive || state.nextAngle != 254 || state.nextZ != 400 || state.nextRadius != 1 {
		t.Fatalf("vortex state at height 400 = %+v", state)
	}
	applyVortexDrawState4B9F50(dr, state)
	state = vortexDrawStateFor4B9F50(dr, vp)
	if !state.inside || state.alive || state.nextZ != 401 {
		t.Fatalf("vortex expiry state at height 401 = %+v", state)
	}
	applyVortexDrawState4B9F50(dr, state)
	if motion := dr.UnionEffect().WordAt1C0; motion != 252|uint32(byte(0xfe))<<8|1<<16|1<<24 || dr.Elevation != 401 {
		t.Fatalf("expired apply = motion %#x z %d", motion, dr.Elevation)
	}

	vp.Screen = image.Rect(150, 0, 300, 300)
	vp.World = image.Rect(0, 0, 150, 300)
	dr.Elevation = 0
	effect.Angle, effect.Radius = 0, 50
	state = vortexDrawStateFor4B9F50(dr, vp)
	if state.inside {
		t.Fatalf("boundary point unexpectedly inside: %+v", state)
	}
}

func TestVortexDrawStateFor4B9F50WrapsWorldDepth(t *testing.T) {
	dr := &client.Drawable{Elevation: 2}
	effect := dr.UnionVortex()
	effect.CenterX, effect.CenterY = 112, 2147483643
	effect.Angle, effect.Spin, effect.Radius, effect.Rise = 32, 0, 8, 1
	effect.GlowColor, effect.PointColor = 0x673f673f, 0x7c0003e0
	vp := &noxrender.Viewport{
		Screen: image.Rect(2, 1, 30, 23),
		World:  image.Rectangle{Min: image.Pt(100, 2147483631)},
	}
	// GAME.EXE 004BA032 sees the signed, wrapped orbit Y behind its center.
	got := vortexDrawStateFor4B9F50(dr, vp)
	if !got.inside || !got.alive || got.point != image.Pt(19, 16) || got.tail != got.point ||
		got.glowRadius != 2 || got.glowColor != vortexGray4B9F50 ||
		got.pointColor != vortexGray4B9F50 || got.tailColor != vortexGray4B9F50 {
		t.Fatalf("wrapped vortex depth = %+v", got)
	}
}
