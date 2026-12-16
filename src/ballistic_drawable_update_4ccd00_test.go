package opennox

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

func setBallisticDrawableState4CCD00(dr *client.Drawable, frame uint32, height, velocity, bounce float32) {
	effect := dr.UnionVerticalMotion()
	effect.LastUpdateFrame = frame
	effect.HeightBits = math.Float32bits(height)
	effect.VerticalSpeedBits = math.Float32bits(velocity)
	effect.BounceScaleBits = math.Float32bits(bounce)
}

func TestUpdateMeteorDrawable4CCD00HighAddress(t *testing.T) {
	dr := &client.Drawable{}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", dr)
	}
	setBallisticDrawableState4CCD00(dr, 100, 10, 3, 0)
	if got := updateMeteorDrawable4CCD00(dr, func() uint32 { return 104 }); got != 1 {
		t.Fatalf("update = %d, want 1", got)
	}
	effect := dr.UnionVerticalMotion()
	if effect.LastUpdateFrame != 104 || math.Float32frombits(effect.HeightBits) != 16 ||
		math.Float32frombits(effect.VerticalSpeedBits) != -1 || dr.Elevation != 16 || dr.VerticalSpeed != -1 {
		t.Fatalf("meteor state = frame:%d height:%v velocity:%v Z:%d VelZ:%d",
			effect.LastUpdateFrame, math.Float32frombits(effect.HeightBits),
			math.Float32frombits(effect.VerticalSpeedBits), dr.Elevation, dr.VerticalSpeed)
	}
}

func TestUpdateMeteorDrawable4CCD00Landing(t *testing.T) {
	dr := &client.Drawable{Elevation: 99, VerticalSpeed: 99}
	setBallisticDrawableState4CCD00(dr, 20, 2, -3, 0)
	updateMeteorDrawable4CCD00(dr, func() uint32 { return 21 })
	effect := dr.UnionVerticalMotion()
	if effect.HeightBits != 0 || effect.VerticalSpeedBits != 0 || dr.Elevation != 0 || dr.VerticalSpeed != 0 {
		t.Fatalf("landed meteor = height:%#x velocity:%#x Z:%d VelZ:%d",
			effect.HeightBits, effect.VerticalSpeedBits, dr.Elevation, dr.VerticalSpeed)
	}
}

func TestUpdateFistDrawable4CCDB0HighAddressBounce(t *testing.T) {
	dr := &client.Drawable{}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", dr)
	}
	frame := uint32(101)
	setBallisticDrawableState4CCD00(dr, 100, 1, -2, 20)
	if got := updateFistDrawable4CCDB0(dr, func() uint32 { return frame }); got != 1 {
		t.Fatalf("update = %d, want 1", got)
	}
	effect := dr.UnionVerticalMotion()
	if effect.LastUpdateFrame != 101 || math.Float32frombits(effect.HeightBits) != 0 ||
		math.Float32frombits(effect.VerticalSpeedBits) != 4 || dr.Elevation != 0 || dr.VerticalSpeed != 4 {
		t.Fatalf("bounced fist = frame:%d height:%v velocity:%v Z:%d VelZ:%d",
			effect.LastUpdateFrame, math.Float32frombits(effect.HeightBits),
			math.Float32frombits(effect.VerticalSpeedBits), dr.Elevation, dr.VerticalSpeed)
	}

	frame = 102
	updateFistDrawable4CCDB0(dr, func() uint32 { return frame })
	if math.Float32frombits(effect.HeightBits) != 4 ||
		math.Float32frombits(effect.VerticalSpeedBits) != 3.5 || dr.Elevation != 4 || dr.VerticalSpeed != 3 {
		t.Fatalf("rising fist = height:%v velocity:%v Z:%d VelZ:%d",
			math.Float32frombits(effect.HeightBits), math.Float32frombits(effect.VerticalSpeedBits), dr.Elevation, dr.VerticalSpeed)
	}
}

func TestUpdateFistDrawable4CCDB0StopsWeakBounce(t *testing.T) {
	dr := &client.Drawable{Elevation: 99, VerticalSpeed: 99}
	setBallisticDrawableState4CCD00(dr, 30, 1, -2, 8)
	updateFistDrawable4CCDB0(dr, func() uint32 { return 31 })
	effect := dr.UnionVerticalMotion()
	if effect.HeightBits != 0 || effect.VerticalSpeedBits != 0 || dr.Elevation != 0 || dr.VerticalSpeed != 0 {
		t.Fatalf("weak bounce = height:%#x velocity:%#x Z:%d VelZ:%d",
			effect.HeightBits, effect.VerticalSpeedBits, dr.Elevation, dr.VerticalSpeed)
	}
}

