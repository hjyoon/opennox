package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"os"
	"testing"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type minimapRasterTestClient struct {
	clientMeterWindowTestClient
	viewport noxrender.Viewport
}

func (c *minimapRasterTestClient) Viewport() *noxrender.Viewport { return &c.viewport }

func TestMinimapAndManaTubePackedColorsAgainstGAMEEXE(t *testing.T) {
	const width, height = 128, 160
	const packed = 0x03E07C00
	type rasterCase struct {
		Kind                   string
		Geometry, Clip         [4]int
		Clipping               bool
		ParameterA, ParameterB int32
		Packed, Color          uint32
		Stride                 int
		AlphaEnabled           bool
		AlphaByte              uint8
		FinalClip              [4]int
		FrameSHA256            string
	}
	base := rasterCase{
		Clip: [4]int{0, 0, width, height}, FinalClip: [4]int{0, 0, width, height},
		Packed: packed, Color: packed, Stride: width, AlphaByte: 73,
	}
	line, dot, outline, tube, background := base, base, base, base, base
	line.Kind, line.Geometry, line.ParameterA = "line", [4]int{4, 7, 11, 7}, -1
	line.FrameSHA256 = "e4a0351660929a70fa7b6f7fae6c518e4108a981e2ed89204756597cf35856d5"
	dot.Kind, dot.Geometry, dot.ParameterA = "dot", [4]int{8, 11, 0, 0}, 1200
	dot.FrameSHA256 = "9d35ed2f677fc302025d681a790ca3ddb49d581e66acf5671536c93046d6d49e"
	outline.Kind, outline.Geometry = "outline", [4]int{7, 9, 0, 0}
	outline.FrameSHA256 = "e88aaeaf50588da11f05a7de2394144275247af6a1e16140f39080a74271e9f8"
	tube.Kind, tube.Geometry, tube.ParameterA, tube.ParameterB = "tube", [4]int{7, 11, 1, 0}, 1, 1
	tube.FrameSHA256 = "0402bd2b793a36d8916bdfda9ac197e3871bfac33f5f31f996e2ee06fc4986de"
	partialTube := tube
	partialTube.ParameterA, partialTube.ParameterB = 30, 100
	partialTube.FrameSHA256 = "f630ae9397d9f987a937e377f94add86914014776c7209d2cb2e174349c52098"
	background.Kind, background.Clipping, background.ParameterA = "background", true, 21
	background.FinalClip, background.AlphaByte = [4]int{0, 69, 21, 90}, 40
	background.FrameSHA256 = "2c606d54681c51fc254aee78ec57f21c83f3fa6feb7fec3873698c93406b9af7"
	partialBackground := background
	partialBackground.ParameterA = 7
	partialBackground.FrameSHA256 = "cc156a11c9fb6c52a8b71f36f79834807266f242b4a1a81abd69e787acd76b3a"
	cases := []rasterCase{line, dot, outline, tube, partialTube, background, partialBackground}
	if path := os.Getenv("NOX_ORIGINAL_MINIMAP_PACKED_COLORS"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		cases = nil
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE minimap raster fixture")
		}
	}

	oldClient, oldRenderData := GetClient, currentRenderData_973FA8
	oldWidth, oldHeight := clientDisplayStorageNative.width, clientDisplayStorageNative.height
	oldBlack, oldPoison := clientRenderColors.black, clientTubeState.poisoned
	oldZoom, oldBubbles := readMinimapZoom_472530(), Get_nox_client_renderBubbles_80844()
	oldTube, oldStamina := clientTubeMeters[1], clientTubeMeters[4]
	t.Cleanup(func() {
		GetClient, currentRenderData_973FA8 = oldClient, oldRenderData
		clientDisplayStorageNative.width, clientDisplayStorageNative.height = oldWidth, oldHeight
		clientRenderColors.black, clientTubeState.poisoned = oldBlack, oldPoison
		SetMinimapZoom(uint32(oldZoom))
		Set_nox_client_renderBubbles_80844(oldBubbles)
		clientTubeMeters[1], clientTubeMeters[4] = oldTube, oldStamina
	})
	clientDisplayStorageNative.width, clientDisplayStorageNative.height = width, height
	clientTubeState.poisoned = 0
	clientTubeMeters[4] = clientTubeRecord{current: 100, maximum: 100}
	Set_nox_client_renderBubbles_80844(0)

	renderer := meterRasterTestRenderer{noxrender.NewRender(nil, nil)}
	t.Cleanup(renderer.Part.Free)
	data, freeData := noxrender.NewRenderData()
	t.Cleanup(freeData)
	renderer.SetData(data)
	SetCurrentRenderData_973FA8(data)
	windows := gui.NewHigh(nil)
	t.Cleanup(windows.DestroyAll)
	front := &minimapRasterTestClient{
		clientMeterWindowTestClient: clientMeterWindowTestClient{front: &client.Client{GUI: windows}, render: renderer},
	}
	GetClient = func() Client { return front }
	win := createMeterWindow(nil, gui.StatusEnabled, 0, 0, 20, 20, 1, clientMeterCallbacks{}, nil, nil, "")
	bounds := image.Rect(0, 0, width, height)
	frameBytes := make([]byte, 2*(width+1)*height)
	counts := make(map[string]int)
	differences, checkedPixels := 0, 0
	for _, tc := range cases {
		frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*height), Stride: tc.Stride, Rect: bounds}
		for i := range frame.Pix {
			frame.Pix[i] = 0x2424
		}
		renderer.SetPixBuffer(frame)
		renderer.ClearPoints()
		data.SetRenderBounds(bounds)
		data.SetRenderClipRect_49F6F0(image.Pt(tc.Clip[0], tc.Clip[1]), image.Pt(tc.Clip[2]-tc.Clip[0], tc.Clip[3]-tc.Clip[1]))
		data.SetClip(tc.Clipping)
		data.SetAlphaEnabled(false)
		data.SetAlpha(73)
		data.SetColor2Packed(tc.Packed)
		clientRenderColors.black = tc.Packed
		x, y, x2, y2 := int32(tc.Geometry[0]), int32(tc.Geometry[1]), int32(tc.Geometry[2]), int32(tc.Geometry[3])
		result := int32(1)
		switch tc.Kind {
		case "line":
			if tc.ParameterA >= 0 {
				data.SetAlphaEnabled(true)
				data.SetAlpha(uint8(tc.ParameterA))
			}
			result = drawMinimapColoredLine_473380(x, y, x2, y2, int32(tc.Packed))
		case "dot":
			SetMinimapZoom(uint32(tc.ParameterA))
			drawMinimapDot_473570(x, y, tc.ParameterB)
		case "outline":
			point := [2]int32{x, y}
			if tc.ParameterA == 0 {
				result = drawMinimapFlag_4733B0(&point)
			} else {
				result = drawMinimapCrown_473420(&point)
			}
		case "tube":
			clientTubeMeters[1] = clientTubeRecord{current: uint32(tc.ParameterA), maximum: uint32(tc.ParameterB), color: tc.Packed}
			windows.ViewportInset_973F40 = int(x2)
			win.SetPos(image.Pt(int(x), int(y)))
			result = int32(drawClientTube(win, nil))
		case "background":
			front.viewport.Screen.Min.X = int(tc.ParameterA)
			drawClientMinimapBackground_472644((height-width/6)/2, width/6)
		default:
			t.Fatalf("unknown GAME.EXE minimap raster %q", tc.Kind)
		}
		for i, pixel := range frame.Pix {
			binary.LittleEndian.PutUint16(frameBytes[i*2:], pixel)
		}
		sum := sha256.Sum256(frameBytes[:len(frame.Pix)*2])
		frameMatches := hex.EncodeToString(sum[:]) == tc.FrameSHA256
		wantClip := image.Rect(tc.FinalClip[0], tc.FinalClip[1], tc.FinalClip[2], tc.FinalClip[3])
		_, pointsRemain := renderer.LastPoint(true)
		checkedPixels += len(frame.Pix)
		if !frameMatches || pointsRemain || result != 1 || data.ImageClipBounds() != wantClip ||
			data.Color2Packed() != tc.Color || data.IsAlphaEnabled() != tc.AlphaEnabled || data.Alpha() != tc.AlphaByte {
			differences++
			counts[tc.Kind]++
			if counts[tc.Kind] <= 3 {
				t.Logf("%s %v params=%d,%d stride=%d packed=%#08x: pixel match=%v, color=%#08x want %#08x, clip=%v want %v, alpha=%v/%d want %v/%d, result=%d, points cleared=%v",
					tc.Kind, tc.Geometry, tc.ParameterA, tc.ParameterB, tc.Stride, tc.Packed, frameMatches, data.Color2Packed(), tc.Color,
					data.ImageClipBounds(), wantClip, data.IsAlphaEnabled(), data.Alpha(), tc.AlphaEnabled, tc.AlphaByte, result, !pointsRemain)
			}
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d minimap and mana tube frames differ from GAME.EXE: %v", differences, len(cases), counts)
	}
	t.Logf("matched %d minimap and mana tube frames and %d pixel words", len(cases), checkedPixels)
}
