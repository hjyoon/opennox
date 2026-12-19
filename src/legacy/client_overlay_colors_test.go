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

	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type overlayColorTestRender struct {
	*hudTextTestRender
	afterLine func()
}

func (r *overlayColorTestRender) DrawImageAt(img *noxrender.Image, point image.Point) {
	r.noteDraw("image", [4]int{point.X, point.Y}, r.images[img])
}

func (r *overlayColorTestRender) GetStringSizeWrappedUTF16(face font.Face, units []uint16, width int, style noxrender.TextStyle) image.Point {
	size := r.hudTextTestRender.GetStringSizeWrappedUTF16(face, units, width, style)
	for _, unit := range units {
		if overlayLineBreak(unit) {
			size.Y += 2
		}
	}
	return size
}

func (r *overlayColorTestRender) DrawStringWrappedUTF16(_ font.Face, units []uint16, rect image.Rectangle, style noxrender.TextStyle) int {
	if style != noxrender.TextPlain {
		panic("unexpected overlay text style")
	}
	r.noteDraw("wrapped", [4]int{rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy()}, string(utf16.Decode(units)))
	if r.afterLine != nil {
		r.afterLine()
		r.afterLine = nil
	}
	return 1
}

func TestOverlayColorsAgainstGAMEEXE(t *testing.T) {
	const initialInk, white, liveWhite = 0x07770777, 0x001F7FFF, 0x7C0003E0
	type overlayCase struct {
		Kind, Text              string
		Window                  [2]int
		Height, Style           int
		Change, Cached, Visible bool
		Palette                 [2]uint32
		Ink, Fill               uint32
		Events                  []shopTradeDrawEvent
	}
	cases := []overlayCase{{
		Kind: "round", Text: "A\r\nBB", Window: [2]int{801, 601}, Height: 7, Style: 1, Cached: true,
		Change: true, Palette: [2]uint32{white, liveWhite}, Ink: liveWhite, Fill: white,
		Events: []shopTradeDrawEvent{
			{"image", [4]int{245, 200}, "GameDefeat", initialInk}, {"measure", [4]int{220}, "A\r\nBB", initialInk},
			{"measure", [4]int{}, "A", white}, {"wrapped", [4]int{397, 362, 220}, "A", white},
			{"measure", [4]int{}, "BB", liveWhite}, {"wrapped", [4]int{395, 369, 220}, "BB", liveWhite},
		},
	}}
	if path := os.Getenv("NOX_ORIGINAL_OVERLAY_DRAW"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE overlay fixture")
		}
	}
	render := &overlayColorTestRender{hudTextTestRender: newHUDTextTestRender(t)}
	render.images = make(map[*noxrender.Image]string)
	names := []string{"MenuSystemBG", "GameVictory", "GameDefeat"}
	images := loadRenderTestImages(t, &render.shopTradeTestRender, names)
	front := &mapInfoTestClient{clientMeterWindowTestClient: clientMeterWindowTestClient{render: render}}
	primary := newCaptionTestWorld(t, [2]string{"client.c:InProgress", "In progress"})
	alternate := newCaptionTestWorld(t, [2]string{"client.c:InProgress", "다음 안내"})
	activeWorld := primary

	var caches [3]*unsafe.Pointer
	var oldCaches [3]unsafe.Pointer
	for i, offset := range [...]uintptr{progressOverlayBackgroundOffset_69B360, roundEndOverlayBackgroundsOffset_69A904, roundEndOverlayBackgroundsOffset_69A904 + 4} {
		caches[i] = memmap.PtrPtr(0x5D4594, offset)
		oldCaches[i] = *caches[i]
	}
	data := clientDisplayStorageNative
	label := memmap.PtrT[[roundEndOverlayTextUnits]uint16](0x5D4594, roundEndOverlayTextOffset_69A704)
	scratch := memmap.PtrT[[clientMapInfoTextUnits]uint16](0x5D4594, clientMapInfoTextOffset_69A604)
	style := memmap.PtrUint32(0x5D4594, roundEndOverlayStyleOffset_69A5C8)
	mapName := (*[currentMapFilenameBufferBytes_409D88]byte)(currentMapFilenamePtr_409B30())
	local := memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980)
	trigger := memmap.PtrUint32(0x5D4594, progressOverlayTriggerFrameOffset_69A924)
	oldColor, oldWidth, oldHeight, oldTrigger := clientRenderColors.white, data.width, data.height, *trigger
	oldLabel, oldScratch, oldStyle, oldMap, oldLocal := *label, *scratch, *style, *mapName, *local
	oldClient, oldServer, oldImage, oldFrame := GetClient, GetServer, Nox_xxx_gLoadImg, gameFrameHook
	oldEngine, oldConsole := noxflags.GetEngine(), Nox_gui_console_flagXxx_451410
	oldOptions, oldEscape := serverWindows.options, escapeMenuWindow_69DF34
	oldHelp, oldConnection, oldMOTD, oldRank := gameSetupWindows.help, gameSetupWindows.connectionDialog_7131E8, motdRoot, rankRootWindow_6DE794
	t.Cleanup(func() {
		for i, cache := range caches {
			*cache = oldCaches[i]
		}
		clientRenderColors.white, data.width, data.height, *trigger = oldColor, oldWidth, oldHeight, oldTrigger
		*label, *scratch, *style, *mapName, *local = oldLabel, oldScratch, oldStyle, oldMap, oldLocal
		GetClient, GetServer, Nox_xxx_gLoadImg, gameFrameHook = oldClient, oldServer, oldImage, oldFrame
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngine)
		Nox_gui_console_flagXxx_451410 = oldConsole
		serverWindows.options, escapeMenuWindow_69DF34 = oldOptions, oldEscape
		gameSetupWindows.help, gameSetupWindows.connectionDialog_7131E8, motdRoot, rankRootWindow_6DE794 = oldHelp, oldConnection, oldMOTD, oldRank
	})
	serverWindows.options, escapeMenuWindow_69DF34 = nil, nil
	gameSetupWindows.help, gameSetupWindows.connectionDialog_7131E8, motdRoot, rankRootWindow_6DE794 = nil, nil, nil, nil
	Nox_gui_console_flagXxx_451410 = func() int { return 0 }
	GetClient = func() Client { return front }
	GetServer = func() Server { return clientInformTestServer{core: activeWorld} }
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		render.noteDraw("load", [4]int{}, name)
		return images[slices.Index(names, name)]
	}
	*local = nil
	clear(mapName[:])
	copy(mapName[:], "Arena.map")
	noxflags.UnsetEngine(noxflags.EngineNoTextRendering)

	differences, events := 0, 0
	for i, tc := range cases {
		data.width, data.height = int32(tc.Window[0]), int32(tc.Window[1])
		front.view.Screen.Min = image.Pt(tc.Window[0], tc.Window[1])
		for i, cache := range caches {
			*cache = nil
			if tc.Cached {
				*cache = unsafe.Pointer(images[i].C())
			}
		}
		clientRenderColors.white, *style, *trigger = tc.Palette[0], uint32(tc.Style), 0
		alloc.StrCopyZero16(label[:], tc.Text)
		activeWorld = primary
		render.fontHeight, render.events, render.afterMeasure, render.afterLine = tc.Height, nil, nil, nil
		noxflags.SetEngine(noxflags.EngineProgressOverlay)
		gameFrameHook = func() uint32 {
			if tc.Visible {
				return progressOverlayStartupFrame
			}
			return 4
		}
		render.Data().SetTextColorPacked(initialInk)
		render.Data().SetColor2Packed(0x061B061B)
		switch tc.Kind {
		case "progress":
			if tc.Change {
				render.afterMeasure = func() { activeWorld, clientRenderColors.white = alternate, tc.Palette[1] }
			}
			DrawClientProgressOverlay_43625C()
		case "round":
			if tc.Change {
				render.afterLine = func() { clientRenderColors.white = tc.Palette[1] }
			}
			DrawRoundEndOverlay_4363E8()
		case "map":
			if got := drawClientMapInfoOverlay_436F50(); got != 0 {
				t.Fatalf("case %d: map overlay returned %d without a local drawable", i, got)
			}
		default:
			t.Fatalf("unexpected overlay kind %q", tc.Kind)
		}
		events += len(tc.Events)
		if render.Data().TextColorPacked() != tc.Ink || render.Data().Color2Packed() != tc.Fill || !slices.Equal(render.events, tc.Events) {
			if differences == 0 {
				t.Logf("case %d (%s): text/fill = %#08x/%#08x, want %#08x/%#08x\n got %v\nwant %v",
					i, tc.Kind, render.Data().TextColorPacked(), render.Data().Color2Packed(), tc.Ink, tc.Fill, render.events, tc.Events)
			}
			differences++
		}
	}
	if differences != 0 {
		t.Fatalf("%d/%d overlay draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("GAME.EXE progress, round-end, and map overlays: %d calls and %d draw events", len(cases), events)
}

func newCaptionTestWorld(t *testing.T, captions ...[2]string) *server.Server {
	t.Helper()
	document := struct {
		Entries []strman.Entry `json:"entries"`
	}{}
	for _, caption := range captions {
		document.Entries = append(document.Entries, strman.Entry{
			ID: strman.ID(caption[0]), Vals: []strman.Variant{{Str: caption[1]}},
		})
	}
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "captions.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	strings := strman.New()
	if err := strings.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	world := server.NewHigh(nil, nil, strings)
	t.Cleanup(world.Close)
	return world
}
