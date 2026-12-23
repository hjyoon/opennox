package legacy

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unicode/utf16"

	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type serverAccessClassSizeTestRender struct {
	rosterWindowTestRender
	utf16TextRenderer
	widths       map[string]int
	labels       []string
	limits       []int
	measurements int
}

func (r *serverAccessClassSizeTestRender) GetStringSizeWrapped(_ font.Face, text string, maxWidth int) image.Point {
	r.labels = append(r.labels, text)
	r.limits = append(r.limits, maxWidth)
	return image.Pt(r.widths[text], r.height)
}

func (r *serverAccessClassSizeTestRender) GetStringSizeWrappedUTF16(face font.Face, units []uint16, maxWidth int, _ noxrender.TextStyle) image.Point {
	r.measurements++
	return r.GetStringSizeWrapped(face, string(utf16.Decode(units)), maxWidth)
}

func TestServerAccessClassListSizeOriginal454640(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name       string
			Offset     [2]int
			FontHeight int
			Widths     [3]int
			Result     struct {
				Size, End [2]int
				Labels    []string
			}
		}
	}
	raw, err := os.ReadFile("testdata/server_access_class_size_original_454640.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Access class size cases")
	}
	catalog := filepath.Join(t.TempDir(), "classes.json")
	const labels = `{"entries":[
		{"id":"access.c:WARRIOR","vals":[{"str":"WARRIOR"}]},
		{"id":"access.c:WIZARD","vals":[{"str":"WIZARD"}]},
		{"id":"access.c:CONJURER","vals":[{"str":"CONJURER"}]}
	]}`
	if err := os.WriteFile(catalog, []byte(labels), 0600); err != nil {
		t.Fatal(err)
	}
	strings := strman.New()
	if err := strings.ReadJSON(catalog); err != nil {
		t.Fatal(err)
	}
	useServerOptionEditTestStrings(t, strings)
	oldClient, oldList := GetClient, serverAccessWindows.restrictedClasses_6D39C4
	t.Cleanup(func() { GetClient, serverAccessWindows.restrictedClasses_6D39C4 = oldClient, oldList })

	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			render := &serverAccessClassSizeTestRender{
				rosterWindowTestRender: rosterWindowTestRender{height: tc.FontHeight},
				widths: map[string]int{
					"WARRIOR": tc.Widths[0], "WIZARD": tc.Widths[1], "CONJURER": tc.Widths[2],
				},
			}
			GetClient = func() Client { return clientMeterWindowTestClient{render: render} }
			win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 80, 38, nil)
			win.Off = image.Pt(tc.Offset[0], tc.Offset[1])
			serverAccessWindows.restrictedClasses_6D39C4 = win

			right := sizeServerAccessClassList_454640()
			wantSize := image.Pt(tc.Result.Size[0], tc.Result.Size[1])
			wantEnd := image.Pt(tc.Result.End[0], tc.Result.End[1])
			if win.Size() != wantSize || win.EndPos != wantEnd || right != int32(wantEnd.X) {
				t.Errorf("size %v end %v return %d, want %v %v %d", win.Size(), win.EndPos, right, wantSize, wantEnd, wantEnd.X)
			}
			if !slices.Equal(render.labels, tc.Result.Labels) || !slices.Equal(render.limits, []int{0, 0, 0}) {
				t.Errorf("measured %v with width limits %v, want %v with zero limits", render.labels, render.limits, tc.Result.Labels)
			}
			if render.measurements != len(tc.Result.Labels) {
				t.Errorf("measured %d UTF-16 labels, want %d", render.measurements, len(tc.Result.Labels))
			}
		})
	}
}

func TestServerAccessClassSelectionOriginal4549B4(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Flags                           server.ServerFlags
			SelectionBefore, SelectionAfter []uint32
		}
	}
	raw, err := os.ReadFile("testdata/server_access_class_selection_original_4549b4.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Access class selection cases")
	}
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	win := gui.NewScrollListBoxRaw(g, nil, gui.StatusEnabled, 130, 5, 80, 38,
		&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 4, LineHeight: 10, MultiSelect: 1})
	if win == nil {
		t.Fatal("could not create the stock four-slot list")
	}
	slots := (*gui.ScrollListBoxData)(win.WidgetData).SelectionSlots()
	for _, tc := range fixture.Cases {
		t.Run(fmt.Sprintf("flags_%02x_initial_%08x", tc.Flags, tc.SelectionBefore[0]), func(t *testing.T) {
			copy(slots, tc.SelectionBefore)
			initializeServerAccessClassSelection_4549B4(win, tc.Flags)
			if !slices.Equal(slots, tc.SelectionAfter) {
				t.Errorf("selection %v, want %v", slots, tc.SelectionAfter)
			}
		})
	}
}

func TestServerAccessClassSelectionSmallListUsesAvailableSlots(t *testing.T) {
	bank, freeBank := alloc.MakeHigh([]uint32{}, 4)
	t.Cleanup(freeBank)
	copy(bank, []uint32{0xabcdef01, 9, 10, 0xf00dbabe})
	data, freeData := alloc.NewHigh(gui.ScrollListBoxData{})
	t.Cleanup(freeData)
	*data = gui.ScrollListBoxData{Capacity: 2, SelectedIndices: &bank[1]}
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 80, 38, nil)
	win.WidgetData = data.CWidgetData()

	initializeServerAccessClassSelection_4549B4(win, server.ServerRestrictClasses)
	if want := []uint32{0xabcdef01, 0, 1, 0xf00dbabe}; !slices.Equal(bank, want) {
		t.Errorf("selection bank %x, want %x", bank, want)
	}
}
