package legacy

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

type deathFeedDrawTestRender struct {
	shopTradeTestRender
	clearVictim *deathFeedEntry
}

func (*deathFeedDrawTestRender) GetStringSizeWrapped(_ font.Face, text string, _ int) image.Point {
	return image.Pt(5*len(utf16.Encode([]rune(text))), 12)
}

func (r *deathFeedDrawTestRender) DrawString(face font.Face, text string, at image.Point) int {
	r.noteDraw("text", [4]int{at.X, at.Y}, text)
	if r.clearVictim != nil {
		r.clearVictim.victim = 0
		r.clearVictim = nil
	}
	return at.X + r.GetStringSizeWrapped(face, text, 0).X
}

func (r *deathFeedDrawTestRender) DrawImageAt(img *noxrender.Image, at image.Point) {
	r.noteDraw("image", [4]int{at.X, at.Y}, r.images[img])
}

func (r *deathFeedDrawTestRender) DrawRectFilledAlpha(x, y, w, h int) {
	r.noteDraw("dim", [4]int{x, y, w, h}, "")
}

func TestDeathFeedDrawAgainstGAMEEXE(t *testing.T) {
	const initialInk, gray, highlight = 0x07770777, 0x001F7FFF, 0x03E07C00
	type entryCase struct {
		Window           [2]int32
		Row              uint32
		Players          [3]uint32
		Local            uint32
		Palette, Source  [2]uint32
		Fallback, Mutate bool
		ReturnedEntry    bool
		Value            int32
		VictimAfter, Ink uint32
		Events           []shopTradeDrawEvent
	}
	type ringCase struct {
		Window             [2]int32
		Start, Current     uint32
		Ages               []uint32
		Value              int32
		Drawn, Oldest, Ink uint32
		Events             []shopTradeDrawEvent
	}
	oracle := struct {
		Entry []entryCase
		Ring  []ringCase
	}{
		Entry: []entryCase{{
			Window: [2]int32{641, 480}, Row: 2, Players: [3]uint32{7, 8, 9}, Local: 8,
			Palette: [2]uint32{gray, highlight}, Source: [2]uint32{2, 1}, Fallback: true, Value: 366, VictimAfter: 9, Ink: gray,
			Events: []shopTradeDrawEvent{
				{"spell", [4]int{5}, "", initialInk}, {"dim", [4]int{269, 72, 102, 36}, "", initialInk},
				{"text", [4]int{274, 84}, "Mara", gray}, {"text", [4]int{294, 84}, "+Rin 보조", highlight},
				{"image", [4]int{334, 89}, "spell", highlight}, {"text", [4]int{341, 84}, "Toren", gray},
			},
		}},
		Ring: []ringCase{{
			Window: [2]int32{640, -144}, Start: 98, Ages: []uint32{91, 90, 89, 90}, Current: 120,
			Value: 2, Oldest: 98, Ink: initialInk,
		}},
	}
	if path := os.Getenv("NOX_ORIGINAL_DEATH_FEED_DRAW"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &oracle); err != nil {
			t.Fatal(err)
		}
		if len(oracle.Entry) == 0 || len(oracle.Ring) == 0 {
			t.Fatal("incomplete GAME.EXE death feed fixture")
		}
	}

	r := noxrender.NewRender(nil, nil)
	t.Cleanup(r.Part.Free)
	t.Cleanup(r.GetBag().Free)
	loadRenderTestFonts(t, r.GetFonts())
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	r.SetData(data)
	render := &deathFeedDrawTestRender{shopTradeTestRender: shopTradeTestRender{
		meterRasterTestRenderer: meterRasterTestRenderer{r}, images: make(map[*noxrender.Image]string),
	}}
	images := loadRenderTestImages(t, &render.shopTradeTestRender, []string{"fallback", "spell"})
	fallback, spell := images[0].C(), images[1].C()
	world := server.NewHigh(nil, nil, nil)
	t.Cleanup(world.Close)
	for i, label := range []string{"Mara", "Rin 보조", "Toren"} {
		p := world.Players.ByIndRaw(1 + ntype.PlayerInd(i))
		p.Active, p.NetCodeVal = 1, uint32(7+i)
		p.SetName(label)
	}
	ring := memmap.PtrT[[deathFeedCapacity]deathFeedEntry](0x5D4594, deathFeedRingOffset_6F9AA8)
	nameColor := memmap.PtrUint32(0x5D4594, defaultLightGrayColorOffset_84EA00)
	display := clientDisplayStorageNative
	oldWidth, oldHeight, oldRing, oldColor := display.width, display.height, *ring, *nameColor
	oldHighlight, oldLocal := worldWordStorage.clientHighlightColor_853BAC, ClientPlayerNetCode()
	oldOldest, oldIndex, oldRows := worldWordStorage.deathFeedOldestIndex_6FA414, worldWordStorage.deathFeedWriteIndex_6FA410, legacyWords.deathFeedDrawnRows_6FA40C
	oldClient, oldServer, oldFrame := GetClient, GetServer, gameFrameHook
	oldSpell, oldFallback := Nox_xxx_spellIcon_424A90, deathFeedFallbackIcon
	t.Cleanup(func() {
		display.width, display.height, *ring, *nameColor = oldWidth, oldHeight, oldRing, oldColor
		worldWordStorage.clientHighlightColor_853BAC = oldHighlight
		ClientSetPlayerNetCode(oldLocal)
		worldWordStorage.deathFeedOldestIndex_6FA414, worldWordStorage.deathFeedWriteIndex_6FA410, legacyWords.deathFeedDrawnRows_6FA40C = oldOldest, oldIndex, oldRows
		GetClient, GetServer, gameFrameHook = oldClient, oldServer, oldFrame
		Nox_xxx_spellIcon_424A90, deathFeedFallbackIcon = oldSpell, oldFallback
	})
	GetClient = func() Client { return clientMeterWindowTestClient{render: render} }
	GetServer = func() Server { return clientInformTestServer{core: world} }
	Nox_xxx_spellIcon_424A90 = func(id int) unsafe.Pointer {
		render.noteDraw("spell", [4]int{id}, "")
		return unsafe.Pointer(spell)
	}
	var current uint32
	gameFrameHook = func() uint32 { return current }

	entryDifferences, ringDifferences, events := 0, 0, 0
	for _, tc := range oracle.Entry {
		display.width, display.height = tc.Window[0], tc.Window[1]
		*nameColor, worldWordStorage.clientHighlightColor_853BAC = tc.Palette[0], tc.Palette[1]
		ClientSetPlayerNetCode(int(tc.Local))
		legacyWords.deathFeedDrawnRows_6FA40C = legacyUint32(tc.Row)
		deathFeedFallbackIcon = nil
		if tc.Fallback {
			deathFeedFallbackIcon = fallback
		}
		entry := deathFeedEntry{attacker: tc.Players[0], assistant: tc.Players[1], victim: tc.Players[2], sourceKind: tc.Source[0], sourceCode: tc.Source[1]}
		render.clearVictim, render.events = nil, render.events[:0]
		if tc.Mutate {
			render.clearVictim = &entry
		}
		data.SetTextColorPacked(initialInk)
		value := drawDeathFeedEntry_495500(&entry)
		returnedEntry := value == uintptr(unsafe.Pointer(&entry))
		if returnedEntry {
			value = 0
		}
		events += len(tc.Events)
		if returnedEntry == tc.ReturnedEntry && int32(value) == tc.Value && entry.victim == tc.VictimAfter &&
			data.TextColorPacked() == tc.Ink && slices.Equal(render.events, tc.Events) {
			continue
		}
		entryDifferences++
		if entryDifferences <= 3 {
			t.Logf("players=%v local=%d source=%v: result=%d (entry=%t), victim=%d, events %v want %v",
				tc.Players, tc.Local, tc.Source, int32(value), returnedEntry, entry.victim, render.events, tc.Events)
		}
	}
	for _, tc := range oracle.Ring {
		display.width, display.height, current = tc.Window[0], tc.Window[1], tc.Current
		*nameColor, worldWordStorage.clientHighlightColor_853BAC = gray, highlight
		ClientSetPlayerNetCode(8)
		deathFeedFallbackIcon = fallback
		render.clearVictim, render.events = nil, render.events[:0]
		data.SetTextColorPacked(initialInk)
		data.SetAlphaEnabled(true)
		clear(ring[:])
		for i, age := range tc.Ages {
			ring[(tc.Start+uint32(i))%deathFeedCapacity] = deathFeedEntry{attacker: 7, assistant: 8, victim: 9, sourceCode: uint32(i%2 + 1), frame: current - age}
		}
		worldWordStorage.deathFeedOldestIndex_6FA414 = tc.Start
		worldWordStorage.deathFeedWriteIndex_6FA410 = (tc.Start + uint32(len(tc.Ages))) % deathFeedCapacity
		value := drawDeathFeed()
		events += len(tc.Events)
		if value == tc.Value && uint32(legacyWords.deathFeedDrawnRows_6FA40C) == tc.Drawn &&
			worldWordStorage.deathFeedOldestIndex_6FA414 == tc.Oldest && !data.IsAlphaEnabled() &&
			data.TextColorPacked() == tc.Ink && slices.Equal(render.events, tc.Events) {
			continue
		}
		ringDifferences++
		if ringDifferences <= 3 {
			t.Logf("screen=%v start=%d ages=%v: drew %d want %d, oldest %d want %d, ink=%08x want %08x",
				tc.Window, tc.Start, tc.Ages, legacyWords.deathFeedDrawnRows_6FA40C, tc.Drawn,
				worldWordStorage.deathFeedOldestIndex_6FA414, tc.Oldest, data.TextColorPacked(), tc.Ink)
		}
	}
	if entryDifferences != 0 || ringDifferences != 0 {
		t.Fatalf("death feed differed in %d of %d entry draws and %d of %d ring draws", entryDifferences, len(oracle.Entry), ringDifferences, len(oracle.Ring))
	}
	t.Logf("matched %d death feed entries, %d queue draws and %d events", len(oracle.Entry), len(oracle.Ring), events)

	t.Run("original damage icon branches", func(t *testing.T) {
		oldAbility := AbilityIcon_425310
		t.Cleanup(func() { AbilityIcon_425310 = oldAbility })
		deathFeedFallbackIcon = fallback
		var spellID, abilityID, spellCalls, abilityCalls int
		Nox_xxx_spellIcon_424A90 = func(id int) unsafe.Pointer {
			spellCalls++
			spellID = id
			return unsafe.Pointer(spell)
		}
		AbilityIcon_425310 = func(id, variant int) noxrender.ImageHandle {
			if variant != 0 {
				t.Errorf("ability icon variant = %d, want zero", variant)
			}
			abilityCalls++
			abilityID = id
			return spell
		}

		// GAME.EXE 004955F5 through 00495675 map damage types 1 through 17.
		spells := [19]int{1: 5, 4: 130, 5: 60, 9: 43, 12: 5, 15: 56, 16: 16, 17: 43}
		for code, wantSpell := range spells {
			spellID, abilityID, spellCalls, abilityCalls = 0, 0, 0, 0
			wantImage, wantSpellCalls, wantAbility := images[0], 0, 0
			if wantSpell != 0 {
				wantImage, wantSpellCalls = images[1], 1
			}
			if code == 2 {
				wantImage, wantAbility = images[1], 1
			}
			entry := deathFeedEntry{sourceKind: deathFeedDamageSourceKind, sourceCode: uint32(code)}
			if got := deathFeedSourceIcon_4955E4(&entry); got != wantImage ||
				spellID != wantSpell || spellCalls != wantSpellCalls || abilityID != wantAbility || abilityCalls != wantAbility {
				t.Errorf("damage type %d used image %p, spell %d (%d calls) and ability %d (%d calls)",
					code, got, spellID, spellCalls, abilityID, abilityCalls)
			}
		}
	})
}
