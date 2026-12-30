package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestServerFilterDrawOriginal453350And453B80(t *testing.T) {
	// The equipment and spell callbacks produced the same frame and sprite
	// calls in every captured case.
	var fixture struct {
		GameExeSHA256 string
		Width, Height int
		Entries       []string
		Cases         []struct {
			Name, FrameSHA256   string
			Pos, Size           [2]int
			Parent              *[2]int
			ImagePosition       *[2]int
			Image, AlphaEnabled bool
			PanelColor          uint32
			Clip                *[4]int
			Stride              int
			Calls               []string
		}
	}
	raw, err := os.ReadFile("testdata/server_filter_draw_original_453350.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || !slices.Equal(fixture.Entries, []string{"0x453350", "0x453b80"}) || len(fixture.Cases) == 0 {
		t.Fatal("missing equipment and spell vectors for GAME.EXE")
	}
	oldClient := GetClient
	t.Cleanup(func() { GetClient = oldClient })
	drawers := []struct {
		name string
		draw func(*gui.Window, *gui.WindowData) int
	}{
		{"equipment", drawServerEquipmentFilter_453350},
		{"spells", drawServerSpellFilter_453B80},
	}
	for _, drawer := range drawers {
		for _, tc := range fixture.Cases {
			t.Run(drawer.name+"/"+tc.Name, func(t *testing.T) {
				r := noxrender.NewRender(nil, nil)
				t.Cleanup(r.Part.Free)
				data, release := noxrender.NewRenderDataHigh()
				t.Cleanup(release)
				r.SetData(data)
				render := &serverPanelDrawTestRenderer{meterRasterTestRenderer: meterRasterTestRenderer{r}}
				g := gui.NewHigh(r)
				t.Cleanup(g.DestroyAll)
				testClient := clientMeterWindowTestClient{front: &client.Client{GUI: g}, render: render}
				GetClient = func() Client { return testClient }
				bounds := image.Rect(0, 0, fixture.Width, fixture.Height)
				frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*fixture.Height), Stride: tc.Stride, Rect: bounds}
				for i := range frame.Pix {
					frame.Pix[i] = uint16((i*41 + 0x81f) & 0x7fff)
				}
				r.SetPixBuffer(frame)
				data.SetClip(tc.Clip != nil)
				if c := tc.Clip; c != nil {
					data.SetImageClipBounds(image.Rect(c[0], c[1], c[2], c[3]))
					data.SetPrimitiveClipBounds(image.Rect(c[0], c[1], c[2]-1, c[3]-1))
				}
				data.SetAlphaEnabled(tc.AlphaEnabled)
				data.SetAlpha(95)
				data.SetColor2Packed(0x03e07c00)

				status := gui.StatusEnabled
				if tc.Image {
					status |= gui.StatusImage
				}
				var parent *gui.Window
				if c := tc.Parent; c != nil {
					parent = g.NewWindowRaw(nil, gui.StatusEnabled, c[0], c[1], fixture.Width, fixture.Height, nil)
				}
				win := g.NewWindowRaw(parent, status, tc.Pos[0], tc.Pos[1], tc.Size[0], tc.Size[1], nil)
				win.DrawData().BgColorVal = tc.PanelColor
				win.SetDraw(drawer.draw)
				win.Draw()

				if !slices.Equal(render.calls, tc.Calls) {
					t.Errorf("filter draw calls %v, original %v", render.calls, tc.Calls)
				}
				if c := tc.ImagePosition; c != nil {
					pos := image.Pt(c[0], c[1])
					if render.imagePosition == nil || *render.imagePosition != pos {
						t.Errorf("filter image call = %v, original at %v", render.imagePosition, pos)
					}
				}
				raster := make([]byte, len(frame.Pix)*2)
				for i, pixel := range frame.Pix {
					binary.LittleEndian.PutUint16(raster[2*i:], pixel)
				}
				sum := sha256.Sum256(raster)
				if got := hex.EncodeToString(sum[:]); got != tc.FrameSHA256 {
					t.Errorf("filter raster %s, original %s", got, tc.FrameSHA256)
				}
				if data.Color2Packed() != 0x03e07c00 || data.IsAlphaEnabled() != tc.AlphaEnabled || data.Alpha() != 95 {
					t.Errorf("filter changed the active primitive color or alpha")
				}
			})
		}
	}
}
