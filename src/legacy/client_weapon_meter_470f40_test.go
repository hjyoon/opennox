package legacy

import (
	"image/color"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type equippedWeaponGaugeTestRenderer struct {
	Render2
	data    noxrender.RenderData
	sectors [][4]int
}

func (render *equippedWeaponGaugeTestRenderer) Data() *noxrender.RenderData { return &render.data }

func (render *equippedWeaponGaugeTestRenderer) DrawCircleSegment_4AE6F0(x, y, radius, angle int, _ color.Color) {
	render.sectors = append(render.sectors, [4]int{x, y, radius, angle})
}

func TestEquippedWeaponMeter470F40PassesSignedSectorAngle(t *testing.T) {
	windows := gui.NewHigh(nil)
	meters := clientTubeMeters
	oldClient, oldPlayer, oldMeters := GetClient, LocalClientPlayer_853BB0(), *meters
	t.Cleanup(func() {
		windows.DestroyAll()
		GetClient, *meters = oldClient, oldMeters
		SetLocalClientPlayer_853BB0(oldPlayer)
	})
	SetLocalClientPlayer_853BB0(nil)
	render := new(equippedWeaponGaugeTestRenderer)
	fixture := clientMeterWindowTestClient{front: &client.Client{GUI: windows}, render: render}
	GetClient = func() Client { return fixture }
	initEquippedWeaponMeter(nil, 10, 12, 21, 23)
	win := meters[equippedWeaponTube].win
	meter := &meters[equippedWeaponTube]
	for _, tc := range []struct {
		current, maximum int32
		angle            int
		drawSector       bool
	}{
		{75, 100, 192, true},
		{-1, 100, -2, true},
		{25, -100, -64, true},
		{100, 100, 0, false},
		{80, 0, 0, false},
		{1 << 23, -1, 0, true},
	} {
		meter.current, meter.maximum = uint32(tc.current), uint32(tc.maximum)
		meter.color, meter.shadow = 0xabcdef, 0x123456
		render.sectors = render.sectors[:0]
		win.Draw()
		if meter.shadow != meter.color {
			t.Errorf("%d/%d kept the wrong color %#x", tc.current, tc.maximum, meter.shadow)
		}
		if !tc.drawSector {
			if len(render.sectors) != 0 {
				t.Errorf("%d/%d drew sectors %v", tc.current, tc.maximum, render.sectors)
			}
			continue
		}
		if want := [4]int{20, 23, 10, tc.angle}; len(render.sectors) != 1 || render.sectors[0] != want {
			t.Errorf("%d/%d drew sectors %v, want %v", tc.current, tc.maximum, render.sectors, want)
		}
	}
}
