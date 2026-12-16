package opennox

import (
	"image"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestWorldCursorInventoryPassThrough46BF0C(t *testing.T) {
	upper := memmap.PtrT[[4]int32](0x587000, 0x5A84C0-0x587000)
	lower := memmap.PtrT[[4]int32](0x587000, 0x5A84D0-0x587000)
	oldUpper, oldLower := *upper, *lower
	t.Cleanup(func() { *upper, *lower = oldUpper, oldLower })
	*upper, *lower = [4]int32{277, 176, 563, 264}, [4]int32{211, 204, 563, 264}
	windowManager := gui.New(nil)
	t.Cleanup(windowManager.DestroyAll)
	inventory := windowManager.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 600, 300, nil)
	for _, tc := range []struct {
		point image.Point
		pass  bool
	}{
		{image.Pt(277, 176), true}, {image.Pt(563, 176), true},
		{image.Pt(563, 203), true}, {image.Pt(277, 264), true},
		{image.Pt(563, 264), true}, {image.Pt(211, 204), true},
		{image.Pt(211, 264), true}, {image.Pt(276, 204), true},
		{image.Pt(276, 203), false}, {image.Pt(210, 204), false},
		{image.Pt(564, 250), false}, {image.Pt(300, 265), false},
		{image.Pt(300, 175), false},
	} {
		pass, blocked := worldCursorWindowHit_46BF0C(inventory, inventory, tc.point)
		if pass != tc.pass || blocked == tc.pass {
			t.Errorf("inventory point %v: pass=%t blocked=%t, want pass=%t blocked=%t", tc.point, pass, blocked, tc.pass, !tc.pass)
		}
	}
	overlay := windowManager.NewWindowRaw(nil, gui.StatusEnabled, 260, 170, 45, 40, nil)
	if pass, blocked := worldCursorWindowHit_46BF0C(overlay, inventory, image.Pt(280, 180)); pass || !blocked {
		t.Errorf("front window over the inventory: pass=%t blocked=%t", pass, blocked)
	}
	overlay.Hide()
	if pass, blocked := worldCursorWindowHit_46BF0C(overlay, inventory, image.Pt(280, 180)); !pass || blocked {
		t.Errorf("hidden window over the inventory: pass=%t blocked=%t", pass, blocked)
	}
}

func TestWorldCursorDistanceSquared46BFC9(t *testing.T) {
	for _, tc := range []struct {
		x, y int
		want int32
	}{
		{3, 4, 25}, {74, 0, 5476}, {75, 0, 5625}, {125, 0, 15625},
		{46340, 0, 2147395600}, {46341, 0, -2147479015}, {65536, 0, 0}, {-1, -2, 5},
	} {
		if got := worldCursorDistanceSquared_46BFC9(image.Point{}, image.Pt(-tc.x, -tc.y)); got != tc.want {
			t.Errorf("squared distance for (%d,%d) = %d, want %d", tc.x, tc.y, got, tc.want)
		}
	}
}
