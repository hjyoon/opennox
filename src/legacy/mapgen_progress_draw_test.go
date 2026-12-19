package legacy

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mapgenProgressDrawEvent struct {
	Kind       string
	At         [4]int
	Text       string
	Ink, Shade uint32
}

type mapgenProgressDrawTestRender struct {
	shopTradeTestRender
	events []mapgenProgressDrawEvent
	frame  *uint32
	label  *unsafe.Pointer
	change bool
}

func (r *mapgenProgressDrawTestRender) note(kind string, at [4]int, text string) {
	r.events = append(r.events, mapgenProgressDrawEvent{kind, at, text, r.Data().TextColorPacked(), r.Data().ColorPacked()})
}

func (r *mapgenProgressDrawTestRender) DrawImageAt(img *noxrender.Image, at image.Point) {
	name := r.images[img]
	r.note("image", [4]int{at.X, at.Y}, name)
	if r.change && strings.HasPrefix(name, "background-") {
		*r.frame = (*r.frame + 7) % 32
	}
}

func (r *mapgenProgressDrawTestRender) measure(text string, length int) image.Point {
	r.note("measure", [4]int{}, text)
	if r.change {
		*r.label = unsafe.Pointer(alloc.InternCString16("Changed label 보임"))
	}
	return image.Pt(5*length, r.fontHeight)
}

func (r *mapgenProgressDrawTestRender) GetStringSizeWrapped(_ font.Face, text string, _ int) image.Point {
	return r.measure(text, len(utf16.Encode([]rune(text))))
}

func (r *mapgenProgressDrawTestRender) GetStringSizeWrappedUTF16(_ font.Face, units []uint16, _ int, _ noxrender.TextStyle) image.Point {
	return r.measure(string(utf16.Decode(units)), len(units))
}

func (r *mapgenProgressDrawTestRender) DrawStringHL(_ font.Face, text string, at image.Point) int {
	r.note("highlight", [4]int{at.X, at.Y}, text)
	return 1
}

func (r *mapgenProgressDrawTestRender) DrawStringUTF16(_ font.Face, units []uint16, at image.Point, style noxrender.TextStyle) int {
	if style != noxrender.TextHighlight {
		panic("unexpected map generation caption style")
	}
	r.note("highlight", [4]int{at.X, at.Y}, string(utf16.Decode(units)))
	return 1
}

