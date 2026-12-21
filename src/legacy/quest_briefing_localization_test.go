package legacy

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/questwire"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

type questBriefingLocalizedDraw struct {
	Loaded                   bool
	Seed, NextRNG            int
	Frame, Blink, AfterBlink uint32
	FinalInk                 uint32
	ReturnValue              int32
	Events                   []shopTradeDrawEvent
}

func TestQuestBriefingLocalizationAgainstGAMEEXE(t *testing.T) {
	raw, err := os.ReadFile("testdata/quest_briefing_localization_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		ExecutableSHA256 string
		Catalog          []byte
		Stage            []struct {
			questBriefingLocalizedDraw
			Variant, Label, Key, Text string
			Stage                     uint16
			Flags                     byte
			Empty                     bool
			Show, PacketReturn        int32
			Sound                     uint32
			Locks                     [][3]int32
			Images                    []string
		}
		Instructions []questBriefingLocalizedDraw
		ScorePacket  []struct {
			Loaded            bool
			Seed, NextRNG     int
			Width, AfterWidth uint32
			Stage, Total      uint32
			ReturnValue       int32
			Locks             [][3]int32
			Events            []shopTradeDrawEvent
		}
		Scores []struct {
			questBriefingLocalizedDraw
			Rows, Local int
		}
	}
	if err := json.Unmarshal(raw, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(original.Stage) != 10 || len(original.Instructions) != 5 || len(original.ScorePacket) != 4 || len(original.Scores) != 5 {
		t.Fatal("expected 24 Quest briefing observations from GAME.EXE")
	}
	catalogPath := filepath.Join(t.TempDir(), "quest.csf")
	if err := os.WriteFile(catalogPath, original.Catalog, 0o600); err != nil {
		t.Fatal(err)
	}
	configured, unloaded := strman.New(), strman.New()
	if err := configured.ReadCSF(catalogPath); err != nil {
		t.Fatal(err)
	}
	world := useLocalizedVariantTestCatalog(t, strman.New())

	render := &questBriefingColorTestRender{hudTextTestRender: newHUDTextTestRender(t)}
	fontA := render.GetFonts().FontPtrByName("default")
	fontB := render.GetFonts().FontPtrByName("large")
	render.normal, render.alternate = render.GetFonts().AsFont(fontA), render.GetFonts().AsFont(fontB)
	render.fontHeight = 11
	handles.InitHigh()
	t.Cleanup(handles.Release)
	windows := gui.NewHigh(nil)
	t.Cleanup(windows.DestroyAll)
	panel := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	textWindow := windows.NewWindowRaw(panel, gui.StatusEnabled, 0, 0, 640, 480, nil)
	textWindow.SetID(1010)
	draw := textWindow.DrawData()
	draw.SetFont(fontB)

	const dataBase, stateBase = 0x587000, 0x5D4594
	body := memmap.PtrPtr(stateBase, questBriefingTextOffset_69F964)
	art := memmap.PtrPtr(stateBase, questBriefingImageOffset_69F960)
	stage := memmap.PtrUint32(stateBase, questBriefingStageOffset_69F968)
	scoreStage := memmap.PtrUint32(stateBase, questWinStageOffset_69F490)
	total := memmap.PtrUint32(stateBase, questWinTotalSecretsOffset_69F8F8)
	columns := memmap.PtrT[[12]int32](dataBase, questScoreLayoutOffset_5A5050)
	stageBlink := &legacyAddressableWords.questStageContinueVisible_5A5080
	scoreBlink := &legacyAddressableWords.questWinContinueVisible_5A504C
	instructionBlink := questBriefingBlinkSlot44F300()
	endSound := questStageEndSoundSlot_69F974()
	labelWidth := questWinStatLabelWidthSlot_69F970()
	rows := questWinRows450770()
	display, colors := clientDisplayStorageNative, clientRenderColors
	oldPanel, oldPreviewFont := briefingStorage.panel, *questPreviewFontSlot44E110()
	oldBody, oldArt, oldStage, oldScoreStage, oldTotal, oldRows := *body, *art, *stage, *scoreStage, *total, *rows
	oldStageBlink, oldScoreBlink, oldInstructionBlink, oldSound := *stageBlink, *scoreBlink, *instructionBlink, *endSound
	oldWidth, oldHeight, oldColors := display.width, display.height, *colors
	oldColumns, oldLabelWidth, oldLocal := *columns, *labelWidth, LocalClientPlayer_853BB0()
	oldClient, oldFrame, oldImageHooks := GetClient, gameFrameHook, game2BriefingTestHooks
	t.Cleanup(func() {
		briefingStorage.panel, *questPreviewFontSlot44E110() = oldPanel, oldPreviewFont
		*body, *art, *stage, *scoreStage, *total, *rows = oldBody, oldArt, oldStage, oldScoreStage, oldTotal, oldRows
		*stageBlink, *scoreBlink, *instructionBlink, *endSound = oldStageBlink, oldScoreBlink, oldInstructionBlink, oldSound
		display.width, display.height, *colors = oldWidth, oldHeight, oldColors
		*columns, *labelWidth = oldColumns, oldLabelWidth
		SetLocalClientPlayer_853BB0(oldLocal)
		GetClient, gameFrameHook, game2BriefingTestHooks = oldClient, oldFrame, oldImageHooks
	})
	briefingStorage.panel, *questPreviewFontSlot44E110() = panel, fontA
	front := clientMeterWindowTestClient{render: render}
	GetClient = func() Client { return front }
	imageMarker := alloc.InternCString("QuestTestImage")
	var images []string
	game2BriefingTestHooks = &game2BriefingHooks{Image: func(name string) unsafe.Pointer {
		images = append(images, name)
		return unsafe.Pointer(imageMarker)
	}}

	other := world.Rand.Other.Index()
	reset := func(loaded bool, seed int, frame, blink uint32) {
		catalog := unloaded
		if loaded {
			catalog = configured
		}
		world.Strings().ReplaceWith(catalog)
		world.Rand.Logic.Reset(seed)
		gameFrameHook = func() uint32 { return frame }
		*stageBlink, *scoreBlink, *instructionBlink = blink, blink, blink
		render.events, images = nil, nil
		render.Data().SetTextColorPacked(0x07770777)
		display.width, display.height = 801, 601
		colors.white, colors.orange, colors.black = 0x001f7fff, 0x03e07c00, 0x80000000
		colors.lightGreen, colors.skyBlue = 0x03e003e0, 0x7c407c40
		*columns = [12]int32{10, 70, 215, 75, 420, 82, 10, 300, 215, 309, 420, 322}
		*body, *art, *stage, *scoreStage, *endSound = nil, nil, 6, 6, 99
		*total, *labelWidth = 14, 45
		clear(rows[:])
		SetLocalClientPlayer_853BB0(nil)
	}
	checkRNG := func(t *testing.T, next int) {
		t.Helper()
		if got := world.Rand.Logic.Index(); got != next || world.Rand.Other.Index() != other {
			t.Errorf("game RNG = %d, want %d with the other stream unchanged", got, next)
		}
	}
	checkEvents := func(t *testing.T, expected []shopTradeDrawEvent) {
		t.Helper()
		for index := range min(len(render.events), len(expected)) {
			if render.events[index] != expected[index] {
				t.Errorf("event %d = %+v, want %+v", index, render.events[index], expected[index])
				return
			}
		}
		if len(render.events) != len(expected) {
			t.Errorf("events drawn = %d, want %d", len(render.events), len(expected))
		}
	}
	checkDraw := func(t *testing.T, tc questBriefingLocalizedDraw, result int32, blink uint32) {
		t.Helper()
		checkRNG(t, tc.NextRNG)
		checkEvents(t, tc.Events)
		if ink := render.Data().TextColorPacked(); result != tc.ReturnValue || blink != tc.AfterBlink || ink != tc.FinalInk {
			t.Errorf("return/blink/ink = %d/%d/%#x, want %d/%d/%#x", result, blink, ink, tc.ReturnValue, tc.AfterBlink, tc.FinalInk)
		}
	}

	for _, tc := range original.Stage {
		t.Run(tc.Label, func(t *testing.T) {
			reset(tc.Loaded, tc.Seed, tc.Frame, tc.Blink)
			packet := [120]byte{}
			binary.LittleEndian.PutUint16(packet[2:4], tc.Stage)
			packet[4] = tc.Flags
			copy(packet[5:37], "QuestTestImage")
			copy(packet[37:], tc.Key)
			var locks [][3]int32
			configure := func(h *questStartBriefingHooks450A30[*byte, unsafe.Pointer, unsafe.Pointer]) {
				h.resetParticles = func() {}
				h.hideBook = func(int32) int32 { return 0 }
				h.prepare = func() {}
				h.lock = func(screen, mode int32, flags int8) int32 {
					locks = append(locks, [3]int32{screen, mode, int32(flags)})
					return 73
				}
			}
			var opened int32
			var emptyTextAddr uintptr
			switch tc.Variant {
			case "start":
				h := questStartBriefingNativeHooks450A30()
				configure(&h)
				opened = questStartBriefing450A30(&packet[0], tc.Show, h)
				emptyTextAddr = 0x69F9B8
			case "advance":
				h := questStageBriefingNativeHooks450980()
				configure(&h.questStartBriefingHooks450A30)
				opened = questStageBriefing450980(&packet[0], tc.Show, h)
				emptyTextAddr = 0x69F9B4
			default:
				t.Fatalf("invalid route %q", tc.Variant)
			}
			if text := alloc.GoString16((*uint16)(*body)); text != tc.Text || (*body == memmap.Ptr(emptyTextAddr)) != tc.Empty {
				t.Errorf("stage body = %q (inline empty %t), want %q (inline empty %t)", text, *body == memmap.Ptr(emptyTextAddr), tc.Text, tc.Empty)
			}
			if *stage != uint32(tc.Stage) || *endSound != tc.Sound || *art != unsafe.Pointer(imageMarker) || !slices.Equal(images, tc.Images) {
				t.Errorf("stage/sound/image = %d/%d/%p %q, want %d/%d/%p %q", *stage, *endSound, *art, images, tc.Stage, tc.Sound, imageMarker, tc.Images)
			}
			if opened != tc.PacketReturn || !slices.Equal(locks, tc.Locks) {
				t.Errorf("stage return and locks = %d/%v, want %d/%v", opened, locks, tc.PacketReturn, tc.Locks)
			}
			result := drawQuestBriefingStage_44F0F0(draw)
			checkDraw(t, tc.questBriefingLocalizedDraw, result, *stageBlink)
		})
	}
	for _, tc := range original.Instructions {
		t.Run(fmt.Sprintf("instructions/%t/%d/%d", tc.Loaded, tc.Seed, tc.Frame), func(t *testing.T) {
			reset(tc.Loaded, tc.Seed, tc.Frame, tc.Blink)
			h := questBriefingDrawNativeHooks44F300(draw)
			h.viewport = func() *noxrender.Viewport { return nil }
			h.initPreviews = func() {}
			h.resetParticles = func() {}
			h.hideBook = func(int32) int32 { return 0 }
			h.prepare = func() {}
			h.position = func(*noxrender.Viewport, *client.Drawable, int32, int32) {}
			h.drawDrawable = func(*noxrender.Viewport, *client.Drawable) {}
			result := questBriefingDraw44F300(h)
			checkDraw(t, tc, result, *instructionBlink)
		})
	}
	for _, tc := range original.ScorePacket {
		t.Run(fmt.Sprintf("score packet/%t/%d/%d", tc.Loaded, tc.Seed, tc.Width), func(t *testing.T) {
			reset(tc.Loaded, tc.Seed, 31, 1)
			*labelWidth = tc.Width
			packet := [questwire.ScoreboardSize]byte{}
			binary.LittleEndian.PutUint16(packet[questwire.ScoreboardPreviousRegionCountOffset:], 14)
			binary.LittleEndian.PutUint16(packet[questwire.ScoreboardStageOffset:], 6)
			var locks [][3]int32
			h := questWinNativeHooks450770()
			h.lock = func(screen, mode int32, flags int8) int32 {
				locks = append(locks, [3]int32{screen, mode, int32(flags)})
				return 73
			}
			result := questWinScreen450770(&packet[0], h)
			if *labelWidth != tc.AfterWidth || *scoreStage != tc.Stage || *total != tc.Total {
				t.Errorf("score width/stage/total = %d/%d/%d, want %d/%d/%d", *labelWidth, *scoreStage, *total, tc.AfterWidth, tc.Stage, tc.Total)
			}
			if result != tc.ReturnValue || !slices.Equal(locks, tc.Locks) {
				t.Errorf("score return and locks = %d/%v, want %d/%v", result, locks, tc.ReturnValue, tc.Locks)
			}
			checkEvents(t, tc.Events)
			checkRNG(t, tc.NextRNG)
		})
	}
	for _, tc := range original.Scores {
		t.Run(fmt.Sprintf("score draw/%t/%d/%d", tc.Loaded, tc.Seed, tc.Rows), func(t *testing.T) {
			reset(tc.Loaded, tc.Seed, tc.Frame, tc.Blink)
			for i, name := range [...]string{"Rin 긴 이름", "Toren"} {
				if i >= tc.Rows {
					break
				}
				player := world.Players.ByIndRaw(1 + ntype.PlayerInd(i))
				alloc.StrCopyZero16(player.NameFinal[:], name)
				rows[i] = questWinRow450770{
					Player: player, Kills: uint16(13 + i), Generators: uint16(21 + i), Secrets: uint16(33 + i),
					CoopSecrets: uint16(i), Score: 0x80000000 + uint32(i),
				}
				if i == tc.Local {
					SetLocalClientPlayer_853BB0(player)
				}
			}
			result := drawQuestBriefingScore_44E8E0(draw)
			checkDraw(t, tc.questBriefingLocalizedDraw, result, *scoreBlink)
		})
	}
}
