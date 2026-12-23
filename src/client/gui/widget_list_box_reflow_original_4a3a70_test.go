package gui

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
)

func TestScrollListReflowOriginal4A3A70(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name                    string
			Heights, InitialBottoms []uint32
			ItemCount, Capacity     uint16
			Offset, Viewport        uint16
			Content                 uint32
			NoSlider                bool
			Result                  struct {
				Offset, Count uint16
				Content       uint32
				Bottoms       []uint32
				Maximum       int32
				ScaleBits     uint32
				SliderValues  []int32
				ThumbY        int
				Value         int32
			}
		}
	}
	raw, err := os.ReadFile("testdata/scroll_list_reflow_original_4a3a70.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original list reflow cases")
	}

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			g := New(nil)
			t.Cleanup(g.alloc.Free)
			t.Cleanup(g.DestroyAll)
			win := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 100, 100, nil)
			win.DrawData().Style = StyleScrollListBox
			capacity := int(tc.Capacity)
			if capacity == 0 {
				capacity = len(tc.Heights) + 1
			}
			items := make([]ScrollListBoxItem, capacity)
			for i, height := range tc.Heights {
				items[i].LineHeight = height
				items[i].ContentBottom = tc.InitialBottoms[i]
			}
			list := ScrollListBoxData{
				Items: &items[0], Capacity: uint16(capacity), ItemCount: tc.ItemCount,
				ContentHeight: tc.Content, ViewportHeight: tc.Viewport, ScrollOffset: tc.Offset,
			}
			win.WidgetData = list.CWidgetData()

			var slider *Window
			var values []int32
			if !tc.NoSlider {
				draw := WindowData{Style: StyleVertSlider, Window: win}
				slider = NewSliderRaw(g, win, StatusEnabled, 0, 0, 12, 100, &draw, &SliderData{Max: 100})
				if slider == nil || slider.LastChild() == nil {
					t.Fatal("could not create the list scrollbar")
				}
				slider.LastChild().SetSize(image.Pt(10, 10))
				slider.LastChild().SetPos(image.Pt(0, 7))
				*sliderData(slider) = SliderData{}
				slider.SetMessageProc(func(win *Window, event WindowEvent) WindowEventResp {
					if event.EventCode() == EventSliderSetValue {
						value, _ := event.EventArgsC()
						values = append(values, int32(value))
					}
					return handleSliderWindowMessage_4B5010(win, event, true, true)
				})
				list.ScrollSlider = slider.C()
			}

			reflowScrollListBox_4A3A70(win, true)
			want := tc.Result
			if list.ContentHeight != want.Content || list.ScrollOffset != want.Offset || list.ItemCount != want.Count {
				t.Errorf("content %d offset %d count %d, want %d %d %d", list.ContentHeight, list.ScrollOffset, list.ItemCount, want.Content, want.Offset, want.Count)
			}
			for i, bottom := range want.Bottoms {
				if items[i].ContentBottom != bottom || items[i].LineHeight != tc.Heights[i] {
					t.Errorf("row %d bottom %d height word %#08x, want %d %#08x", i, items[i].ContentBottom, items[i].LineHeight, bottom, tc.Heights[i])
				}
			}
			if !slices.Equal(values, want.SliderValues) {
				t.Errorf("scrollbar messages %v, want %v", values, want.SliderValues)
			}
			if slider != nil {
				state := sliderData(slider)
				y := slider.LastChild().Offs().Y
				if int32(state.Max) != want.Maximum || state.PixelsPerValueBits != want.ScaleBits ||
					int32(state.Value) != want.Value || y != want.ThumbY {
					t.Errorf("scrollbar max %d scale %#08x value %d thumb y %d, want %d %#08x %d %d",
						state.Max, state.PixelsPerValueBits, state.Value, y, want.Maximum, want.ScaleBits, want.Value, want.ThumbY)
				}
			}
		})
	}
}
