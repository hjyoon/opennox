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

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type questBriefingColorTestRender struct {
	*hudTextTestRender
	normal, alternate font.Face
	onMeasure         func(string)
	onDraw            func()
}

func (r *questBriefingColorTestRender) fontIndex(face font.Face) int {
	switch face {
	case r.normal:
		return 0
	case r.alternate:
		return 1
	default:
		panic("unexpected quest briefing font")
	}
}

func (r *questBriefingColorTestRender) GetStringSizeWrappedUTF16(face font.Face, units []uint16, width int, style noxrender.TextStyle) image.Point {
	if style != noxrender.TextPlain {
		panic("unexpected quest briefing text style")
	}
	text := string(utf16.Decode(units))
	r.noteDraw("measure", [4]int{width, 0, 0, r.fontIndex(face)}, text)
	if r.onMeasure != nil {
		r.onMeasure(text)
	}
	return image.Pt(5*len(units), r.fontHeight)
}

func (r *questBriefingColorTestRender) DrawStringUTF16(face font.Face, units []uint16, point image.Point, style noxrender.TextStyle) int {
	if style != noxrender.TextPlain {
		panic("unexpected quest briefing text style")
	}
	r.noteDraw("text", [4]int{point.X, point.Y, 0, r.fontIndex(face)}, string(utf16.Decode(units)))
	if r.onDraw != nil {
		r.onDraw()
		r.onDraw = nil
	}
	return point.X
}

