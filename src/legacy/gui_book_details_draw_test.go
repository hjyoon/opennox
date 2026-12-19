package legacy

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
	"unsafe"

	playerlib "github.com/opennox/libs/player"
	spelllib "github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type bookDetailTestRender struct {
	*hudTextTestRender
	onMeasure func(noxrender.TextStyle)
	onDraw    func(noxrender.TextStyle, string)
}

func (r *bookDetailTestRender) DrawImageAt(img *noxrender.Image, at image.Point) {
	r.noteDraw("image", [4]int{at.X, at.Y}, r.images[img])
}

func (r *bookDetailTestRender) GetStringSizeWrapped(face font.Face, text string, width int) image.Point {
	return r.GetStringSizeWrappedUTF16(face, utf16.Encode([]rune(text)), width, noxrender.TextPlain)
}

func (r *bookDetailTestRender) GetStringSizeWrappedStyle(face font.Face, text string, width int) image.Point {
	return r.GetStringSizeWrappedUTF16(face, utf16.Encode([]rune(text)), width, noxrender.TextBold)
}

func (r *bookDetailTestRender) GetStringSizeWrappedUTF16(_ font.Face, units []uint16, width int, style noxrender.TextStyle) image.Point {
	kind, spacing := "measure", 5
	if style == noxrender.TextBold {
		kind, spacing = "bold-measure", 6
	}
	r.noteDraw(kind, [4]int{width}, string(utf16.Decode(units)))
	if r.onMeasure != nil {
		r.onMeasure(style)
	}
	pixels := spacing * len(units)
	lines := 1
	if width > 0 {
		lines = max(1, (pixels+width-1)/width)
		pixels = min(pixels, width)
	}
	return image.Pt(pixels, lines*r.fontHeight)
}

func (r *bookDetailTestRender) DrawStringWrapped(face font.Face, text string, rect image.Rectangle) int {
	return r.DrawStringWrappedUTF16(face, utf16.Encode([]rune(text)), rect, noxrender.TextPlain)
}

func (r *bookDetailTestRender) DrawStringWrappedStyle(face font.Face, text string, rect image.Rectangle) int {
	return r.DrawStringWrappedUTF16(face, utf16.Encode([]rune(text)), rect, noxrender.TextBold)
}

func (r *bookDetailTestRender) DrawStringWrappedUTF16(_ font.Face, units []uint16, rect image.Rectangle, style noxrender.TextStyle) int {
	kind := "wrapped"
	if style == noxrender.TextBold {
		kind = "bold"
	}
	text := string(utf16.Decode(units))
	r.noteDraw(kind, [4]int{rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy()}, text)
	if r.onDraw != nil {
		r.onDraw(style, text)
	}
	return 1
}

