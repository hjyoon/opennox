package legacy

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/datapath"
	playerlib "github.com/opennox/libs/player"
	spelllib "github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type bookListTestRender struct {
	tradeDrawTestRender
	changeEntry func()
}

func (r *bookListTestRender) DrawImageAt(img *noxrender.Image, at image.Point) {
	r.noteDraw("image", [4]int{at.X, at.Y}, r.images[img])
}

func (r *bookListTestRender) GetStringSizeWrapped(face font.Face, label string, width int) image.Point {
	return r.GetStringSizeWrappedUTF16(face, utf16.Encode([]rune(label)), width, noxrender.TextPlain)
}

func (r *bookListTestRender) GetStringSizeWrappedUTF16(_ font.Face, units []uint16, width int, style noxrender.TextStyle) image.Point {
	if style != noxrender.TextPlain {
		panic("unexpected book list text style")
	}
	r.noteDraw("measure", [4]int{width}, string(utf16.Decode(units)))
	if r.changeEntry != nil {
		r.changeEntry()
		r.changeEntry = nil
	}
	return image.Pt(len(units)*5, r.fontHeight)
}

func (r *bookListTestRender) DrawString(face font.Face, label string, at image.Point) int {
	return r.DrawStringUTF16(face, utf16.Encode([]rune(label)), at, noxrender.TextPlain)
}

type bookListTestClient struct {
	clientMeterWindowTestClient
	flips  map[*ImageRef]string
	render *bookListTestRender
}

func (c bookListTestClient) Nox_video_drawAnimatedImageOrCursorAt(ref *ImageRef, at image.Point) {
	c.render.noteDraw("flip", [4]int{at.X, at.Y}, c.flips[ref])
}