func TestQuestBriefingColorsAgainstGAMEEXE(t *testing.T) {
	const white, nextWhite, laterWhite, orange = 0x001F7FFF, 0x7FFF0000, 0x80000000, 0x03E07C00
	type briefingCase struct {
		Mode                          string
		Window                        [2]int32
		Height                        int
		Palette                       [4]uint32
		Frame, Blink, AfterBlink, Ink uint32
		Body, Change                  bool
		Stage, Result                 int32
		Events                        []shopTradeDrawEvent
	}
	cases := []briefingCase{{
		Mode: "stage", Window: [2]int32{801, 601}, Height: 8, Palette: [4]uint32{white, nextWhite, laterWhite, orange},
		Frame: 29, Blink: 1, AfterBlink: 1, Ink: nextWhite, Body: true, Change: true, Stage: 6, Result: 475,
		Events: []shopTradeDrawEvent{
			{"measure", [4]int{}, "Stage 6", white}, {"text", [4]int{383, 84, 0, 1}, "Stage 6", white},
			{"measure", [4]int{0, 0, 0, 1}, "Original 안내", white}, {"text", [4]int{373, 516, 0, 1}, "Updated 안내", white},
			{"measure", [4]int{0, 0, 0, 1}, "Continue 계속", white}, {"text", [4]int{475, 533}, "Continue 계속", nextWhite},
		},
	}}
	if path := os.Getenv("NOX_ORIGINAL_QUEST_BRIEFING_DRAW"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE quest briefing fixture")
		}
	}
	render := &questBriefingColorTestRender{hudTextTestRender: newHUDTextTestRender(t)}
	fontA := render.GetFonts().FontPtrByName("default")
	fontB := render.GetFonts().FontPtrByName("large")
	render.normal, render.alternate = render.GetFonts().AsFont(fontA), render.GetFonts().AsFont(fontB)
	if render.normal == nil || render.alternate == nil || render.normal == render.alternate {
		t.Fatal("quest briefing fixture requires two font faces")
	}
	draw := &gui.WindowData{}
	world := newCaptionTestWorld(t, [2]string{"Noxworld.c:Stage", "Stage"},
		[2]string{"GUIBrief.c:GauntletStatTitle", "Quest stats"}, [2]string{"GeneralPrint:SecretsTotal", "Secrets: %d"},
		[2]string{"GeneralPrint:SecretsNoneFound", "No secrets"}, [2]string{"GeneralPrint:QuestSplash12", "Continue 계속"})
	front := clientMeterWindowTestClient{render: render}
	display, colors := clientDisplayStorageNative, clientRenderColors
	body := memmap.PtrPtr(0x5D4594, questBriefingTextOffset_69F964)
	stage := memmap.PtrInt32(0x5D4594, questBriefingStageOffset_69F968)
	scoreStage := memmap.PtrInt32(0x5D4594, questWinStageOffset_69F490)
	total := memmap.PtrUint32(0x5D4594, questWinTotalSecretsOffset_69F8F8)
	stageBlink := &legacyAddressableWords.questStageContinueVisible_5A5080
	scoreBlink := &legacyAddressableWords.questWinContinueVisible_5A504C
	rows := questWinRows450770()
	oldWidth, oldHeight, oldWhite, oldOrange := display.width, display.height, colors.white, colors.orange
	oldBody, oldStage, oldScoreStage, oldTotal, oldRows := *body, *stage, *scoreStage, *total, *rows
	oldStageBlink, oldScoreBlink := *stageBlink, *scoreBlink
	oldClient, oldServer, oldFrame := GetClient, GetServer, gameFrameHook
	t.Cleanup(func() {
		display.width, display.height, colors.white, colors.orange = oldWidth, oldHeight, oldWhite, oldOrange
		*body, *stage, *scoreStage, *total, *rows = oldBody, oldStage, oldScoreStage, oldTotal, oldRows
		*stageBlink, *scoreBlink = oldStageBlink, oldScoreBlink
		GetClient, GetServer, gameFrameHook = oldClient, oldServer, oldFrame
	})
	GetClient = func() Client { return front }
	GetServer = func() Server { return clientInformTestServer{core: world} }
	clear(rows[:])
	*total = 14
	differences, events := 0, 0
	for i, tc := range cases {
		display.width, display.height, colors.white, colors.orange = tc.Window[0], tc.Window[1], tc.Palette[0], tc.Palette[3]
		*stage, *scoreStage, *stageBlink, *scoreBlink = tc.Stage, tc.Stage, tc.Blink, tc.Blink
		*body = nil
		if tc.Body {
			*body = unsafe.Pointer(alloc.InternCString16("Original 안내"))
		}
		reads := 0
		gameFrameHook = func() uint32 {
			reads++
			return tc.Frame
		}
		draw.SetFont(fontA)
		render.Data().SetTextColorPacked(0x07770777)
		render.events, render.onMeasure, render.onDraw, render.fontHeight = nil, nil, nil, tc.Height
		if tc.Change {
			measurements := 0
			render.onMeasure = func(text string) {
				measurements++
				if measurements == 1 {
					draw.SetFont(fontB)
				}
				switch text {
				case "Original 안내":
					*body = unsafe.Pointer(alloc.InternCString16("Updated 안내"))
				case "Continue 계속":
					colors.white = tc.Palette[2]
					draw.SetFont(fontA)
				}
			}
			render.onDraw = func() {
				display.width += 203
				display.height += 21
				colors.white = tc.Palette[1]
			}
		}
		var result int32
		var blink uint32
		switch tc.Mode {
		case "stage":
			result, blink = drawQuestBriefingStage_44F0F0(draw), *stageBlink
		case "score":
			result, blink = drawQuestBriefingScore_44E8E0(draw), *scoreBlink
		default:
			t.Fatalf("unexpected quest briefing %q", tc.Mode)
		}
		events += len(tc.Events)
		if reads != 1 || result != tc.Result || blink != tc.AfterBlink ||
			render.Data().TextColorPacked() != tc.Ink || !slices.Equal(render.events, tc.Events) {
			if differences == 0 {
				t.Logf("case %d (%s): result/blink/ink = %d/%d/%#08x, want %d/%d/%#08x, frame reads=%d\n got %v\nwant %v",
					i, tc.Mode, result, blink, render.Data().TextColorPacked(), tc.Result, tc.AfterBlink, tc.Ink, reads, render.events, tc.Events)
			}
			differences++
		}
	}
	if differences != 0 {
		t.Fatalf("%d/%d quest briefing draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("GAME.EXE quest stage and empty scoreboard: %d calls and %d draw events", len(cases), events)
}