func TestBallisticDrawableOriginalStores(t *testing.T) {
	// Results from GAME.EXE 004CCD00 and 004CCDB0 with the startup
	// x87 control word set by 0043E2C1.
	cases := []struct {
		name                        string
		update                      func(*client.Drawable, func() uint32) int
		ticks, height, speed, scale uint32
		wantHeight, wantSpeed       uint32
		wantElevation               uint16
		wantVelocity                int8
	}{
		{"meteor height spill", updateMeteorDrawable4CCD00, 1, 0x3f800000, 0x33c00000, 0, 0x3f800000, 0xbf7ffffe, 1, 0},
		{"meteor speed spill", updateMeteorDrawable4CCD00, 1, 0x41200000, 0x33000000, 0, 0x41200000, 0xbf7fffff, 10, 0},
		{"meteor unordered height", updateMeteorDrawable4CCD00, 1, 0x7fc12345, 0x40800000, 0, 0, 0, 0, 0},
		{"meteor unordered speed", updateMeteorDrawable4CCD00, 1, 0x41200000, 0x7fc12345, 0, 0, 0, 0, 0},
		{"fist height spill", updateFistDrawable4CCDB0, 1, 0x3f800000, 0x33c00000, 0x41100000, 0x3f800000, 0xbefffffd, 1, 0},
		{"fist speed spill", updateFistDrawable4CCDB0, 1, 0x41200000, 0x32800000, 0x41100000, 0x41200000, 0xbeffffff, 10, 0},
		{"fist rebound spill", updateFistDrawable4CCDB0, 1, 0x3f800000, 0xc0400000, 0x41100000, 0, 0x402ccccc, 0, 2},
		{"fist binary32 rebound threshold", updateFistDrawable4CCDB0, 1, 0x3f800000, 0xc07f770e, 0x40a055c5, 0, 0x40000000, 0, 2},
		{"fist unordered rebound", updateFistDrawable4CCDB0, 1, 0x3f800000, 0xc0000000, 0x7fc12345, 0, 0, 0, 0},
		{"fist unordered height", updateFistDrawable4CCDB0, 1, 0x7fc12345, 0xc0000000, 0x41a00000, 0, 0x40800000, 0, 4},
		{"fist stock impact", updateFistDrawable4CCDB0, 18, 0x437f0000, 0xc1300000, 0x41100000, 0, 0x418c6666, 0, 17},
		{"fist output indefinite", updateFistDrawable4CCDB0, 0, 0x7f800000, 0xff800000, 0, 0x7f800000, 0xff800000, 0, 0},
		{"fist output low word", updateFistDrawable4CCDB0, 0, 0x4f000401, 0xcf000401, 0, 0x4f000401, 0xcf000401, 0x100, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const startingFrame = 100
			dr := &client.Drawable{}
			setBallisticDrawableState4CCD00(dr, startingFrame, math.Float32frombits(tc.height),
				math.Float32frombits(tc.speed), math.Float32frombits(tc.scale))
			currentFrame := startingFrame + tc.ticks
			if got := tc.update(dr, func() uint32 { return currentFrame }); got != 1 {
				t.Fatalf("update returned %d, want 1", got)
			}
			state := dr.UnionVerticalMotion()
			if state.LastUpdateFrame != currentFrame || state.HeightBits != tc.wantHeight ||
				state.VerticalSpeedBits != tc.wantSpeed || state.BounceScaleBits != tc.scale ||
				dr.Elevation != tc.wantElevation || dr.VerticalSpeed != tc.wantVelocity {
				t.Fatalf("frame %d height %08x speed %08x scale %08x elevation %d velocity %d, want %d %08x %08x %08x %d %d",
					state.LastUpdateFrame, state.HeightBits, state.VerticalSpeedBits, state.BounceScaleBits, dr.Elevation, dr.VerticalSpeed,
					currentFrame, tc.wantHeight, tc.wantSpeed, tc.scale, tc.wantElevation, tc.wantVelocity)
			}
		})
	}
}

func TestFistDrawableStoresBeforeReadingCurrentFrame4CCE32(t *testing.T) {
	dr := &client.Drawable{}
	setBallisticDrawableState4CCD00(dr, 100, 1, -2, 20)
	motion := dr.UnionVerticalMotion()
	reads := 0
	updateFistDrawable4CCDB0(dr, func() uint32 {
		reads++
		switch reads {
		case 1:
			return 101
		case 2:
			if motion.HeightBits != 0 || motion.VerticalSpeedBits != math.Float32bits(4) {
				t.Fatalf("first rebound was not stored before reading the frame: %+v", *motion)
			}
			motion.VerticalSpeedBits = math.Float32bits(5)
		}
		return 102
	})
	if reads != 4 || motion.LastUpdateFrame != 102 || motion.HeightBits != math.Float32bits(5) ||
		motion.VerticalSpeedBits != math.Float32bits(4.5) || dr.Elevation != 5 || dr.VerticalSpeed != 4 {
		t.Fatalf("frame reads %d motion %+v elevation %d velocity %d", reads, *motion, dr.Elevation, dr.VerticalSpeed)
	}
}
