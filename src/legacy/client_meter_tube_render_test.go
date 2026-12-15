package legacy

import (
	"image"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
)

type clientMeterWindowTestClient struct {
	Client
	front  *client.Client
	render Render2
}

func (c clientMeterWindowTestClient) Cli() *client.Client { return c.front }
func (c clientMeterWindowTestClient) R2() Render2         { return c.render }

func TestClientMeterWindowKeepsPE32WidgetIndex(t *testing.T) {
	windows := gui.NewHigh(nil)
	oldClient := GetClient
	t.Cleanup(func() {
		windows.DestroyAll()
		GetClient = oldClient
	})
	GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: windows}} }
	for index := range clientTubeMeters {
		observed := -1
		win := createMeterWindow(nil, gui.StatusEnabled, 0, 0, 20, 20, index, clientMeterCallbacks{}, nil,
			func(win *gui.Window, _ *gui.WindowData) int {
				observed = int(uintptr(win.WidgetData))
				return 1
			}, "")
		win.Draw()
		if observed != index {
			t.Errorf("meter %d draw read widget index %d", index, observed)
		}
	}
}

func TestClientMeterViewport471527PreservesOtherPE32Words(t *testing.T) {
	const originalViewportOffset = 0x6DEED8 - 0x5D4594
	words := memmap.PtrT[[13]uint32](0x5D4594, originalViewportOffset)
	oldWords := *words
	t.Cleanup(func() { *words = oldWords })
	*words = [13]uint32{1, 2, 3, 4, 5, 6, 0x80000000, 0xffffffff, 9, 10, 0xffffffff, 0x80000000, 0xfffffffd}

	initClientOverlayViewport(potionBottleViewportOffset_6DEED8, ntype.Point32{X: 640, Y: 480})
	want := [13]uint32{0, 0, 640, 480, 0, 0, 0x80000000, 0xffffffff, 640, 480, 0xffffffff, 0x80000000, 0xfffffffd}
	if *words != want {
		t.Fatalf("original viewport words after initialization = %x, want %x", words, want)
	}
	resizeClientOverlayViewport(potionBottleViewportOffset_6DEED8, image.Pt(1024, 768))
	want[2], want[3], want[8], want[9] = 1024, 768, 1024, 768
	if *words != want {
		t.Fatalf("original viewport words after resize = %x, want %x", words, want)
	}
	viewport := packedGUIViewport(potionBottleViewportOffset_6DEED8)
	if viewport.Screen != image.Rect(0, 0, 1024, 768) || viewport.Size != image.Pt(1024, 768) ||
		viewport.World.Max != image.Pt(-1<<31, -1) || viewport.ReservedAt28 != 0xffffffff ||
		viewport.ReservedAt2C != 0x80000000 || viewport.CameraShakeY != -3 {
		t.Fatalf("translated viewport = %+v", viewport)
	}
}

func TestClientTubeSignedFillHeight(t *testing.T) {
	for _, tc := range []struct {
		current, maximum int32
		bar, tube        int32
	}{
		{75, 100, 36, 93},
		{-10, 100, -4, -12},
		{10, -100, -4, -12},
		{-1 << 31, -1, 0, 0},
	} {
		meter := clientTubeRecord{current: uint32(tc.current), maximum: uint32(tc.maximum)}
		if bar, tube := meter.scaledFill(48), meter.scaledFill(125); bar != tc.bar || tube != tc.tube {
			t.Errorf("current=%d maximum=%d: bar, tube = %d, %d, want %d, %d",
				tc.current, tc.maximum, bar, tube, tc.bar, tc.tube)
		}
	}
}

func TestFloatingMeterKeepsEmptyFillOnDivisionOverflow(t *testing.T) {
	meter := clientTubeRecord{current: 1 << 27, maximum: ^uint32(0)}
	if got := meter.scaledFill(48); got != 0 {
		t.Errorf("floating meter fill = %d, want an empty meter after overflow", got)
	}
}

func TestClientMeterInitClearsOriginalBubbleActiveWords(t *testing.T) {
	const base = 0x6DF3D0 - 0x5D4594
	records := memmap.PtrT[[2][64][6]uint32](0x5D4594, base)
	poisonColor := memmap.PtrUint32(0x5D4594, poisonMeterColorOffset_6DEF10)
	poisonShadow := memmap.PtrUint32(0x5D4594, poisonMeterShadowOffset_6DF314)
	oldRecords, oldState, oldMeters := *records, *clientTubeState, *clientTubeMeters
	oldPoisonColor, oldPoisonShadow := *poisonColor, *poisonShadow
	t.Cleanup(func() {
		*records, *clientTubeState, *clientTubeMeters = oldRecords, oldState, oldMeters
		*poisonColor, *poisonShadow = oldPoisonColor, oldPoisonShadow
	})
	const inactiveWord = 4
	var want [2][64][6]uint32
	for tube := range records {
		for row := range records[tube] {
			for word := range records[tube][row] {
				value := uint32(1 + tube*384 + row*6 + word)
				records[tube][row][word] = value
				if word != inactiveWord {
					want[tube][row][word] = value
				}
			}
		}
	}
	initClientMeterColors()
	if *records != want {
		t.Fatal("meter initialization changed words outside the two PE32 active columns or left active bubbles")
	}
}
