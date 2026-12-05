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
