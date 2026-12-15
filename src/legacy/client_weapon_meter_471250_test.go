package legacy

import (
	"image/color"
	"testing"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type weaponChargeGaugeTestRenderer struct {
	Render2
	data   noxrender.RenderData
	colors []noxcolor.RGBA5551
}

func (r *weaponChargeGaugeTestRenderer) Data() *noxrender.RenderData { return &r.data }

func (r *weaponChargeGaugeTestRenderer) DrawRectFilledOpaque(_, _, _, _ int, fill color.Color) {
	r.colors = append(r.colors, noxcolor.ToRGBA5551Color(fill))
}

type weaponChargeGaugeTestClient struct {
	Client
	render Render2
}

func (c weaponChargeGaugeTestClient) R2() Render2       { return c.render }
func (c weaponChargeGaugeTestClient) GetInputSeq() uint { return 51 }

func TestWeaponChargeGauge471250SignedRows(t *testing.T) {
	// WidgetData zero selects the first record in the shared meter table.
	meter := &clientTubeMeters[0]
	rows := weaponChargeGaugeRows_5AB1C0()
	oldMeter, oldRows, oldClient := *meter, *rows, GetClient
	t.Cleanup(func() { *meter, *rows, GetClient = oldMeter, oldRows, oldClient })

	renderer := new(weaponChargeGaugeTestRenderer)
	GetClient = func() Client { return weaponChargeGaugeTestClient{render: renderer} }
	for i := range rows {
		rows[i] = weaponChargeGaugeRow{y: uint8(i), width: 5}
	}
	bright := noxcolor.RGB5551Color(0, 0, 255)
	shadow := noxcolor.RGB5551Color(100, 0, 100)
	win := new(gui.Window)
	for _, test := range []struct {
		current, maximum int32
		drawn            int
		color            noxcolor.RGBA5551
	}{
		{0, 0, 61, bright},
		{0, -1, 61, bright},
		{-1, 4, 58, shadow},
	} {
		*meter = clientTubeRecord{
			current: uint32(test.current), maximum: uint32(test.maximum),
			color: bright.Color32(), shadow: shadow.Color32(),
		}
		renderer.colors = renderer.colors[:0]
		drawWeaponCharges_471250(win, nil)
		if len(renderer.colors) != test.drawn {
			t.Fatalf("current %d maximum %d drew %d rows, want %d", test.current, test.maximum, len(renderer.colors), test.drawn)
		}
		for i, got := range renderer.colors {
			if got != test.color {
				t.Fatalf("current %d maximum %d draw %d color %v, want %v", test.current, test.maximum, i, got, test.color)
			}
		}
	}
	renderer.colors = renderer.colors[:0]
	drawWeaponCharges_471250(win, nil)
	if len(renderer.colors) != 0 {
		t.Fatalf("redrew %d rows in the same input sequence", len(renderer.colors))
	}
}
