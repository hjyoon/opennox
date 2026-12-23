package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"os"
	"slices"
	"strconv"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type serverPanelDrawTestRenderer struct {
	meterRasterTestRenderer
	calls         []string
	imagePosition *image.Point
}

func (r *serverPanelDrawTestRenderer) DrawRectFilledOpaque(x, y, w, h int, fill color.Color) {
	r.calls = append(r.calls, "fill")
	r.meterRasterTestRenderer.DrawRectFilledOpaque(x, y, w, h, fill)
}

func (r *serverPanelDrawTestRenderer) DrawRectFilledOpaquePacked(x, y, w, h int, word uint32) {
	r.calls = append(r.calls, "fill")
	r.meterRasterTestRenderer.DrawRectFilledOpaquePacked(x, y, w, h, word)
}

func (r *serverPanelDrawTestRenderer) DrawRectFilledAlpha(x, y, w, h int) {
	r.calls = append(r.calls, "dim")
	r.meterRasterTestRenderer.DrawRectFilledAlpha(x, y, w, h)
}

func (r *serverPanelDrawTestRenderer) DrawImageAt(_ *noxrender.Image, pos image.Point) {
	r.calls = append(r.calls, "image")
	r.imagePosition = &pos
}

func TestServerRuleListDrawOriginal4CEED0(t *testing.T) {
	// GAME.EXE ran the draw callback, RGB555 raster, and window state
	// setters. The harness supplied the widgets' selection and text replies.
	var fixture struct {
		GameExeSHA256 string
		Width, Height int
		Cases         []struct {
			Name, FrameSHA256     string
			X, Y, Width, Height   int
			Stride                int
			Clip                  *[4]int
			Image, AlphaEnabled   bool
			Alpha                 byte
			ColorWord, PanelColor uint32
			Selection             int32
			Focus                 uint
			NameText              *string
			Initial, After        [4]bool
			LadderFlags           noxflags.GameFlag
			Calls                 []string
			ImagePosition         *[2]int
		}
	}
	raw, err := os.ReadFile("testdata/server_rule_draw_original_4ceed0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const originalSHA256 = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != originalSHA256 || len(fixture.Cases) == 0 {
		t.Fatal("missing rule list vectors for GAME.EXE")
	}
	oldClient, oldRules, oldFlags := GetClient, ruleListWindows, noxflags.GetGame()
	t.Cleanup(func() {
		GetClient, ruleListWindows = oldClient, oldRules
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			r := noxrender.NewRender(nil, nil)
			t.Cleanup(r.Part.Free)
			data, freeData := noxrender.NewRenderDataHigh()
			t.Cleanup(freeData)
			r.SetData(data)
			render := &serverPanelDrawTestRenderer{meterRasterTestRenderer: meterRasterTestRenderer{r}}
			g := gui.NewHigh(r)
			t.Cleanup(g.DestroyAll)
			testClient := clientMeterWindowTestClient{front: &client.Client{GUI: g}, render: render}
			GetClient = func() Client { return testClient }
			noxflags.ResetGame()
			noxflags.SetGame(tc.LadderFlags)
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
			data.SetAlpha(tc.Alpha)
			data.SetColor2Packed(tc.ColorWord)

			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, fixture.Width, fixture.Height, nil)
			status := gui.StatusEnabled
			if tc.Image {
				status |= gui.StatusImage
			}
			background := g.NewWindowRaw(root, status, tc.X, tc.Y, tc.Width, tc.Height, nil)
			background.DrawData().BgColorVal = tc.PanelColor
			background.SetDraw(drawServerRuleList_4CEED0)

			var text *uint16
			if tc.NameText != nil {
				var release func()
				text, release = alloc.CString16High(*tc.NameText)
				t.Cleanup(release)
			}
			list := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 0, 0, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				render.calls = append(render.calls, strconv.Itoa(event.EventCode()))
				return gui.RawEventResp(uint32(tc.Selection))
			})
			name := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 0, 0, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() == gui.EventWindowFocus {
					return gui.RawEventResp(1)
				}
				render.calls = append(render.calls, strconv.Itoa(event.EventCode()))
				return gui.RawEventResp(uintptr(unsafe.Pointer(text)))
			})
			name.SetID(ruleListTitleID)
			buttons := [4]*gui.Window{}
			for i, enabled := range tc.Initial {
				buttons[i] = g.NewWindowRaw(root, 0, 0, 0, 0, 0, nil)
				buttons[i].SetEnabled(enabled)
			}
			ruleListWindows = ruleListControls{
				root: root, list: list, name: name, save: buttons[0], replace: buttons[1], load: buttons[2], remove: buttons[3],
			}
			if tc.Focus == name.ID() {
				g.Focus(name)
			} else if tc.Focus != 0 {
				other := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 0, 0, func(*gui.Window, gui.WindowEvent) gui.WindowEventResp {
					return gui.RawEventResp(1)
				})
				other.SetID(tc.Focus)
				g.Focus(other)
			}
			render.calls = nil
			background.Draw()

			if !slices.Equal(render.calls, tc.Calls) {
				t.Errorf("rule list calls %v, original %v", render.calls, tc.Calls)
			}
			if tc.ImagePosition != nil {
				pos := image.Pt(tc.ImagePosition[0], tc.ImagePosition[1])
				if render.imagePosition == nil || *render.imagePosition != pos {
					t.Errorf("rule list image call = %v, original at %v", render.imagePosition, pos)
				}
			}
			wantButtons := tc.After
			if tc.Name == "ladder_selected_previously_enabled_load" {
				// Keep the approved OpenNox restriction when the mode changes.
				if !wantButtons[2] {
					t.Fatal("original fixture lost the active ladder Load button")
				}
				wantButtons[2] = false
			}
			for i, button := range buttons {
				if button.Flags.IsEnabled() != wantButtons[i] {
					t.Errorf("rule list button %d enabled = %t, want %t", i, button.Flags.IsEnabled(), wantButtons[i])
				}
			}
			raster := make([]byte, len(frame.Pix)*2)
			for i, pixel := range frame.Pix {
				binary.LittleEndian.PutUint16(raster[2*i:], pixel)
			}
			sum := sha256.Sum256(raster)
			if got := hex.EncodeToString(sum[:]); got != tc.FrameSHA256 {
				t.Errorf("rule list raster %s, original %s", got, tc.FrameSHA256)
			}
			if data.Color2Packed() != tc.ColorWord || data.IsAlphaEnabled() != tc.AlphaEnabled || data.Alpha() != tc.Alpha {
				t.Errorf("rule list changed the active primitive color or alpha")
			}
		})
	}
}
