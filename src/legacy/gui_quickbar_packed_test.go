package legacy

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type quickbarPackedText struct {
	Kind, Text string
	Point      [2]int
	Ink, Shade uint32
}

type quickbarPackedTestRenderer struct {
	meterRasterTestRenderer
	texts []quickbarPackedText
}

func (*quickbarPackedTestRenderer) FontHeight(face font.Face) int {
	if face == nil {
		return 12
	}
	return 10
}

func (*quickbarPackedTestRenderer) GetStringSizeWrappedUTF16(_ font.Face, text []uint16, _ int, _ noxrender.TextStyle) image.Point {
	return image.Pt(5*len(text), 12)
}

func (r *quickbarPackedTestRenderer) recordText(kind, text string, at image.Point) int {
	r.texts = append(r.texts, quickbarPackedText{kind, text, [2]int{at.X, at.Y}, r.Data().TextColorPacked(), r.Data().ColorPacked()})
	return 1
}

func (r *quickbarPackedTestRenderer) DrawString(_ font.Face, text string, pos image.Point) int {
	return r.recordText("plain", text, pos)
}

func (r *quickbarPackedTestRenderer) DrawStringUTF16(_ font.Face, text []uint16, pos image.Point, style noxrender.TextStyle) int {
	kind := "plain"
	if style == noxrender.TextHighlight {
		kind = "highlight"
	}
	return r.recordText(kind, string(utf16.Decode(text)), pos)
}

type quickbarPackedTestClient struct {
	clientMeterWindowTestClient
	hasKey   bool
	bindings [][2]int
}

func (c *quickbarPackedTestClient) GetCtrlEvent() CtrlEventHandler { return c }
func (*quickbarPackedTestClient) Reset()                           {}
func (c *quickbarPackedTestClient) BindingTitle_42E8E0(event keybind.Event, index int) string {
	c.bindings = append(c.bindings, [2]int{int(int32(event)), index})
	if c.hasKey {
		return "V"
	}
	return ""
}

