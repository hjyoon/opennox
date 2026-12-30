package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

type meterRasterTestRenderer struct {
	*noxrender.NoxRender
}

func (r meterRasterTestRenderer) SetFullRenderClip_437290() {
	bounds := r.Data().RenderBounds()
	r.Data().SetRenderClipRect_49F6F0(bounds.Min, bounds.Size())
}

func (meterRasterTestRenderer) ClipToCroppedSpriteBottom_49F7C0() {
	panic("unexpected sprite crop in meter raster test")
}

func (meterRasterTestRenderer) SetColorMultAndIntensityRGB(_, _, _ byte) byte {
	panic("unexpected sprite tint in meter raster test")
}

func (meterRasterTestRenderer) DrawCircleSegment_4AE6F0(_, _, _, _ int, _ color.Color) {
	panic("unexpected circle segment in meter raster test")
}

func (meterRasterTestRenderer) DrawImageAt(_ *noxrender.Image, _ image.Point) {
	panic("unexpected sprite in meter raster test")
}

type meterRasterTestClient struct {
	clientMeterWindowTestClient
}

func (meterRasterTestClient) GetInputSeq() uint { return 51 }

func TestMeterPackedColorsAgainstGAMEEXE(t *testing.T) {
	const width, height = 128, 160
	const initialColor = 0x01230123
	type meterCase struct {
		Kind                 string
		Index                int
		Poisoned, Suppressed bool
		Current, Maximum     int32
		Stride               int
		Clip                 [4]int
		Clipping             bool
		Palette              [7]uint32
		Point                [2]int
		FrameSHA256          string
		Color                uint32
		AlphaEnabled         bool
		Sequences            []uint32
	}
	base := meterCase{
		Stride: width, Clip: [4]int{0, 0, width, height}, Point: [2]int{7, 11},
		Palette: [7]uint32{0x04400000, 0x5C00000F, 0x22661C00, 0x702002A0, 0x7F000015, 0x03E07C00, 0x001F8000},
	}
	floating, charges, bubble := base, base, base
	floating.Kind, floating.Current, floating.Maximum = "floating", 75, 100
	floating.Color, floating.FrameSHA256 = base.Palette[1], "8957118c6bb257fa451bb2787dd4f0d406902ba06814b67ee26829735e52bc14"
	charges.Kind, charges.Index, charges.Current, charges.Maximum = "charges", 5, 2, 4
	charges.Color, charges.FrameSHA256 = base.Palette[6], "9379bfd3cfedd28adbf0078da779ab526332e9282ee67fe57f1f1561ac755e4d"
	charges.Sequences = make([]uint32, weaponChargeRowCount)
	for i := range charges.Sequences {
		if i != 15 && i != 30 && i != 46 {
			charges.Sequences[i] = 51
		}
	}
	bubble.Kind = "bubble"
	bubble.Color, bubble.FrameSHA256 = base.Palette[4], "6ef2c574c5c42bd8325d1b4b6e8e468417bed9aba7545825aa7c80db6363ed80"
	cases := []meterCase{floating, charges, bubble}
	if path := os.Getenv("NOX_ORIGINAL_HUD_PACKED_COLORS"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		cases = nil
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE meter fixture")
		}
	}

	const pendingMap = noxflags.GameMapDownloadPending | noxflags.GameMapChangePending
	floatingMana := memmap.PtrUint32(0x85B3FC, 944)
	floatingPoison := memmap.PtrUint32(0x85B3FC, 984)
	rows := weaponChargeGaugeRows_5AB1C0()
	oldMana, oldPoison, oldRows := *floatingMana, *floatingPoison, *rows
	oldMeters, oldState := *clientTubeMeters, *clientTubeState
	oldBlack, oldDarkRed, oldClient := clientRenderColors.black, clientRenderColors.darkRed, GetClient
	oldWidth, oldHeight := clientDisplayStorageNative.width, clientDisplayStorageNative.height
	oldPlayer := worldOwnerStorage.localClientPlayerWord_853BB0
	oldSuppression, oldFlags := WorldDrawSuppressed_85B7C4(), noxflags.GetGame()&pendingMap
	t.Cleanup(func() {
		*floatingMana, *floatingPoison, *rows = oldMana, oldPoison, oldRows
		*clientTubeMeters, *clientTubeState = oldMeters, oldState
		clientRenderColors.black, clientRenderColors.darkRed, GetClient = oldBlack, oldDarkRed, oldClient
		clientDisplayStorageNative.width, clientDisplayStorageNative.height = oldWidth, oldHeight
		worldOwnerStorage.localClientPlayerWord_853BB0 = oldPlayer
		SetWorldDrawSuppressed_85B7C4(oldSuppression)
		if oldFlags != 0 {
			noxflags.SetGame(oldFlags)
		}
	})
	noxflags.UnsetGame(pendingMap)
	worldOwnerStorage.localClientPlayerWord_853BB0 = 0
	clientDisplayStorageNative.width, clientDisplayStorageNative.height = width, height

	renderer := meterRasterTestRenderer{noxrender.NewRender(nil, nil)}
	t.Cleanup(renderer.Part.Free)
	data, freeData := noxrender.NewRenderData()
	t.Cleanup(freeData)
	renderer.SetData(data)
	windows := gui.NewHigh(nil)
	t.Cleanup(windows.DestroyAll)
	GetClient = func() Client {
		return meterRasterTestClient{clientMeterWindowTestClient{front: &client.Client{GUI: windows}, render: renderer}}
	}
	var meterWindows [len(*clientTubeMeters)]*gui.Window
	for i := range meterWindows {
		meterWindows[i] = createMeterWindow(nil, gui.StatusEnabled, 0, 0, 20, 20, i, clientMeterCallbacks{}, nil, nil, "")
	}
	bounds := image.Rect(0, 0, width, height)
	frameBytes := make([]byte, 2*(width+1)*height)
	differences, checkedPixels := 0, 0
	for _, tc := range cases {
		frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*height), Stride: tc.Stride, Rect: bounds}
		for i := range frame.Pix {
			frame.Pix[i] = 0x2424
		}
		renderer.SetPixBuffer(frame)
		data.SetRenderBounds(bounds)
		data.SetRenderClipRect_49F6F0(image.Pt(tc.Clip[0], tc.Clip[1]), image.Pt(tc.Clip[2]-tc.Clip[0], tc.Clip[3]-tc.Clip[1]))
		data.SetClip(tc.Clipping)
		data.SetAlphaEnabled(false)
		data.SetAlpha(73)
		data.SetColor2Packed(initialColor)
		win := meterWindows[tc.Index]
		win.SetPos(image.Pt(tc.Point[0], tc.Point[1]))

		clientRenderColors.black, clientRenderColors.darkRed = tc.Palette[0], tc.Palette[1]
		*floatingMana, *floatingPoison = tc.Palette[2], tc.Palette[3]
		clientTubeState.poisoned = uint32(bool2int(tc.Poisoned))
		SetWorldDrawSuppressed_85B7C4(bool2int(tc.Suppressed))
		clientTubeMeters[tc.Index] = clientTubeRecord{
			current: uint32(tc.Current), maximum: uint32(tc.Maximum), color: tc.Palette[5], shadow: tc.Palette[6],
		}
		var sequence []uint32
		switch tc.Kind {
		case "floating":
			drawClientFloatingMeter(win, nil)
		case "charges":
			for i := range rows {
				(*rows)[i] = weaponChargeGaugeRow{x: uint8(i % 4), y: uint8(i), width: uint8(i%6 + 1)}
				if i%11 == 0 {
					(*rows)[i].lastInputSequence = 51
				}
			}
			drawWeaponCharges_471250(win, nil)
			sequence = make([]uint32, len(*rows))
			for i, row := range rows {
				sequence[i] = row.lastInputSequence
			}
		case "bubble":
			setMeterColor(tc.Palette[4])
			drawMeterBubblePixel_4720C0(int32(tc.Point[0]), int32(tc.Point[1]))
		default:
			t.Fatalf("unknown GAME.EXE meter %q", tc.Kind)
		}
		for i, pixel := range frame.Pix {
			binary.LittleEndian.PutUint16(frameBytes[i*2:], pixel)
		}
		sum := sha256.Sum256(frameBytes[:len(frame.Pix)*2])
		frameMatches := hex.EncodeToString(sum[:]) == tc.FrameSHA256
		sequenceMatches := slices.Equal(sequence, tc.Sequences)
		checkedPixels += len(frame.Pix)
		if !frameMatches || !sequenceMatches || data.Color2Packed() != tc.Color || data.IsAlphaEnabled() != tc.AlphaEnabled {
			differences++
			if differences <= 8 {
				t.Logf("%s %d/%d clip=%v stride=%d: frame match=%v, sequence match=%v, color=%#08x want %#08x, alpha=%v want %v",
					tc.Kind, tc.Current, tc.Maximum, tc.Clip, tc.Stride, frameMatches, sequenceMatches, data.Color2Packed(), tc.Color, data.IsAlphaEnabled(), tc.AlphaEnabled)
			}
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d packed meter frames differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d packed HUD frames and %d pixel words", len(cases), checkedPixels)
}
