//go:build cgo

package legacy

import (
	"image"
	"log/slog"
	"strconv"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestDrawClipRect49F6F0CEntry(t *testing.T) {
	for _, tc := range []struct {
		name   string
		bounds image.Rectangle
		x, y   int32
		w, h   int32
		want   image.Rectangle
	}{
		{"minimap", image.Rect(0, 0, 1024, 768), 0, 299, 170, 170, image.Rect(0, 299, 170, 469)},
		{"inventory viewport", image.Rect(0, 0, 1024, 768), 254, 13, 260, 150, image.Rect(254, 13, 514, 163)},
		{"clipped", image.Rect(10, 20, 100, 80), -5, 15, 120, 50, image.Rect(10, 20, 100, 65)},
		{"one pixel", image.Rect(0, 0, 10, 10), 9, 9, 1, 1, image.Rect(9, 9, 10, 10)},
		{"touch right", image.Rect(0, 0, 10, 10), 10, 0, 5, 5, image.Rectangle{}},
		{"touch bottom", image.Rect(0, 0, 10, 10), 0, 10, 5, 5, image.Rectangle{}},
		{"outside", image.Rect(0, 0, 10, 10), -20, -20, 5, 5, image.Rectangle{}},
		{"zero width", image.Rect(0, 0, 10, 10), 1, 1, 0, 5, image.Rectangle{}},
		{"zero height", image.Rect(0, 0, 10, 10), 1, 1, 5, 0, image.Rectangle{}},
		{"negative width", image.Rect(0, 0, 10, 10), 5, 1, -4, 5, image.Rectangle{}},
		{"negative height", image.Rect(0, 0, 10, 10), 1, 5, 5, -4, image.Rectangle{}},
		{"signed overflow", image.Rect(0, 0, 10, 10), 2147483647, 1, 2, 5, image.Rectangle{}},
	} {
		for _, enabled := range []bool{false, true} {
			t.Run(tc.name+map[bool]string{false: "/disabled", true: "/enabled"}[enabled], func(t *testing.T) {
				data, free := noxrender.NewRenderDataHigh()
				defer free()
				if unsafe.Sizeof(uintptr(0)) > 4 && uintptr(data.C()) <= 0xFFFFFFFF {
					t.Fatal("fixture must exercise a C-owned pointer above 4 GiB")
				}
				data.SetRenderBounds(tc.bounds)
				data.SetClip(enabled)
				oldClip := image.Rect(2, 3, 8, 9)
				oldClip2 := image.Rect(2, 3, 7, 8)
				data.SetImageClipBounds(oldClip)
				data.SetPrimitiveClipBounds(oldClip2)
				before := *data
				got := drawClipRectCEntry49F6F0(data, tc.x, tc.y, tc.w, tc.h)
				if tc.want.Empty() {
					if got != 0 || *data != before {
						t.Fatalf("empty intersection result=%d or render data changed", got)
					}
					return
				}
				if got != 1 || data.ImageClipBounds() != tc.want || data.PrimitiveClipBounds() != (image.Rectangle{Min: tc.want.Min, Max: tc.want.Max.Sub(image.Pt(1, 1))}) {
					t.Fatalf("result=%d clip=%v inclusive=%v; want success=1 clip=%v", got, data.ImageClipBounds(), data.PrimitiveClipBounds(), tc.want)
				}
				data.SetImageClipBounds(oldClip)
				data.SetPrimitiveClipBounds(oldClip2)
				if *data != before {
					t.Fatal("clip setup changed the enable flag, render bounds, or other render state")
				}
			})
		}
	}
}

func TestDrawClipRestoreKeepsSignedBounds(t *testing.T) {
	data, free := noxrender.NewRenderData()
	defer free()
	restore := useDrawClipTestData(data)
	defer restore()

	clip := image.Rect(-18, -4, 103, 140)
	secondary := image.Rect(-27, -5, 177, 202)
	data.SetImageClipBounds(clip)
	data.SetPrimitiveClipBounds(secondary)
	sub_49F6D0(3)
	nox_xxx_wndDraw_49F7F0()

	data.SetImageClipBounds(image.Rect(11, 12, 13, 14))
	data.SetPrimitiveClipBounds(image.Rect(21, 22, 23, 24))
	sub_49F6D0(0)
	nox_xxx_wndDraw_49F7F0()
	if got := sub_49F860(); got != 177 {
		t.Fatalf("saved secondary right edge = %d, want 177", got)
	}
	if data.ImageClipBounds() != clip || data.PrimitiveClipBounds() != secondary {
		t.Fatalf("restored rectangles = %v, %v, want %v, %v", data.ImageClipBounds(), data.PrimitiveClipBounds(), clip, secondary)
	}
	if got := sub_49F6D0(0); got != 3 || sub_49F860() != 0 {
		t.Fatalf("restored clip flag = %d, want 3 and an empty save", got)
	}
}

func TestDrawClipHorizontal49F780CEntry(t *testing.T) {
	data, free := noxrender.NewRenderDataHigh()
	defer free()
	restore := useDrawClipTestData(data)
	defer restore()
	data.SetRenderBounds(image.Rect(-20, -25, 40, 50))
	before := image.Rect(-8, -5, 13, 21)
	inclusive := image.Rect(-8, -5, 12, 20)
	for _, tc := range []struct {
		name        string
		left, right int32
		want        image.Rectangle
	}{
		{"left clamped", -17, 7, image.Rect(-8, -5, 7, 21)},
		{"right clamped", -1, 20, image.Rect(-1, -5, 13, 21)},
		{"single column", 12, 13, image.Rect(12, -5, 13, 21)},
		{"touch right", 13, 20, image.Rectangle{}},
		{"inverted", 10, -10, image.Rectangle{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data.SetImageClipBounds(before)
			data.SetPrimitiveClipBounds(inclusive)
			saved := *data
			got := drawClipHorizontalCEntry49F780(tc.left, tc.right)
			if tc.want.Empty() {
				if got != 0 || *data != saved {
					t.Fatalf("empty horizontal clip returned %d or modified render data", got)
				}
				return
			}
			end := image.Rectangle{Min: tc.want.Min, Max: tc.want.Max.Sub(image.Pt(1, 1))}
			if got != 1 || data.ImageClipBounds() != tc.want || data.PrimitiveClipBounds() != end {
				t.Fatalf("horizontal clip returned %d with bounds %v and %v, want 1 with %v and %v", got, data.ImageClipBounds(), data.PrimitiveClipBounds(), tc.want, end)
			}
		})
	}
}

func TestDrawClipRect49F6F0MinimapPixels(t *testing.T) {
	data, free := noxrender.NewRenderDataHigh()
	defer free()
	bounds := image.Rect(0, 0, 320, 240)
	data.SetRenderBounds(bounds)
	data.SetClip(true)
	data.SetImageClipBounds(bounds)
	data.SetPrimitiveClipBounds(image.Rect(0, 0, 319, 239))
	clip := image.Rect(0, 93, 53, 146)
	if got := drawClipRectCEntry49F6F0(data, 0, 93, 53, 53); got != 1 {
		t.Fatalf("minimap clip setup returned %d, want 1", got)
	}
	for _, radius := range []int{2, 3, 4, 5, 6} {
		t.Run(strconv.Itoa(radius), func(t *testing.T) {
			pix := noximage.NewImage16(bounds)
			r := noxrender.NewRender(slog.Default(), nil)
			r.SetData(data)
			r.SetPixBuffer(pix)
			cl := noxcolor.RGB5551Color(255, 255, 0)
			for _, p := range []image.Point{
				clip.Min.Add(image.Pt(20, 20)),
				image.Pt(0, 110), image.Pt(52, 110),
				image.Pt(20, 93), image.Pt(20, 145),
				image.Pt(70, 110), image.Pt(20, 70), image.Pt(20, 170),
			} {
				r.DrawPoint(p, radius, cl)
				r.DrawCircle(p.X, p.Y, 3, cl)
			}
			r.DrawLine(image.Pt(0, 70), image.Pt(100, 170), cl)
			changed := 0
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					if pix.Pix[pix.PixOffset(x, y)] == 0 {
						continue
					}
					changed++
					if !image.Pt(x, y).In(clip) {
						t.Fatalf("minimap marker leaked to (%d,%d) outside %v", x, y, clip)
					}
				}
			}
			if changed == 0 {
				t.Fatal("in-bounds minimap markers were not drawn")
			}
		})
	}
}
