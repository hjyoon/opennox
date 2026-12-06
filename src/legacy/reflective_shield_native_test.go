package legacy

import (
	"image"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestReflectiveShieldPreservesSignedDirectionalOffsets(t *testing.T) {
	loadOriginalRenderTable(t, reflectiveShieldPositionOffsets_5AE7F0, 9*8)
	shield := &client.Drawable{}
	owner := &client.Drawable{WorldPosition: image.Pt(300, 400)}
	view := &noxrender.Viewport{}
	// Signed coordinate pairs at GAME.EXE 005AE7F0.
	offsets := [...]image.Point{
		{X: -18, Y: -18}, {Y: -18}, {X: 18, Y: -18},
		{X: -18}, {}, {X: 18},
		{X: -18, Y: 18}, {Y: 18}, {X: 18, Y: 18},
	}
	for direction, offset := range offsets {
		if direction == 4 {
			continue
		}
		slot := reflectiveShieldDrawableSlot_6FD950(direction)
		saved := *slot
		*slot = shield
		owner.AnimationDirection = byte(direction)
		for _, elevation := range []int16{7, -17, -32768} {
			owner.Elevation = uint16(elevation)
			DrawReflectiveShield_499810(view, owner)
			want := owner.Pos().Add(offset).Add(image.Pt(0, int(elevation)))
			if got := shield.Pos(); got != want {
				t.Errorf("direction %d elevation %d draws shield at %v, want %v", direction, elevation, got, want)
			}
		}
		*slot = saved
	}
}
