package legacy

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type disconnectWindowTestClient struct {
	Client
	front    *client.Client
	renderer *statusIconTestRenderer
	mouse    image.Point
}

func (c *disconnectWindowTestClient) Cli() *client.Client      { return c.front }
func (c *disconnectWindowTestClient) R2() Render2              { return c.renderer }
func (c *disconnectWindowTestClient) GetMousePos() image.Point { return c.mouse }

func TestDisconnectWindowsOriginal4AB260(t *testing.T) {
	var original struct {
		ExecutableSHA256 string
		Creation         []struct {
			Name                      string
			InitialCanvas, FileCanvas [2]int32
			Template, Indicator       [4]int
			IndicatorFlags            gui.StatusFlags
			Dialog, Offset, IconDraw  [2]int
			Result                    int
		}
		Keys []struct {
			Name   string
			Event  int
			Key    uint32
			State  uint32
			Cursor [2]int
			Result int
			Mouse  []uint32
		}
	}
	data, err := os.ReadFile("testdata/disconnect_windows_original_4ab260.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(original.Creation) != 3 || len(original.Keys) != 9 {
		t.Fatal("unexpected GAME.EXE reference")
	}

	windows := gui.NewHigh(nil)
	c := &disconnectWindowTestClient{front: &client.Client{GUI: windows}, renderer: new(statusIconTestRenderer)}
	oldClient, oldLoad, oldWindow := GetClient, Nox_xxx_gLoadImg, Nox_new_window_from_file
	oldDisplay := *clientDisplayStorageNative
	oldDialog, oldIndicator := disconnectDialog_7141C8, disconnectIndicator_7141D0
	t.Cleanup(func() {
		windows.DestroyAll()
		GetClient, Nox_xxx_gLoadImg, Nox_new_window_from_file = oldClient, oldLoad, oldWindow
		*clientDisplayStorageNative = oldDisplay
		disconnectDialog_7141C8, disconnectIndicator_7141D0 = oldDialog, oldIndicator
	})
	GetClient = func() Client { return c }
	var imageName string
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		imageName = name
		return nil
	}
	for _, tc := range original.Creation {
		t.Run(tc.Name, func(t *testing.T) {
			clientDisplayStorageNative.width, clientDisplayStorageNative.height = tc.InitialCanvas[0], tc.InitialCanvas[1]
			Nox_new_window_from_file = func(name string, proc gui.WindowFunc) *gui.Window {
				if name != "discon.wnd" {
					t.Fatalf("opened %q, want discon.wnd", name)
				}
				clientDisplayStorageNative.width, clientDisplayStorageNative.height = tc.FileCanvas[0], tc.FileCanvas[1]
				return windows.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusAbove|gui.StatusBorder,
					tc.Template[0], tc.Template[1], tc.Template[2], tc.Template[3], proc)
			}
			t.Cleanup(windows.DestroyAll)
			if got := CreateDisconnectWindows_4AB260(); got != tc.Result || imageName != "DisconnectIcon" {
				t.Fatalf("create result=%d sprite=%q, want %d DisconnectIcon", got, imageName, tc.Result)
			}
			dialog, indicator := disconnectDialog_7141C8, disconnectIndicator_7141D0
			indicatorOrigin := image.Pt(tc.Indicator[0], tc.Indicator[1])
			if indicator.Offs() != indicatorOrigin || indicator.Size() != image.Pt(tc.Indicator[2], tc.Indicator[3]) ||
				indicator.GetFlags() != tc.IndicatorFlags {
				t.Fatalf("indicator origin=%v size=%v flags=%v, want %v flags=%v",
					indicator.Offs(), indicator.Size(), indicator.GetFlags(), tc.Indicator, tc.IndicatorFlags)
			}
			dialogOrigin := image.Pt(tc.Dialog[0], tc.Dialog[1])
			if got := dialog.Offs(); got != dialogOrigin {
				t.Fatalf("dialog at %v, GAME.EXE at %v", got, dialogOrigin)
			}
			indicator.DrawData().SetImagePoint(image.Pt(tc.Offset[0], tc.Offset[1]))
			c.renderer.draws = c.renderer.draws[:0]
			indicator.Draw()
			if !slices.Equal(c.renderer.draws, []image.Point{image.Pt(tc.IconDraw[0], tc.IconDraw[1])}) {
				t.Fatalf("indicator draws at %v, GAME.EXE at %v", c.renderer.draws, tc.IconDraw)
			}
			canvas := image.Pt(int(tc.FileCanvas[0]), int(tc.FileCanvas[1]))
			windows.ResizeCanvas(canvas, canvas.Add(image.Pt(162, 132)))
			if indicator.Offs() != indicatorOrigin.Add(image.Pt(162, 66)) || dialog.Offs() != dialogOrigin.Add(image.Pt(81, 66)) {
				t.Fatalf("canvas resize moved indicator to %v and dialog to %v", indicator.Offs(), dialog.Offs())
			}

			esc := gui.AsWindowEvent(gui.EventKeyPress, 1, gui.KeyPressWord)
			if !gui.EventRespBool(dialog.DispatchInputEvent(esc)) {
				t.Fatal("the installed disconnect key callback did not consume Escape")
			}
			var gotMouse []uint32
			dialog.SetInputProc(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				if _, ok := ev.(*gui.WindowMouseState); ok {
					packed, value := ev.EventArgsC()
					gotMouse = []uint32{uint32(ev.EventCode()), uint32(packed), uint32(value)}
					return nil
				}
				return disconnectDialogKeyProc_4AB340(win, ev)
			})
			for _, key := range original.Keys {
				t.Run(key.Name, func(t *testing.T) {
					c.mouse = image.Pt(key.Cursor[0], key.Cursor[1])
					gotMouse = nil
					ev := gui.AsWindowEvent(key.Event, uintptr(key.Key), uintptr(key.State))
					got := gui.EventRespInt(dialog.DispatchInputEvent(ev))
					if got != key.Result || !slices.Equal(gotMouse, key.Mouse) {
						t.Fatalf("result %d with mouse %v, GAME.EXE %d with mouse %v", got, gotMouse, key.Result, key.Mouse)
					}
				})
			}
			windows.DestroyAll()
			if disconnectDialog_7141C8 != nil || disconnectIndicator_7141D0 != nil {
				t.Fatal("disconnect windows retained stale references after GUI teardown")
			}
		})
	}
}
