package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unicode/utf16"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func loadRenderTestFonts(t *testing.T, fonts *noxrender.RenderFonts) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{noxfont.DefaultFile, noxfont.LargeFile, noxfont.NumbersFile, noxfont.SmallFile} {
		if err := os.WriteFile(filepath.Join(dir, name+".ttf"), goregular.TTF, 0600); err != nil {
			t.Fatal(err)
		}
	}
	oldData := ""
	if datapath.Found() {
		oldData = datapath.Data()
	}
	datapath.SetData(dir)
	defer datapath.SetData(oldData)
	handles.InitHigh()
	t.Cleanup(handles.Release)
	if err := fonts.Load(0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(fonts.Free)
	oldTextFlag := noxflags.GetEngine() & noxflags.EngineNoTextRendering
	noxflags.UnsetEngine(noxflags.EngineNoTextRendering)
	t.Cleanup(func() { noxflags.SetEngine(oldTextFlag) })
}

type bubbleTestLine struct {
	Points [4]int
	Word   uint32
}

type bubbleTestText struct {
	Text        string
	At          [4]int
	Ink, Shadow uint32
}

type bubbleTestRenderer struct {
	meterRasterTestRenderer
	pending      [2]image.Point
	pointCount   int
	lines        []bubbleTestLine
	texts        []bubbleTestText
	mutateShadow bool
	shadow       *uint32
}

func (r *bubbleTestRenderer) recordLine(word uint32) {
	r.lines = append(r.lines, bubbleTestLine{
		[4]int{r.pending[0].X, r.pending[0].Y, r.pending[1].X, r.pending[1].Y}, word,
	})
	r.pointCount = 0
	if r.mutateShadow && len(r.lines) == 2 {
		*r.shadow = 0x03e0001f
	}
}

func (r *bubbleTestRenderer) AddPoint(pos image.Point) {
	r.pending[r.pointCount] = pos
	r.pointCount++
	r.meterRasterTestRenderer.AddPoint(pos)
}

func (r *bubbleTestRenderer) DrawLineFromPoints(cl color.Color, arr ...image.Point) bool {
	r.recordLine(noxcolor.ToRGBA5551Color(cl).Color32())
	return r.meterRasterTestRenderer.DrawLineFromPoints(cl, arr...)
}

func (r *bubbleTestRenderer) DrawLineFromPointsPacked(word uint32, arr ...image.Point) bool {
	r.recordLine(word)
	return r.meterRasterTestRenderer.DrawLineFromPointsPacked(word, arr...)
}

func (r *bubbleTestRenderer) DrawStringWrappedUTF16(_ font.Face, units []uint16, rect image.Rectangle, style noxrender.TextStyle) int {
	if style != noxrender.TextHighlight {
		panic("chat bubble text must use the highlighted draw path")
	}
	r.texts = append(r.texts, bubbleTestText{string(utf16.Decode(units)), [4]int{rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy()},
		r.Data().TextColorPacked(), r.Data().ColorPacked()})
	return 1
}

