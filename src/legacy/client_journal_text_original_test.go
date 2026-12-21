package legacy

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"unicode/utf16"

	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type originalJournalTextEvent struct {
	Name      string
	Dim       [4]int32
	Text      string
	Ink, Fill uint32
}

type originalJournalTextCase struct {
	Name, Route, Catalog string
	Present              *bool
	Entries              []struct {
		Key  string
		Kind uint16
	}
	Font, Scroll      int32
	MeasureHeight     *int32
	Seed, NextRNG     int
	Height, Ink, Fill uint32
	Relink            bool
	Trace             []originalJournalTextEvent
}

type journalTextOracleRenderer struct {
	Render2
	data    *noxrender.RenderData
	current originalJournalTextCase
	entries []server.PlayerJournal
	events  []originalJournalTextEvent
}

func (r *journalTextOracleRenderer) Data() *noxrender.RenderData { return r.data }

func (r *journalTextOracleRenderer) note(name, text string, dim [4]int32) {
	r.events = append(r.events, originalJournalTextEvent{
		Name: name, Dim: dim, Text: text, Ink: r.data.TextColorPacked(), Fill: r.data.Color2Packed(),
	})
}

func (r *journalTextOracleRenderer) FontHeight(font.Face) int {
	r.note("font", "", [4]int32{})
	return int(r.current.Font)
}

func (r *journalTextOracleRenderer) GetStringSizeWrapped(_ font.Face, text string, width int) image.Point {
	r.note("measure", text, [4]int32{int32(width)})
	if r.current.Relink {
		if r.current.Route == "build" {
			r.entries[0].Next = &r.entries[2]
		} else {
			r.entries[2].Prev = &r.entries[0]
		}
	}
	units := len(utf16.Encode([]rune(text)))
	height := 6 + 3*(units%5)
	if r.current.MeasureHeight != nil {
		height = int(*r.current.MeasureHeight)
	}
	return image.Pt(units*6, height)
}

func (r *journalTextOracleRenderer) DrawStringWrapped(_ font.Face, text string, at image.Rectangle) int {
	r.note("wrapped", text, [4]int32{int32(at.Min.X), int32(at.Min.Y), int32(at.Dx()), int32(at.Dy())})
	return 1
}

func (r *journalTextOracleRenderer) DrawRectFilledOpaquePacked(x, y, width, height int, packed uint32) {
	if packed != r.data.Color2Packed() {
		panic("journal background must use the secondary color")
	}
	r.note("rect", "", [4]int32{int32(x), int32(y), int32(width), int32(height)})
}

func TestJournalTextMatchesGAMEEXE_469BC0_469D40(t *testing.T) {
	data, err := os.ReadFile("testdata/journal_text_original_469bc0_469d40.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		ExecutableSHA256 string
		Palette          [6]uint32
		Catalogs         map[string]map[string][]string
		Cases            []originalJournalTextCase
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(original.Cases) != 165 {
		t.Fatal("unexpected GAME.EXE journal text reference")
	}

	catalogs := make(map[string]*strman.StringManager)
	for name, labels := range original.Catalogs {
		var records struct {
			Entries []strman.Entry `json:"entries"`
		}
		for key, values := range labels {
			record := strman.Entry{ID: strman.ID(key)}
			for _, value := range values {
				record.Vals = append(record.Vals, strman.Variant{Str: value})
			}
			records.Entries = append(records.Entries, record)
		}
		encoded, err := json.Marshal(records)
		if err != nil {
			t.Fatal(err)
		}
		catalogs[name] = weaponHUDTestCatalog(t, string(encoded))
	}
	catalogs["unloaded"] = strman.New()
	catalog := strman.New()
	world := useLocalizedVariantTestCatalog(t, catalog)

	drawData, free := noxrender.NewRenderData()
	t.Cleanup(free)
	render := &journalTextOracleRenderer{data: drawData}
	front := clientMeterWindowTestClient{render: render}
	player := new(server.Player)
	height := memmap.PtrUint32(0x5D4594, journalContentHeightOffset_6D8524)
	palette := [...]*uint32{
		&clientRenderColors.black, &clientRenderColors.white, &clientRenderColors.yellow,
		memmap.PtrUint32(0x85B3FC, DefaultRedColorOffset_85B7A8),
		memmap.PtrUint32(0x85B3FC, DefaultGrayColorOffset_85B7B8), ClientHighlightColorPtr_853BAC(),
	}
	for i, word := range palette {
		old := *word
		t.Cleanup(func() { *word = old })
		*word = original.Palette[i]
	}
	oldHeight, oldPlayer, oldClient := *height, LocalClientPlayer_853BB0(), GetClient
	t.Cleanup(func() {
		*height, GetClient = oldHeight, oldClient
		SetLocalClientPlayer_853BB0(oldPlayer)
	})
	GetClient = func() Client { return front }

	for _, tc := range original.Cases {
		t.Run(tc.Route+"/"+tc.Name, func(t *testing.T) {
			if chosen := catalogs[tc.Catalog]; chosen != nil {
				catalog.ReplaceWith(chosen)
			} else {
				t.Fatalf("unknown catalog %q", tc.Catalog)
			}
			world.Rand.Logic.Reset(tc.Seed)
			world.Rand.Other.Reset(137)
			SetLocalClientPlayer_853BB0(nil)
			if tc.Present == nil || *tc.Present {
				SetLocalClientPlayer_853BB0(player)
			}
			render.current, render.events = tc, render.events[:0]
			render.entries = make([]server.PlayerJournal, len(tc.Entries))
			player.Journal = nil
			for i, row := range tc.Entries {
				entry := &render.entries[i]
				entry.EntryType = row.Kind
				copy(entry.MessageKeyBuf[:], row.Key)
				if i > 0 {
					entry.Prev = &render.entries[i-1]
					entry.Prev.Next = entry
				} else {
					player.Journal = entry
				}
			}
			*height = 0x11223344
			drawData.SetTextColorPacked(0x07770777)
			drawData.SetColor2Packed(0x061b061b)
			switch tc.Route {
			case "build":
				RebuildClientJournalHeight_469BC0()
			case "draw":
				drawClientJournal_469D40(41, 53, tc.Scroll)
			default:
				t.Fatalf("unknown journal route %q", tc.Route)
			}
			if got := *height; got != tc.Height {
				t.Errorf("journal height = %d, GAME.EXE = %d", got, tc.Height)
			}
			if logic, other := world.Rand.Logic.Index(), world.Rand.Other.Index(); logic != tc.NextRNG || other != 137 {
				t.Errorf("logic/other random indices = %d/%d, GAME.EXE = %d/137", logic, other, tc.NextRNG)
			}
			if drawData.TextColorPacked() != tc.Ink || drawData.Color2Packed() != tc.Fill {
				t.Errorf("journal ink/fill = %#x/%#x, GAME.EXE = %#x/%#x", drawData.TextColorPacked(), drawData.Color2Packed(), tc.Ink, tc.Fill)
			}
			if !slices.Equal(render.events, tc.Trace) {
				t.Errorf("journal events\nGo: %v\nGAME.EXE: %v", render.events, tc.Trace)
			}
		})
	}
}