func TestMapgenProgressDrawAgainstGAMEEXE(t *testing.T) {
	const initialInk, initialShade = 0x07770777, 0x39CE39CE
	const white, gray = 0x001F7FFF, 0x7C0003E0
	type progressCase struct {
		Code             byte
		Sequence         uint16
		PreviousSequence uint32
		Frame, NextFrame uint32
		Window           [2]int32
		FontHeight       int
		Palette          [2]uint32
		Change           bool
		Events           []mapgenProgressDrawEvent
		Last             uint32
		Label            string
		Ink, Shade       uint32
		Clip             [4]uint32
	}
	initialClip := [4]uint32{3, 4, 35, 45}
	shown := progressCase{
		Code: 0x9B, Sequence: 12, PreviousSequence: 11, Frame: 31, NextFrame: 7, Window: [2]int32{641, 481},
		FontHeight: 15, Palette: [2]uint32{white, gray}, Change: true, Last: 12,
		Label: "Changed label 보임", Ink: white, Shade: gray, Clip: [4]uint32{0, 0, 640, 480},
		Events: []mapgenProgressDrawEvent{
			{"sound", [4]int{897, 50}, "", initialInk, initialShade},
			{"clear", [4]int{}, "", initialInk, initialShade},
			{"image", [4]int{160, 120}, "background-3", initialInk, initialShade},
			{"image", [4]int{160, 120}, "arrow-6", initialInk, initialShade},
			{"lookup", [4]int{}, "Generating", initialInk, initialShade},
			{"measure", [4]int{}, "Generating 지도", initialInk, initialShade},
			{"highlight", [4]int{288, 140}, "Changed label 보임", white, gray},
			{"present", [4]int{}, "", white, gray},
		},
	}
	duplicate := shown
	duplicate.Sequence, duplicate.PreviousSequence, duplicate.Last = 65535, 65535, 65535
	duplicate.NextFrame, duplicate.Events, duplicate.Label = 31, nil, "Previously displayed"
	duplicate.Ink, duplicate.Shade, duplicate.Clip = initialInk, initialShade, initialClip
	cases := []progressCase{shown, duplicate}
	if path := os.Getenv("NOX_ORIGINAL_MAPGEN_PROGRESS_DRAW"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE mapgen display fixture")
		}
	}

	path := filepath.Join(t.TempDir(), "strings.json")
	const entries = `{"entries":[
		{"id":"guigen.c:Generating","vals":[{"str":"Generating 지도"}]},
		{"id":"guigen.c:Assembling","vals":[{"str":"Assembling map"}]},
		{"id":"guigen.c:Populating","vals":[{"str":"Populating map"}]}
	]}`
	if err := os.WriteFile(path, []byte(entries), 0600); err != nil {
		t.Fatal(err)
	}
	sm := strman.New()
	if err := sm.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	world := server.NewHigh(nil, nil, sm)
	t.Cleanup(world.Close)
	r := noxrender.NewRender(nil, nil)
	t.Cleanup(r.Part.Free)
	t.Cleanup(r.GetBag().Free)
	loadRenderTestFonts(t, r.GetFonts())
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	r.SetData(data)
	frame := memmap.PtrUint32(0x5D4594, mapgenCompassFrameOffset_71417C)
	label := memmap.PtrPtr(0x5D4594, mapgenProgressLabelOffset_714170)
	last := memmap.PtrUint32(0x5D4594, mapgenProgressLastSequenceOffset_714178)
	shade := memmap.PtrUint32(0x852978, defaultDarkGrayColorOffset_85297C)
	background := memmap.PtrT[[4]uint32](0x5D4594, mapgenCompassBackgroundImagesOffset_714160)
	arrow := memmap.PtrT[[32]uint32](0x5D4594, mapgenCompassArrowImagesOffset_7140E0)
	render := &mapgenProgressDrawTestRender{
		shopTradeTestRender: shopTradeTestRender{meterRasterTestRenderer: meterRasterTestRenderer{r}, images: make(map[*noxrender.Image]string)},
		frame:               frame, label: label,
	}
	var names []string
	for i := range background {
		names = append(names, "background-"+strconv.Itoa(i))
	}
	for i := range arrow {
		names = append(names, "arrow-"+strconv.Itoa(i))
	}
	images := loadRenderTestImages(t, &render.shopTradeTestRender, names)

	oldFrame, oldLabel, oldLast, oldShade, oldWhite := *frame, *label, *last, *shade, clientRenderColors.white
	oldBackground, oldArrow := *background, *arrow
	oldClient, oldServer := GetClient, GetServer
	oldSound, oldClear, oldPresent := ClientPlaySoundSpecial, Nox_client_clearScreen_440900, Nox_video_callCopyBackBuffer_4AD170
	display := clientDisplayStorageNative
	oldWidth, oldHeight := display.width, display.height
	clip := func() [4]uint32 {
		return [4]uint32{uint32(legacyWords.viewportClipLeft_975D38), uint32(legacyWords.viewportClipTop_975D34),
			uint32(legacyWords.viewportClipRight_975D20), uint32(legacyWords.viewportClipBottom_975D44)}
	}
	oldClip := clip()
	t.Cleanup(func() {
		*frame, *label, *last, *shade, clientRenderColors.white = oldFrame, oldLabel, oldLast, oldShade, oldWhite
		*background, *arrow = oldBackground, oldArrow
		GetClient, GetServer = oldClient, oldServer
		ClientPlaySoundSpecial, Nox_client_clearScreen_440900, Nox_video_callCopyBackBuffer_4AD170 = oldSound, oldClear, oldPresent
		display.width, display.height = oldWidth, oldHeight
		setViewportClipBounds_430B50(int32(oldClip[0]), int32(oldClip[1]), int32(oldClip[2]), int32(oldClip[3]))
	})
	for i := range background {
		background[i] = uint32(uintptr(images[i].C()))
	}
	for i := range arrow {
		arrow[i] = uint32(uintptr(images[len(background)+i].C()))
	}
	var code byte
	GetServer = func() Server {
		render.note("lookup", [4]int{}, mapgenProgressLabels[code-0x9B])
		return clientInformTestServer{core: world}
	}
	GetClient = func() Client { return clientMeterWindowTestClient{render: render} }
	ClientPlaySoundSpecial = func(id sound.ID, volume int) { render.note("sound", [4]int{int(id), volume}, "") }
	Nox_client_clearScreen_440900 = func() { render.note("clear", [4]int{}, "") }
	Nox_video_callCopyBackBuffer_4AD170 = func() { render.note("present", [4]int{}, "") }

	differences, events := 0, 0
	savedLabel := alloc.InternCString16("Previously displayed")
	for _, tc := range cases {
		code = tc.Code
		packet := [3]byte{code}
		binary.LittleEndian.PutUint16(packet[1:], tc.Sequence)
		*frame, *last, *label = tc.Frame, tc.PreviousSequence, unsafe.Pointer(savedLabel)
		display.width, display.height = tc.Window[0], tc.Window[1]
		setViewportClipBounds_430B50(int32(initialClip[0]), int32(initialClip[1]), int32(initialClip[2]), int32(initialClip[3]))
		clientRenderColors.white, *shade = tc.Palette[0], tc.Palette[1]
		data.SetTextColorPacked(initialInk)
		data.SetColorPacked(initialShade)
		render.events, render.fontHeight, render.change = render.events[:0], tc.FontHeight, tc.Change
		sequence := drawMapgenProgress(packet[:])
		events += len(tc.Events)
		if sequence == int16(tc.Sequence) && *last == tc.Last && *frame == tc.NextFrame && clip() == tc.Clip &&
			alloc.GoString16((*uint16)(*label)) == tc.Label && data.TextColorPacked() == tc.Ink &&
			data.ColorPacked() == tc.Shade && slices.Equal(render.events, tc.Events) {
			continue
		}
		differences++
		if differences <= 3 {
			t.Logf("code=%#x sequence=%d frame=%d: events %v want %v", code, tc.Sequence, tc.Frame, render.events, tc.Events)
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d map generation draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d map generation draws and %d events", len(cases), events)
}