func TestChatBubblePackedColorsAgainstGAMEEXE(t *testing.T) {
	const width, height = 128, 160
	const outline, gray, white = 0x7C0003E0, 0x014F001F, 0x001F7FFF
	type bubbleCase struct {
		Geometry, Clip                 [4]int
		FontHeight, Stride, Team       int
		Tail                           uint32
		Clipping, WithPlayer, WithName bool
		MutateShadow                   bool
		Palette                        [3]uint32
		TextCalls                      []bubbleTestText
		Lines                          []bubbleTestLine
		Text, Shade, Line              uint32
		FrameSHA256                    string
	}
	bubble := bubbleCase{
		Geometry: [4]int{20, 24, 25, 14}, Clip: [4]int{0, 0, width, height}, Stride: width,
		Team: -2, FontHeight: 9, Tail: 1, MutateShadow: true,
		Palette: [3]uint32{outline, gray, white}, Text: white, Shade: 0x03E0001F, Line: gray,
		TextCalls:   []bubbleTestText{{"Aa! 말", [4]int{19, 23, 128, 0}, white, 0x03E0001F}},
		FrameSHA256: "fa18e10ab6d84ec833d9b5de59c615a349dfa1d90162ac640581fc2ecc44f7bd",
	}
	fullName := bubble
	fullName.Team, fullName.FontHeight, fullName.Tail, fullName.MutateShadow = 2, 8, 0, false
	fullName.WithPlayer, fullName.WithName = true, true
	fullName.Text, fullName.Shade = 0x021803FF, outline
	fullName.TextCalls = []bubbleTestText{
		{"Aa! 말", [4]int{19, 23, 128, 0}, white, outline},
		{"Jack", [4]int{19, 14, 128, 0}, fullName.Text, outline},
	}
	fullName.FrameSHA256 = "37d1bd3fa4dddbd864a4682e98b0056c54567dc0c391af53aff03e9dff5e3230"
	noTeamColor := fullName
	noTeamColor.Team, noTeamColor.Text = 255, white
	noTeamColor.TextCalls = slices.Clone(fullName.TextCalls)
	noTeamColor.TextCalls[1].Ink = white
	cases := []bubbleCase{bubble, fullName, noTeamColor}
	if path := os.Getenv("NOX_ORIGINAL_CHAT_PACKED_COLORS"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE chat bubble fixture")
		}
	}

	renderer := bubbleTestRenderer{meterRasterTestRenderer: meterRasterTestRenderer{noxrender.NewRender(nil, nil)}}
	t.Cleanup(renderer.Part.Free)
	loadRenderTestFonts(t, renderer.GetFonts())
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	renderer.SetData(data)
	core := server.New(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(core.Close)
	player := core.Players.ByIndRaw(3)
	copy(player.NameFinal[:], utf16.Encode([]rune("Jack")))
	team := core.Teams.Create(2)
	testDrawable := client.Drawable{ObjClass: 4, NetCode32: 17}
	front := &client.Client{}

	shadow := memmap.PtrUint32(0x852978, defaultDarkGrayColorOffset_85297C)
	second := memmap.PtrUint32(0x85B3FC, DefaultGrayColorOffset_85B7B8)
	oldPalette, oldShadow, oldSecond := *clientRenderColors, *shadow, *second
	oldClient, oldServer := GetClient, GetServer
	wasHost := noxflags.HasGame(noxflags.GameHost)
	t.Cleanup(func() {
		*clientRenderColors, *shadow, *second = oldPalette, oldShadow, oldSecond
		GetClient, GetServer = oldClient, oldServer
		if wasHost {
			noxflags.SetGame(noxflags.GameHost)
		}
	})
	noxflags.UnsetGame(noxflags.GameHost)
	GetClient = func() Client { return clientMeterWindowTestClient{front: front, render: &renderer} }
	GetServer = func() Server { return clientInformTestServer{core: core} }
	renderer.shadow = shadow
	bounds := image.Rect(0, 0, width, height)
	frameBytes := make([]byte, 2*(width+1)*height)
	differences, checkedLines, checkedPixels := 0, 0, 0
	for _, tc := range cases {
		frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*height), Rect: bounds, Stride: tc.Stride}
		for i := range frame.Pix {
			frame.Pix[i] = 0x2424
		}
		renderer.SetPixBuffer(frame)
		renderer.ClearPoints()
		renderer.lines, renderer.texts = renderer.lines[:0], renderer.texts[:0]
		renderer.pointCount, renderer.mutateShadow = 0, tc.MutateShadow
		data.SetRenderBounds(bounds)
		data.SetRenderClipRect_49F6F0(image.Pt(tc.Clip[0], tc.Clip[1]), image.Pt(tc.Clip[2]-tc.Clip[0], tc.Clip[3]-tc.Clip[1]))
		data.SetClip(tc.Clipping)
		data.SetAlphaEnabled(false)
		*shadow, *second, clientRenderColors.white = tc.Palette[0], tc.Palette[1], tc.Palette[2]
		clientRenderColors.lightRed = 0x001F23BF
		clientRenderColors.skyBlue = 0x021803FF
		clientRenderColors.lightGreen = 0x03E01BF0
		clientRenderColors.blue = 0x001F7C00
		clientRenderColors.yellow = 0x7FE003E0
		clientRenderColors.darkRed = 0x30002800
		clientRenderColors.black = 0x00007C01
		clientRenderColors.orange = 0x4AC01BE4

		rec := chatBubble{
			x: int32(tc.Geometry[0]), y: int32(tc.Geometry[1]), width: int32(tc.Geometry[2]), height: int32(tc.Geometry[3]),
			netCode: 17, drawTail: tc.Tail,
		}
		copy(rec.text[:], utf16.Encode([]rune("Aa! 말")))
		front.Objs.DrawableHead_6D3DC0 = nil
		if tc.WithPlayer {
			rec.drawable = &testDrawable
			if tc.Team != -2 {
				testDrawable.TeamVal.ID = 5
				if tc.Team >= 0 {
					team.ColorInd = server.TeamColor(tc.Team)
					testDrawable.TeamVal.ID = team.ID()
				}
				front.Objs.DrawableHead_6D3DC0 = &testDrawable
			}
		}
		player.Active, player.NetCodeVal = 0, 0
		if tc.WithName {
			player.Active, player.NetCodeVal = 1, 17
		}
		drawVisibleChatBubble_48D9E0(&rec, int32(tc.FontHeight))
		for i, pixel := range frame.Pix {
			binary.LittleEndian.PutUint16(frameBytes[2*i:], pixel)
		}
		digest := sha256.Sum256(frameBytes[:2*len(frame.Pix)])
		frameMatches := hex.EncodeToString(digest[:]) == tc.FrameSHA256
		linesMatch := tc.Lines == nil || slices.Equal(renderer.lines, tc.Lines)
		textMatches := slices.Equal(renderer.texts, tc.TextCalls)
		checkedLines += len(renderer.lines)
		checkedPixels += len(frame.Pix)
		if !frameMatches || !linesMatch || !textMatches ||
			data.ColorPacked() != tc.Shade || data.Color2Packed() != tc.Line || data.TextColorPacked() != tc.Text {
			differences++
			if differences <= 7 {
				t.Logf("bubble %v tail=%d team=%d clip=%v: pixels=%t lines=%t text=%t, shade=%08x/%08x, line=%08x/%08x, ink=%08x/%08x",
					tc.Geometry, tc.Tail, tc.Team, tc.Clip, frameMatches, linesMatch, textMatches,
					data.ColorPacked(), tc.Shade, data.Color2Packed(), tc.Line, data.TextColorPacked(), tc.Text)
				if !linesMatch {
					for i := range min(len(renderer.lines), len(tc.Lines)) {
						if got, want := renderer.lines[i], tc.Lines[i]; got.Points != want.Points {
							t.Logf("stroke %d points %v, want %v", i, got.Points, want.Points)
						}
					}
				}
			}
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d chat bubbles differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d chat bubbles, %d line calls and %d pixel words", len(cases), checkedLines, checkedPixels)
}