func TestBookListDrawAgainstGAMEEXE(t *testing.T) {
	const normal, disabled = 0x001F7FFF, 0x7C0003E0
	type bookListCase struct {
		Mode, Contents, Page, Count, Hidden, Chosen, RowHeight, Ink uint32
		GuideTab, ChangeEntry, LeftHidden, RightHidden              bool
		Class                                                       uint8
		Pos                                                         [2]int
		Palette                                                     [2]uint32
		FontHeight, Result                                          int
		Events                                                      []shopTradeDrawEvent
	}
	cases := []bookListCase{{
		Mode: 1, Contents: 1, Count: 5, Hidden: 2, Class: uint8(playerlib.Conjurer), Pos: [2]int{42, 18},
		GuideTab: true, ChangeEntry: true, LeftHidden: true, Palette: [2]uint32{normal, disabled},
		FontHeight: 12, RowHeight: 14, Ink: normal, Result: 1,
		Events: []shopTradeDrawEvent{
			{"image", [4]int{18, -58}, "book", normal}, {"image", [4]int{18, -58}, "guide", normal},
			{"measure", [4]int{128}, "Guide 1", disabled}, {"text", [4]int{103, 37}, "Guide 9 정령", disabled},
			{"measure", [4]int{128}, "Guide 2", normal}, {"text", [4]int{103, 51}, "Guide 2", normal},
			{"measure", [4]int{128}, "Guide 3", normal}, {"text", [4]int{103, 65}, "Guide 3", normal},
		},
	}}
	if path := os.Getenv("NOX_ORIGINAL_BOOK_DRAW"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE book fixture")
		}
	}

	r := noxrender.NewRender(nil, nil)
	t.Cleanup(r.Part.Free)
	t.Cleanup(r.GetBag().Free)
	loadRenderTestFonts(t, r.GetFonts())
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	r.SetData(data)
	render := &bookListTestRender{tradeDrawTestRender: tradeDrawTestRender{shopTradeTestRender: shopTradeTestRender{
		meterRasterTestRenderer: meterRasterTestRenderer{r}, images: make(map[*noxrender.Image]string),
	}}}
	images := loadRenderTestImages(t, &render.shopTradeTestRender, []string{"book", "spells", "guide"})
	windows := gui.NewHigh(nil)
	t.Cleanup(windows.DestroyAll)
	root := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 300, 260, nil)
	left := windows.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 1, 1, nil)
	right := windows.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 1, 1, nil)
	forward, backward := new(ImageRef), new(ImageRef)

	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	loadBookListTestSpells(t, world)
	player := world.Players.ByIndRaw(1)

	count := game2BookU(1047508)
	entries := memmap.PtrT[[24]uint32](0x5D4594, 1046960)
	normalInk := game2BookU(bookTextColorOffset_6D3EF4)
	disabledInk := game2BookU(bookDisabledEntryColorOffset_6D3EF8)
	oldCount, oldEntries, oldNormal, oldDisabled := *count, *entries, *normalInk, *disabledInk
	oldState, oldWindows, oldDetails := *clientBookStateStorage, *bookWindowStorage, *bookDetailStorage
	oldClient, oldServer, oldGuides := GetClient, GetServer, fieldGuides
	oldTitle, oldAbility := Nox_xxx_spellTitle_424930, AbilityDisplayName_425260
	t.Cleanup(func() {
		*count, *entries, *normalInk, *disabledInk = oldCount, oldEntries, oldNormal, oldDisabled
		*clientBookStateStorage, *bookWindowStorage, *bookDetailStorage = oldState, oldWindows, oldDetails
		GetClient, GetServer, fieldGuides = oldClient, oldServer, oldGuides
		Nox_xxx_spellTitle_424930, AbilityDisplayName_425260 = oldTitle, oldAbility
	})
	GetServer = func() Server { return clientInformTestServer{core: world} }
	front := bookListTestClient{
		clientMeterWindowTestClient{render: render},
		map[*ImageRef]string{forward: "forward", backward: "backward"}, render,
	}
	GetClient = func() Client { return front }
	*bookWindowStorage = clientBookWindows{background: images[0].C(), spellTabLit: images[1].C(), guideTabLit: images[2].C()}
	*bookDetailStorage = clientBookDetails{leftArrow: left, rightArrow: right, forward: forward, backward: backward}
	makeTitle := func(category string, id int) string {
		if id == 9 {
			return category + " 9 정령"
		}
		return fmt.Sprintf("%s %d", category, id)
	}
	for id := 1; id <= 9; id++ {
		fieldGuides[id] = fieldGuideEntry{thingType: 1, name: alloc.InternCString16(makeTitle("Guide", id))}
	}
	Nox_xxx_spellTitle_424930 = func(id int) (string, bool) { return makeTitle("Spell", id), true }
	AbilityDisplayName_425260 = func(id int) string { return makeTitle("Ability", id) }

	differences, eventCount := 0, 0
	for i, tc := range cases {
		root.SetOffs(image.Pt(tc.Pos[0], tc.Pos[1]))
		left.Show()
		right.Show()
		player.Info().SetPlayerClass(playerlib.Class(tc.Class))
		*clientBookStateStorage = clientBookState{
			playerWord: uintptr(player.C()), pageMode: tc.Mode, guideMode: uint32(bool2int(tc.GuideTab)),
			showDetailPage: tc.Contents, entryIndex: tc.Chosen, listPage: tc.Page, hiddenEntryCount: tc.Hidden,
		}
		for index := range entries {
			entries[index] = uint32(1 + index%8)
		}
		*count, *normalInk, *disabledInk = tc.Count, tc.Palette[0], tc.Palette[1]
		render.fontHeight, render.events, render.changeEntry = tc.FontHeight, nil, nil
		if tc.ChangeEntry {
			render.changeEntry = func() {
				rows := 141/(tc.FontHeight+2) - 1
				entries[2*rows*int(tc.Page)] = 9
			}
		}
		data.SetTextColorPacked(0x07770777)
		got := drawBookList_45BD40(root, nil)
		eventCount += len(tc.Events)
		if got != tc.Result || clientBookStateStorage.lineHeight != tc.RowHeight ||
			left.GetFlags().IsHidden() != tc.LeftHidden || right.GetFlags().IsHidden() != tc.RightHidden ||
			data.TextColorPacked() != tc.Ink || !slices.Equal(render.events, tc.Events) {
			if differences == 0 {
				t.Logf("case %d: draw state = (%d, %d, %t, %t, %#08x), want (%d, %d, %t, %t, %#08x)\n got %v\nwant %v",
					i, got, clientBookStateStorage.lineHeight, left.GetFlags().IsHidden(), right.GetFlags().IsHidden(),
					data.TextColorPacked(), tc.Result, tc.RowHeight, tc.LeftHidden, tc.RightHidden, tc.Ink, render.events, tc.Events)
			}
			differences++
		}
	}
	if differences != 0 {
		t.Fatalf("%d/%d book list draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("GAME.EXE book list and animation: %d calls and %d draw events", len(cases), eventCount)
}

func loadBookListTestSpells(t *testing.T, world *server.Server) {
	t.Helper()
	dir, oldData := t.TempDir(), ""
	if datapath.Found() {
		oldData = datapath.Data()
	}
	datapath.SetData(dir)
	defer datapath.SetData(oldData)
	var yaml strings.Builder
	for id := spelllib.ID(1); id <= 8; id++ {
		fmt.Fprintf(&yaml, "- name: %s\n- name: %s\n", id, id+74)
	}
	if err := os.WriteFile(filepath.Join(dir, "spells.yml"), []byte(yaml.String()), 0600); err != nil {
		t.Fatal(err)
	}
	empty, _ := alloc.Make([]byte{}, 4)
	file := binfile.NewMemFile(unsafe.Pointer(&empty[0]), len(empty))
	defer file.Free()
	if err := world.Spells.Read(file, nil, false); err != nil {
		t.Fatal(err)
	}
	for id := spelllib.ID(1); id <= 8; id++ {
		if !world.Spells.Enable(id, id%3 != 0) || !world.Spells.Enable(id+74, (id+74)%3 != 0) {
			t.Fatalf("missing test spell %v or %v", id, id+74)
		}
	}
}
