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
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type hudTextTestRender struct {
	shopTradeTestRender
	afterMeasure func()
	afterHeight  func()
}

func newHUDTextTestRender(t *testing.T) *hudTextTestRender {
	t.Helper()
	r := noxrender.NewRender(nil, nil)
	t.Cleanup(r.Part.Free)
	loadRenderTestFonts(t, r.GetFonts())
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	r.SetData(data)
	return &hudTextTestRender{shopTradeTestRender: shopTradeTestRender{meterRasterTestRenderer: meterRasterTestRenderer{r}}}
}

func (r *hudTextTestRender) FontHeight(font.Face) int {
	if r.afterHeight != nil {
		r.afterHeight()
	}
	return r.fontHeight
}

func (r *hudTextTestRender) GetStringSizeWrapped(face font.Face, text string, width int) image.Point {
	return r.GetStringSizeWrappedUTF16(face, utf16.Encode([]rune(text)), width, noxrender.TextPlain)
}

func (r *hudTextTestRender) GetStringSizeWrappedUTF16(_ font.Face, units []uint16, width int, style noxrender.TextStyle) image.Point {
	if style != noxrender.TextPlain {
		panic("unexpected HUD text measurement style")
	}
	r.noteDraw("measure", [4]int{width}, string(utf16.Decode(units)))
	if r.afterMeasure != nil {
		r.afterMeasure()
	}
	return image.Pt(5*len(units), r.fontHeight)
}

func (r *hudTextTestRender) DrawString(face font.Face, text string, at image.Point) int {
	return r.DrawStringUTF16(face, utf16.Encode([]rune(text)), at, noxrender.TextPlain)
}

func (r *hudTextTestRender) DrawStringUTF16(_ font.Face, units []uint16, at image.Point, style noxrender.TextStyle) int {
	if style != noxrender.TextPlain {
		panic("unexpected HUD text drawing style")
	}
	r.noteDraw("text", [4]int{at.X, at.Y}, string(utf16.Decode(units)))
	return at.X
}

func TestCenterMessageUsesTheSampledFrameForExpiration(t *testing.T) {
	const expires = 19
	slots := [centerMessageSlotCount]centerMessageSlot{{
		text:            [centerMessageTextCapacity]uint16{'A'},
		expirationFrame: expires,
	}}
	previous := clientItemStorageNative.newestCenterMessageSlot_69DF1C
	clientItemStorageNative.newestCenterMessageSlot_69DF1C = 0
	t.Cleanup(func() { clientItemStorageNative.newestCenterMessageSlot_69DF1C = previous })

	frame := uint32(expires)
	draws := 0
	result := drawClientMessageLinesWith(centerLineRenderServices{
		viewport: func() (int32, int32) { return 480, 0 },
		frame: func() uint32 {
			sample := frame
			frame++
			return sample
		},
		color: func(uint32) {},
		memory: func(base, offset uintptr) unsafe.Pointer {
			if base == centerMessageBase {
				return unsafe.Pointer(&slots[(offset-centerMessageSlotsOffset_69D790)/centerMessageSlotSize])
			}
			return memmap.PtrOff(base, offset)
		},
		width:      func(*uint16) int32 { return 8 },
		draw:       func(*uint16, int32, int32) { draws++ },
		fontHeight: func() int32 { return 12 },
	})
	if draws != 5 || result != expires+1 || frame != expires+2 {
		t.Fatalf("draw calls = %d, result = %d, next frame = %d, want 5, %d, %d", draws, result, frame, expires+1, expires+2)
	}
}

