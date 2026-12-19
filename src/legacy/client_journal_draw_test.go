package legacy

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
	"slices"
	"testing"
	"unicode/utf16"

	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type journalDrawTestRender struct {
	*hudTextTestRender
}

func (r *journalDrawTestRender) DrawRectFilledOpaque(x, y, w, h int, _ color.Color) {
	r.noteDraw("rect", [4]int{x, y, w, h}, "")
}

func (r *journalDrawTestRender) DrawRectFilledOpaquePacked(x, y, w, h int, ink uint32) {
	if ink != r.Data().Color2Packed() {
		panic("journal background must use the secondary color")
	}
	r.noteDraw("rect", [4]int{x, y, w, h}, "")
}

func (r *journalDrawTestRender) GetStringSizeWrapped(face font.Face, text string, width int) image.Point {
	return r.GetStringSizeWrappedUTF16(face, utf16.Encode([]rune(text)), width, noxrender.TextPlain)
}

func (r *journalDrawTestRender) GetStringSizeWrappedUTF16(face font.Face, units []uint16, width int, style noxrender.TextStyle) image.Point {
	size := r.hudTextTestRender.GetStringSizeWrappedUTF16(face, units, width, style)
	size.Y += 2 * (len(units) % 3)
	return size
}

func (r *journalDrawTestRender) DrawStringWrapped(face font.Face, text string, rect image.Rectangle) int {
	return r.DrawStringWrappedUTF16(face, utf16.Encode([]rune(text)), rect, noxrender.TextPlain)
}

func (r *journalDrawTestRender) DrawStringWrappedUTF16(_ font.Face, units []uint16, rect image.Rectangle, style noxrender.TextStyle) int {
	if style != noxrender.TextPlain {
		panic("unexpected journal text style")
	}
	r.noteDraw("wrapped", [4]int{rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy()}, string(utf16.Decode(units)))
	return 1
}

func TestJournalDrawAgainstGAMEEXE(t *testing.T) {
	const black, white, quest, changeColor = 0x80000000, 0x001F7FFF, 0x001F03E0, 0x00110000
	type journalCase struct {
		Present, Change bool
		Kinds           []uint16
		Pos             [2]int32
		Scroll          int32
		Height          int
		Palette         [6]uint32
		Ink, Fill       uint32
		Events          []shopTradeDrawEvent
	}
	cases := []journalCase{{
		Present: true, Change: true, Kinds: []uint16{2, 1}, Pos: [2]int32{41, 53}, Height: 8,
		Palette: [6]uint32{black, white, 0x7FFF7FE0, quest, 0x7C000420, 0x7FFF001F}, Ink: quest ^ changeColor, Fill: black,
		Events: []shopTradeDrawEvent{
			{"rect", [4]int{41, 53, 260, 150}, "", 0x07770777},
			{"measure", [4]int{240}, " 완료됨", 0x07770777}, {"wrapped", [4]int{51, 53, 240}, " 완료됨", white},
			{"measure", [4]int{240}, "Quest Ready", white}, {"wrapped", [4]int{51, 71, 240}, "Quest Ready", quest ^ changeColor},
		},
	}}
	if path := os.Getenv("NOX_ORIGINAL_JOURNAL_DRAW"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE journal fixture")
		}
	}
	render := &journalDrawTestRender{hudTextTestRender: newHUDTextTestRender(t)}
	front := clientMeterWindowTestClient{render: render}
	catalog := [][2]string{{"Journal:QuestLabel", "Quest"}, {"Journal:CompletedLabel", "Done"}, {"Journal:HintLabel", "Hint"}}
	messages := [...]string{"Ready", "완료됨", "Read the note", "A long story", "Signal", "Last page"}
	for i := 0; i < 12; i++ {
		catalog = append(catalog, [2]string{fmt.Sprintf("Journal:Entry%d", i), messages[i%len(messages)]})
	}
	world := newCaptionTestWorld(t, catalog...)
	player := world.Players.ByIndRaw(1)
	palette := [...]*uint32{
		&clientRenderColors.black, &clientRenderColors.white, &clientRenderColors.yellow,
		memmap.PtrUint32(0x85B3FC, DefaultRedColorOffset_85B7A8),
		memmap.PtrUint32(0x85B3FC, DefaultGrayColorOffset_85B7B8), ClientHighlightColorPtr_853BAC(),
	}
	var oldPalette [len(palette)]uint32
	for i, ink := range palette {
		oldPalette[i] = *ink
	}
	oldClient, oldServer, oldPlayer := GetClient, GetServer, LocalClientPlayer_853BB0()
	t.Cleanup(func() {
		for i, ink := range palette {
			*ink = oldPalette[i]
		}
		GetClient, GetServer = oldClient, oldServer
		SetLocalClientPlayer_853BB0(oldPlayer)
	})
	GetClient = func() Client { return front }
	GetServer = func() Server { return clientInformTestServer{core: world} }

	differences, events := 0, 0
	for i, tc := range cases {
		entries := make([]server.PlayerJournal, len(tc.Kinds))
		for i, kind := range tc.Kinds {
			entry := &entries[i]
			copy(entry.MessageKeyBuf[:], fmt.Sprintf("Entry%d", i))
			entry.EntryType = kind
			if i+1 < len(entries) {
				entry.Next = &entries[i+1]
			}
			if i > 0 {
				entry.Prev = &entries[i-1]
			}
		}
		player.Journal = nil
		if len(entries) != 0 {
			player.Journal = &entries[0]
		}
		SetLocalClientPlayer_853BB0(nil)
		if tc.Present {
			SetLocalClientPlayer_853BB0(player)
		}
		for i, ink := range palette {
			*ink = tc.Palette[i]
		}
		render.Data().SetTextColorPacked(0x07770777)
		render.Data().SetColor2Packed(0x061B061B)
		render.fontHeight, render.events, render.afterMeasure = tc.Height, nil, nil
		if tc.Change {
			render.afterMeasure = func() {
				for _, ink := range palette[1:] {
					*ink ^= changeColor
				}
				render.afterMeasure = nil
			}
		}
		drawClientJournal_469D40(tc.Pos[0], tc.Pos[1], tc.Scroll)
		events += len(tc.Events)
		if render.Data().TextColorPacked() != tc.Ink || render.Data().Color2Packed() != tc.Fill || !slices.Equal(render.events, tc.Events) {
			if differences == 0 {
				t.Logf("case %d: text/fill = %#08x/%#08x, want %#08x/%#08x\n got %v\nwant %v",
					i, render.Data().TextColorPacked(), render.Data().Color2Packed(), tc.Ink, tc.Fill, render.events, tc.Events)
			}
			differences++
		}
	}
	if differences != 0 {
		t.Fatalf("%d/%d journal draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("GAME.EXE journal: %d calls and %d draw events", len(cases), events)
}