func TestBookDetailPagesAgainstGAMEEXE(t *testing.T) {
	const ink = 0x001F7FFF
	type detailCase struct {
		Kind                        string
		Class, CreatureSize         uint8
		GameFlags, Knowledge        uint32
		Flags                       things.SpellFlags
		Cost, Font, Description     int
		Change, Result              int
		Hidden, Selected, RowHeight uint32
		LongName, RightHidden       bool
		Pos                         [2]int
		Palette, Ink                uint32
		Events                      []shopTradeDrawEvent
	}
	cases := []detailCase{{
		Kind: "Spell", Class: uint8(playerlib.Wizard), CreatureSize: 1, Description: 1,
		Font: 12, Pos: [2]int{42, 18}, Palette: ink, Change: 1, Hidden: 1,
		RightHidden: true, Result: 1, Ink: ink, Selected: 2, RowHeight: 14,
		Events: []shopTradeDrawEvent{
			{"image", [4]int{18, -58}, "book", ink}, {"image", [4]int{18, -58}, "spells", ink},
			{"bold-measure", [4]int{108}, "Spell 1 정령", ink}, {"bold", [4]int{90, 71, 128}, "Spell 2 정령", ink},
			{"measure", [4]int{}, "Mana 비용 17", ink}, {"wrapped", [4]int{95, 87, 128}, "Mana 비용 17", ink},
			{"measure", [4]int{}, "Power 9", ink}, {"wrapped", [4]int{102, 113, 128}, "Power 9", ink},
			{"measure", [4]int{92}, "Spell detail 3 설명", ink}, {"wrapped", [4]int{195, 70, 92}, "Spell detail 3 설명", ink},
		},
	}}
	if path := os.Getenv("NOX_ORIGINAL_BOOK_DETAILS_DRAW"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty original book details fixture")
		}
	}

	render := &bookDetailTestRender{hudTextTestRender: newHUDTextTestRender(t)}
	defer render.GetBag().Free()
	render.images = make(map[*noxrender.Image]string)
	images := loadRenderTestImages(t, &render.shopTradeTestRender, []string{"book", "spells", "guide", "creature-1", "creature-2", "creature-3"})
	windows := gui.NewHigh(nil)
	t.Cleanup(windows.DestroyAll)
	root := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 300, 260, nil)
	right := windows.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 1, 1, nil)
	front := clientMeterWindowTestClient{render: render}
	world := newCaptionTestWorld(t,
		[2]string{"guibook.c:Size", "Size 크기"}, [2]string{"guibook.c:Small", "Small"},
		[2]string{"guibook.c:Medium", "Medium"}, [2]string{"guibook.c:Large", "Large"},
		[2]string{"guibook.c:ManaCost", "Mana 비용"}, [2]string{"guibook.c:PowerLevel", "Power %d"},
		[2]string{"guibook.c:SpellInstant", "Instant"}, [2]string{"guibook.c:SpellTargeted", "Targeted"},
		[2]string{"guibook.c:SpellAtLocation", "At location"}, [2]string{"guibook.c:SpellHostile", "Hostile"})
	loadBookListTestSpells(t, world)
	player := world.Players.ByIndRaw(1)
	state := clientBookStateStorage
	count := game2BookU(1047508)
	entries := memmap.PtrT[[3]uint32](0x5D4594, 1046960)
	textColor := game2BookU(bookTextColorOffset_6D3EF4)
	oldCount, oldEntries, oldColor := *count, *entries, *textColor
	oldState, oldWindows, oldDetails := *state, *bookWindowStorage, *bookDetailStorage
	oldClient, oldServer, oldGuides, oldGame := GetClient, GetServer, fieldGuides, noxflags.GetGame()
	oldSpellName, oldSpellDesc := Nox_xxx_spellTitle_424930, Nox_xxx_spellDescription_424A30
	oldAbilityName, oldAbilityDesc, oldAbilityFlags := AbilityDisplayName_425260, AbilityDescription_4252F0, AbilityFlags_425450
	t.Cleanup(func() {
		*count, *entries, *textColor = oldCount, oldEntries, oldColor
		*state, *bookWindowStorage, *bookDetailStorage = oldState, oldWindows, oldDetails
		GetClient, GetServer, fieldGuides = oldClient, oldServer, oldGuides
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
		Nox_xxx_spellTitle_424930, Nox_xxx_spellDescription_424A30 = oldSpellName, oldSpellDesc
		AbilityDisplayName_425260, AbilityDescription_4252F0, AbilityFlags_425450 = oldAbilityName, oldAbilityDesc, oldAbilityFlags
	})
	*count, *entries = 3, [3]uint32{1, 2, 3}
	*bookWindowStorage = clientBookWindows{background: images[0].C(), spellTabLit: images[1].C(), guideTabLit: images[2].C()}
	*bookDetailStorage = clientBookDetails{rightArrow: right}
	GetClient = func() Client { return front }

	differences, totalEvents := 0, 0
	for index, tc := range cases {
		root.SetOffs(image.Pt(tc.Pos[0], tc.Pos[1]))
		right.Show()
		player.Info().SetPlayerClass(playerlib.Class(tc.Class))
		player.SpellLvl[134] = tc.Knowledge
		noxflags.ResetGame()
		noxflags.SetGame(noxflags.GameFlag(tc.GameFlags))
		*state = clientBookState{playerWord: uintptr(player.C()), hiddenEntryCount: tc.Hidden}
		if tc.Kind == "Guide" {
			state.pageMode, state.guideMode = 1, 1
		}
		names, descriptions := [4]string{}, [4]string{}
		sizes := [...]uint8{1, 2, 4}
		for id := 1; id <= 3; id++ {
			names[id] = fmt.Sprintf("%s %d 정령", tc.Kind, id)
			if tc.LongName {
				names[id] += " longer name across the page"
			}
			if tc.Description != 0 {
				descriptions[id] = fmt.Sprintf("%s detail %d 설명", tc.Kind, id)
				if tc.Description == 2 {
					descriptions[id] = strings.Repeat("Longer detail for the book page "+descriptions[id]+" ", 4)
				}
			}
			entry := &fieldGuides[id]
			*entry = fieldGuideEntry{
				thingType: 1, name: alloc.InternCString16(names[id]), bookImage: unsafe.Pointer(images[id+2].C()),
				unitSize: sizes[(slices.Index(sizes[:], tc.CreatureSize)+id-1)%len(sizes)],
			}
			if tc.Description != 0 {
				entry.description = alloc.InternCString16(descriptions[id])
			}
			spell := world.Spells.DefByInd(spelllib.ID(id))
			spell.Def.Flags = tc.Flags ^ [...]things.SpellFlags{0, 0x800128, 0x800004}[id-1]
			spell.Def.ManaCost = [...]int{tc.Cost, 0, 17}[id-1]
			player.SpellLvl[id] = uint32(3 + 2*id)
		}
		Nox_xxx_spellTitle_424930 = func(id int) (string, bool) { return names[id], true }
		Nox_xxx_spellDescription_424A30 = func(id int) (string, bool) { return descriptions[id], tc.Description != 0 }
		AbilityDisplayName_425260 = func(id int) string { return names[id] }
		AbilityDescription_4252F0 = func(id int) (string, bool) { return descriptions[id], tc.Description != 0 }
		AbilityFlags_425450 = func(id int) int {
			render.noteDraw("ability-flags", [4]int{id}, "")
			if tc.Change == 3 {
				state.entryIndex = 1
			}
			return 0
		}
		*textColor = tc.Palette
		render.Data().SetTextColorPacked(0x07770777)
		render.fontHeight, render.events = tc.Font, nil
		render.onMeasure = func(style noxrender.TextStyle) {
			if style == noxrender.TextBold && tc.Change == 1 {
				state.entryIndex = 1
			}
		}
		// A title render can change selection before the subsequent mana lookup.
		// The next lookup is for the localized mana caption.
		untilManaCaption := 0
		atPowerCaption := false
		lastSpellProperty := ""
		for _, property := range [...]struct {
			flag things.SpellFlags
			name string
		}{{things.SpellInstant, "Instant"}, {things.SpellTargeted, "Targeted"}, {things.SpellAtLocation, "At location"}, {things.SpellOffensive, "Hostile"}} {
			if tc.Flags.Has(property.flag) {
				lastSpellProperty = property.name
			}
		}
		render.onDraw = func(style noxrender.TextStyle, text string) {
			if style == noxrender.TextBold {
				if tc.Change == 1 {
					state.entryIndex = 2
				}
				if tc.Kind == "Spell" && tc.Change == 2 {
					untilManaCaption = 2
				}
			}
			if tc.Kind == "Spell" && tc.Change == 4 &&
				(text == lastSpellProperty || lastSpellProperty == "" && strings.HasPrefix(text, "Mana 비용 ")) {
				atPowerCaption = true
			}
		}
		changeSize := tc.Kind == "Guide" && tc.Change == 2
		GetServer = func() Server {
			if changeSize {
				state.entryIndex = 1
				changeSize = false
			}
			if untilManaCaption > 0 {
				untilManaCaption--
				if untilManaCaption == 0 {
					state.entryIndex = 1
				}
			}
			if atPowerCaption {
				player.SpellLvl[entries[state.entryIndex]] = 99
				state.entryIndex = 1
				atPowerCaption = false
			}
			return clientInformTestServer{core: world}
		}

		got := drawBookList_45BD40(root, nil)
		totalEvents += len(tc.Events)
		if got != tc.Result || right.GetFlags().IsHidden() != tc.RightHidden || state.entryIndex != tc.Selected ||
			state.lineHeight != tc.RowHeight || render.Data().TextColorPacked() != tc.Ink || !slices.Equal(render.events, tc.Events) {
			if differences == 0 {
				t.Logf("case %d (%s): result=%d, right hidden=%t, row=%d, selected=%d, ink=%#08x\n got %v\nwant %v",
					index, tc.Kind, got, right.GetFlags().IsHidden(), state.lineHeight, state.entryIndex, render.Data().TextColorPacked(), render.events, tc.Events)
			}
			differences++
		}
	}
	if differences != 0 {
		t.Fatalf("%d/%d book detail pages differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("GAME.EXE book details: %d calls and %d draw events", len(cases), totalEvents)
}
