package opennox

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unicode/utf16"

	"github.com/opennox/lobby"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/discover"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestNoxWorldLabelWidthLowByte43BC10(t *testing.T) {
	// GAME.EXE 0043BC10 with 0043F840 reporting ten pixels per code unit.
	// The first retry measures the full label again before shortening it.
	for _, tc := range []struct{ width, kept, calls int }{
		{10, 0, 12}, {19, 0, 12}, {20, 1, 11}, {99, 8, 4}, {100, 9, 3},
		{109, 9, 3}, {110, 10, 1}, {255, 10, 1}, {266, 0, 12},
		{355, 8, 4}, {356, 9, 3}, {366, 10, 1}, {-156, 9, 3},
	} {
		const text = "ABCDEFGHIJ"
		label := utf16.Encode([]rune(text))
		calls := 0
		legacy.ClipWOLRowLabel_43BC10(label, tc.width, func(s []uint16) int {
			calls++
			return 10 * len(s)
		})
		if got := alloc.GoString16S(label); got != text[:tc.kept] || calls != tc.calls {
			t.Errorf("width %d: %q in %d calls, want %q in %d", tc.width, got, calls, text[:tc.kept], tc.calls)
		}
	}
}

func TestNoxWorldNameColumnMatchesOriginal43B7C0(t *testing.T) {
	type measurement struct {
		Text  string
		Width int
	}
	var fixture struct {
		GameExeSHA256 string
		Widths        map[string]int
		DefaultWidth  int
		Cases         []struct {
			Name, Input, IP, Output string
			Port                    int
			Measurements            []measurement
		}
	}
	raw, err := os.ReadFile("testdata/nox_world_name_row_original_43b7c0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Nox World server-name cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			rows := noxWorldServerRows([]discover.Server{{Game: lobby.Game{
				Name: tc.Input, Address: tc.IP, Port: tc.Port,
			}}}, noxWorldTestLocalize)
			if len(rows) != 1 {
				t.Fatalf("got %d rows, want one", len(rows))
			}
			if input := tc.Measurements[0].Text; rows[0].name != input {
				t.Errorf("name before measuring is %q, want %q", rows[0].name, input)
			}
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			column := gui.NewScrollListBoxRaw(g, nil, gui.StatusEnabled|gui.StatusOneLine, 0, 0, 100, 50,
				&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 1, LineHeight: 10})
			var measurements []measurement
			noxWorldAddListLine(column, rows[0].name, func(label []uint16) int {
				var width int
				for _, ch := range label {
					if glyph, ok := fixture.Widths[string(rune(ch))]; ok {
						width += glyph
					} else {
						width += fixture.DefaultWidth
					}
				}
				measurements = append(measurements, measurement{Text: string(utf16.Decode(label)), Width: width})
				return width
			})
			data := (*gui.ScrollListBoxData)(column.WidgetData)
			item := data.AllocatedRows()[0]
			if name := alloc.GoString16S(item.Text[:]); name != tc.Output || !slices.Equal(measurements, tc.Measurements) {
				t.Errorf("display name %q and measurements %v, want %q and %v", name, measurements, tc.Output, tc.Measurements)
			}
		})
	}
}
