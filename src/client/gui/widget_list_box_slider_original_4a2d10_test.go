package gui

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
)

func TestScrollListSliderOriginal4A2D10(t *testing.T) {
	// GAME.EXE executed the range update and the real vertical value handler
	// under the main loop's 0x0E3F x87 control word.
	type result struct {
		Offset       uint16
		Maximum      int32
		ScaleBits    uint32
		SliderValues []int32
		ThumbY       int
		Value        int32
	}
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name                      string
			Bottoms                   []uint32
			Offset, Viewport          uint16
			Content                   uint32
			RowDelta                  int32
			Align, NoSlider           bool
			SliderHeight, ThumbHeight int
			Results                   struct {
				TowardZero result
			}
		}
	}
	raw, err := os.ReadFile("testdata/scroll_list_slider_original_4a2d10.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original list slider cases")
	}

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			g := New(nil)
			t.Cleanup(g.alloc.Free)
			t.Cleanup(g.DestroyAll)
			list := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 100, 100, nil)
			list.DrawData().Style = StyleScrollListBox
			var items [8]ScrollListBoxItem
			for i, bottom := range tc.Bottoms {
				items[i].ContentBottom = bottom
			}
			data := ScrollListBoxData{
				Items: &items[0], Capacity: uint16(len(items)), ItemCount: uint16(len(tc.Bottoms)),
				ContentHeight: tc.Content, ViewportHeight: tc.Viewport, ScrollOffset: tc.Offset,
			}
			var slider *Window
			var values []int32
			const initialThumbY = 7
			if !tc.NoSlider {
				draw := WindowData{Style: StyleVertSlider, Window: list}
				slider = NewSliderRaw(g, list, StatusEnabled, 0, 0, 12, tc.SliderHeight, &draw, &SliderData{Max: 100})
				if slider == nil || slider.LastChild() == nil {
					t.Fatal("could not create the list scrollbar")
				}
				thumb := slider.LastChild()
				thumb.SetSize(image.Pt(10, tc.ThumbHeight))
				thumb.SetPos(image.Pt(0, initialThumbY))
				*sliderData(slider) = SliderData{}
				slider.SetMessageProc(func(win *Window, event WindowEvent) WindowEventResp {
					if event.EventCode() == EventSliderSetValue {
						value, extra := event.EventArgsC()
						if extra != 0 {
							t.Errorf("scrollbar update has extra argument %#x", extra)
						}
						values = append(values, int32(value))
					}
					return handleSliderWindowMessage_4B5010(win, event, true)
				})
				data.ScrollSlider = slider.C()
			}

			UpdateListBoxScroll_4A2D10(&data, tc.RowDelta, tc.Align)
			got := result{Offset: data.ScrollOffset, SliderValues: values, ThumbY: initialThumbY}
			if slider != nil {
				state := sliderData(slider)
				got.Maximum = int32(state.Max)
				got.ScaleBits = state.PixelsPerValueBits
				got.Value = int32(state.Value)
				got.ThumbY = slider.LastChild().Offs().Y
			}
			want := tc.Results.TowardZero
			if got.Offset != want.Offset || got.Maximum != want.Maximum || got.ScaleBits != want.ScaleBits ||
				got.ThumbY != want.ThumbY || got.Value != want.Value || !slices.Equal(got.SliderValues, want.SliderValues) {
				t.Errorf("offset %d max %d scale %#08x thumb y %d value %d messages %v, want offset %d max %d scale %#08x thumb y %d value %d messages %v",
					got.Offset, got.Maximum, got.ScaleBits, got.ThumbY, got.Value, got.SliderValues,
					want.Offset, want.Maximum, want.ScaleBits, want.ThumbY, want.Value, want.SliderValues)
			}
		})
	}
}

func TestTextScrollListKeepsLiveThumbAlignment(t *testing.T) {
	g := New(nil)
	t.Cleanup(g.alloc.Free)
	t.Cleanup(g.DestroyAll)
	draw := WindowData{Style: StyleScrollListBox}
	list := NewScrollListBoxRaw(g, nil, StatusEnabled, 0, 0, 100, 60, &draw, &ScrollListBoxData{
		Capacity: 4, LineHeight: 10, OwnsScrollbar: 1,
	})
	if list == nil {
		t.Fatal("could not create the text list")
	}
	SetScrollListBoxTextMode(list)
	data := scrollListBoxData(list)
	slider := scrollListBoxWindow(data.ScrollSlider)
	if slider == nil || slider.LastChild() == nil {
		t.Fatal("could not create the text scrollbar")
	}
	slider.SetSize(image.Pt(12, 49))
	thumb := slider.LastChild()
	thumb.SetSize(image.Pt(10, 10))
	*sliderData(slider) = SliderData{}
	data.ViewportHeight, data.ContentHeight, data.ItemCount = 17, 35, 4
	for i, bottom := range [...]uint32{7, 14, 21, 28} {
		data.AllocatedRows()[i].ContentBottom = bottom
	}

	UpdateListBoxScroll_4A2D10(data, 1, true)
	if data.ScrollOffset != 8 || thumb.Offs().Y != 15 {
		t.Errorf("text scroll offset %d, thumb y %d, want 8 and 15", data.ScrollOffset, thumb.Offs().Y)
	}
}