func TestQuickbarPackedCaptionsAgainstGAMEEXE(t *testing.T) {
	const initialInk, initialShade = 0x0C210C21, 0x39CE39CE
	type quickbarCase struct {
		Kind             string
		Point            [2]int
		Width            int
		Row              uint32
		Expanded, HasKey bool
		Palette          [2]uint32
		TextCalls        []quickbarPackedText
		Bindings         [][2]int
		Ink, Shade       uint32
	}

	const white, shadow = 0x001F7FFF, 0x7C0003E0
	base := quickbarCase{Point: [2]int{4, 12}, Width: 31, Palette: [2]uint32{white, shadow}}
	spell, expanded, trap, key, unbound, icon := base, base, base, base, base, base
	spell.Kind, spell.Ink, spell.Shade = "spell", white, shadow
	spell.TextCalls = []quickbarPackedText{{"highlight", "Spell 1", [2]int{2, 11}, white, shadow}}
	expanded.Kind, expanded.Expanded, expanded.Ink, expanded.Shade = "spell", true, initialInk, initialShade
	trap.Kind, trap.Ink, trap.Shade = "trap", white, shadow
	trap.TextCalls = []quickbarPackedText{{"highlight", "Trap 1", [2]int{4, 12}, white, shadow}}
	key.Kind, key.Width, key.HasKey, key.Ink, key.Shade = "key", 34, true, white, initialShade
	key.Bindings = [][2]int{{28, 1}}
	key.TextCalls = []quickbarPackedText{{"plain", "V", [2]int{4, 12}, white, initialShade}}
	unbound.Kind, unbound.Width, unbound.Ink, unbound.Shade = "key", 34, initialInk, initialShade
	unbound.Bindings = [][2]int{{28, 1}}
	icon.Kind, icon.Width, icon.Ink, icon.Shade = "icon-spell", 34, white, initialShade
	icon.TextCalls = []quickbarPackedText{{"plain", "No icon", [2]int{10, 26}, white, initialShade}}
	cases := []quickbarCase{spell, expanded, trap, key, unbound, icon}
	if path := os.Getenv("NOX_ORIGINAL_QUICKBAR_PACKED_CAPTIONS"); path != "" {
		payload, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(payload, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE quickbar fixture")
		}
	}

	path := filepath.Join(t.TempDir(), "strings.json")
	const messages = `{"entries":[
		{"id":"guispell.c:SpellSet","vals":[{"str":"Spell %d"}]},
		{"id":"guispell.c:TrapSet","vals":[{"str":"Trap %d"}]},
		{"id":"guispell.c:NoIcon","vals":[{"str":"No icon"}]}
	]}`
	if err := os.WriteFile(path, []byte(messages), 0600); err != nil {
		t.Fatal(err)
	}
	strings := strman.New()
	if err := strings.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	core := server.New(nil, console.NewMultiPrinter(), strings)
	t.Cleanup(core.Close)
	render := &quickbarPackedTestRenderer{meterRasterTestRenderer: meterRasterTestRenderer{noxrender.NewRender(nil, nil)}}
	t.Cleanup(render.Part.Free)
	loadRenderTestFonts(t, render.GetFonts())
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	render.SetData(data)
	windows := gui.NewHigh(nil)
	t.Cleanup(windows.DestroyAll)
	win := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 34, 34, nil)
	front := &quickbarPackedTestClient{clientMeterWindowTestClient: clientMeterWindowTestClient{render: render}}

	trapRow := memmap.PtrUint8(0x5D4594, trapQuickbarSelectedRowOffset_6D43E0)
	expansion := memmap.PtrUint32(0x5D4594, QuickbarExpandedOffset_6D4918)
	shade := memmap.PtrUint32(0x852978, defaultDarkGrayColorOffset_85297C)
	oldClient, oldServer := GetClient, GetServer
	oldBar, oldFont := mainQuickbarData_5A7968(), quickbarControlStorage.font
	oldTrapRow, oldExpansion, oldWhite, oldShade := *trapRow, *expansion, clientRenderColors.white, *shade
	t.Cleanup(func() {
		GetClient, GetServer = oldClient, oldServer
		worldOwnerStorage.quickbarData_5A7968, quickbarControlStorage.font = oldBar, oldFont
		*trapRow, *expansion, clientRenderColors.white, *shade = oldTrapRow, oldExpansion, oldWhite, oldShade
	})
	GetClient = func() Client { return front }
	GetServer = func() Server { return clientInformTestServer{core: core} }
	var bar [quickbarSelectedRowFieldOffset + 1]byte
	worldOwnerStorage.quickbarData_5A7968 = unsafe.Pointer(&bar[0])
	quickbarControlStorage.font = render.GetFonts().FontPtrByName(noxfont.SmallName)

	mismatches := make(map[string]int)
	differences, textCalls, bindings := 0, 0, 0
	for _, tc := range cases {
		bar[quickbarSelectedRowFieldOffset], *trapRow = byte(tc.Row), byte(tc.Row)
		*expansion = uint32(bool2int(tc.Expanded))
		win.SetUserDataWord(tc.Row)
		win.SetPos(image.Pt(tc.Point[0], tc.Point[1]))
		win.SetSize(image.Pt(tc.Width, 34))
		render.texts, front.bindings = render.texts[:0], front.bindings[:0]
		front.hasKey = tc.HasKey
		clientRenderColors.white, *shade = tc.Palette[0], tc.Palette[1]
		data.SetTextColorPacked(initialInk)
		data.SetColorPacked(initialShade)
		status := 1
		switch tc.Kind {
		case "spell":
			status = drawQuickbarSpellSet_45F9B0(win, nil)
		case "trap":
			status = drawQuickbarTrapSet_45FAC0(win, nil)
		case "key":
			status = drawQuickbarKey_45F5D0(win, nil)
		case "icon-spell", "icon-ability", "icon-ability-ready":
			drawQuickbarButtonIcon(nil, int32(tc.Point[0]), int32(tc.Point[1]))
		default:
			t.Fatalf("unknown quickbar draw %q", tc.Kind)
		}
		textCalls += len(tc.TextCalls)
		bindings += len(tc.Bindings)
		if status == 1 && slices.Equal(render.texts, tc.TextCalls) && slices.Equal(front.bindings, tc.Bindings) &&
			data.TextColorPacked() == tc.Ink && data.ColorPacked() == tc.Shade {
			continue
		}
		differences++
		mismatches[tc.Kind]++
		if mismatches[tc.Kind] <= 2 {
			t.Logf("%s row %d point %v width %d expanded=%t: text %v want %v, bindings %v want %v, colors %08x/%08x want %08x/%08x (status %d)",
				tc.Kind, tc.Row, tc.Point, tc.Width, tc.Expanded, render.texts, tc.TextCalls, front.bindings, tc.Bindings,
				data.TextColorPacked(), data.ColorPacked(), tc.Ink, tc.Shade, status)
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d quickbar draws differ from GAME.EXE: %v", differences, len(cases), mismatches)
	}
	t.Logf("matched %d quickbar draws, %d text calls and %d bindings", len(cases), textCalls, bindings)
}