func TestCenterMessageDrawAgainstGAMEEXE(t *testing.T) {
	const black, white, older = 0x00010420, 0x001F7FFF, 0x80FE0399
	type centerLineCase struct {
		Viewport             [3]int
		FontHeight           int
		Start, Frame, Ink    uint32
		Expirations, Palette [3]uint32
		Advance, Change      bool
		Result               int32
		Events               []shopTradeDrawEvent
	}
	cases := []centerLineCase{{
		Viewport: [3]int{480, 0, 641}, FontHeight: 7, Frame: 19,
		Expirations: [3]uint32{19, 19, 19}, Palette: [3]uint32{black, white, older},
		Advance: true, Change: true, Result: 20, Ink: white,
		Events: []shopTradeDrawEvent{
			{"measure", [4]int{}, "A", black},
			{"text", [4]int{317, 344}, "New 이름", black}, {"text", [4]int{319, 344}, "New 이름", black},
			{"text", [4]int{317, 346}, "New 이름", black}, {"text", [4]int{319, 346}, "New 이름", black},
			{"text", [4]int{318, 345}, "New 이름", white},
		},
	}}
	if path := os.Getenv("NOX_ORIGINAL_CENTER_DRAW"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE center message fixture")
		}
	}
	render := newHUDTextTestRender(t)
	front := &mapInfoTestClient{clientMeterWindowTestClient: clientMeterWindowTestClient{render: render}}
	slots := memmap.PtrT[[centerMessageSlotCount]centerMessageSlot](centerMessageBase, centerMessageSlotsOffset_69D790)
	olderInk := memmap.PtrUint32(centerMessageBase, centerMessageOlderColor_84EA00)
	shadows := memmap.PtrT[[4][2]int32](0x587000, centerMessageShadowOffsets_5A1548)
	last := &clientItemStorageNative.newestCenterMessageSlot_69DF1C
	oldSlots, oldOlder, oldShadows, oldLast := *slots, *olderInk, *shadows, *last
	oldClient, oldFrame, oldWidth, oldPalette := GetClient, gameFrameHook, clientDisplayStorageNative.width, *clientRenderColors
	t.Cleanup(func() {
		*slots, *olderInk, *shadows, *last = oldSlots, oldOlder, oldShadows, oldLast
		GetClient, gameFrameHook, clientDisplayStorageNative.width, *clientRenderColors = oldClient, oldFrame, oldWidth, oldPalette
	})
	// The application loads this PE32 table during InitBlobData.
	*shadows = [4][2]int32{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}}
	GetClient = func() Client { return front }
	var current uint32
	gameFrameHook = func() uint32 { return current }
	labels := [centerMessageSlotCount]string{"A", "둘째", "third"}
	differences, events := 0, 0
	for i, tc := range cases {
		current, *last = tc.Frame, tc.Start
		front.view.Size.Y, front.view.Screen.Min.Y = tc.Viewport[0], tc.Viewport[1]
		clientDisplayStorageNative.width = int32(tc.Viewport[2])
		clientRenderColors.black, clientRenderColors.white, *olderInk = tc.Palette[0], tc.Palette[1], tc.Palette[2]
		for j, label := range labels {
			alloc.StrCopyZero16(slots[j].text[:], label)
			slots[j].expirationFrame = tc.Expirations[j]
		}
		render.Data().SetTextColorPacked(0x07770777)
		render.fontHeight, render.events, render.afterHeight, render.afterMeasure = tc.FontHeight, nil, nil, nil
		if tc.Advance {
			render.afterHeight = func() { current++ }
		}
		if tc.Change {
			index := tc.Start
			render.afterMeasure = func() {
				alloc.StrCopyZero16(slots[index].text[:], "New 이름")
				index = (index + centerMessageSlotCount - 1) % centerMessageSlotCount
			}
		}
		got := drawClientMessageLines_445530()
		events += len(tc.Events)
		if got != tc.Result || render.Data().TextColorPacked() != tc.Ink || !slices.Equal(render.events, tc.Events) {
			if differences == 0 {
				t.Logf("case %d: result and ink = %d/%#08x, want %d/%#08x\n got %v\nwant %v",
					i, got, render.Data().TextColorPacked(), tc.Result, tc.Ink, render.events, tc.Events)
			}
			differences++
		}
	}
	if differences != 0 {
		t.Fatalf("%d/%d center message draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("GAME.EXE center message ring: %d calls and %d draw events", len(cases), events)
}
