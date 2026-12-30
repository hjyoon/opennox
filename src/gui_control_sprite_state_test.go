//go:build !server

package opennox

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func writeTestIndexedSpritePCX(t *testing.T, path string, rgb [3]byte) {
	t.Helper()
	const palette = 128 + 4*4
	pcx := make([]byte, palette+1+768)
	copy(pcx, []byte{10, 5, 1, 8})
	binary.LittleEndian.PutUint16(pcx[8:], 3)
	binary.LittleEndian.PutUint16(pcx[10:], 3)
	pcx[65] = 1
	binary.LittleEndian.PutUint16(pcx[66:], 4)
	for i := 129; i < palette; i++ {
		pcx[i] = 1
	}
	pcx[palette] = 0x0c
	copy(pcx[palette+4:], rgb[:])
	if err := os.WriteFile(path, pcx, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestImageControlsConsumeOriginalSpriteState(t *testing.T) {
	type drawResult struct {
		EndClipFlag   int32
		Pending       [2]uint32
		Dirty         int
		Bottom        int
		Bounds        [4]int32
		LastPositions [2][2]uint16
		Pixels        [16]uint16
	}
	type drawCase struct {
		Kind                    string
		Sprites, Crop           int
		Clip, Record, StartClip bool
		Origin                  [2]int
		ImageOffset             [2]int
		Disabled, Highlight     bool
		MoveOverlay             bool
		RawClip                 int32
		Percent                 int
		ClipSavedBefore         bool
		FinalClip               [4]int
		FinalPrimitiveClip      [4]int
		drawResult
	}
	const red, green = 0x7c00, 0x03e0
	expectedBackground := [16]uint16{0, red, red, 0, 0, red, red, 0}
	expectedOverlay := [16]uint16{0, green, green, green, green, green, green, green, green, green, green, green, green, green, green, green}
	cases := []drawCase{
		{Kind: "button", Sprites: 1, Crop: 1, Clip: true, Record: true, StartClip: true, Origin: [2]int{7, 8},
			drawResult: drawResult{EndClipFlag: 1, Dirty: 1, Bottom: 10, Bounds: [4]int32{7, 8, 4, 3}, LastPositions: [2][2]uint16{{7, 8}, {}}, Pixels: expectedBackground}},
		{Kind: "checkbox", Sprites: 3, Crop: 1, Clip: true, Record: true, StartClip: true, Origin: [2]int{11, 9},
			drawResult: drawResult{EndClipFlag: 1, Dirty: 1, Bottom: 11, Bounds: [4]int32{11, 9, 4, 4}, LastPositions: [2][2]uint16{{11, 9}, {11, 9}}, Pixels: expectedOverlay}},
		{Kind: "radio", Sprites: 1, Crop: 1, Clip: true, Record: true, StartClip: true, Origin: [2]int{7, 8},
			drawResult: drawResult{EndClipFlag: 1, Dirty: 1, Bottom: 10, Bounds: [4]int32{7, 8, 4, 3}, LastPositions: [2][2]uint16{{7, 8}, {}}, Pixels: expectedBackground}},
		{Kind: "label", Sprites: 3, Crop: 1, Clip: true, Record: true, StartClip: true, Origin: [2]int{9, 9}, ImageOffset: [2]int{2, 1}, MoveOverlay: true,
			drawResult: drawResult{EndClipFlag: 1, Dirty: 1, Bottom: 11, Bounds: [4]int32{11, 10, 4, 4}, LastPositions: [2][2]uint16{{9, 9}, {11, 10}},
				Pixels: [16]uint16{0, red, red, 0, 0, red, red, green, 0, 0, green, green, 0, 0, green, green}}},
		{Kind: "entry", Sprites: 1, Crop: 1, Clip: true, Record: true, StartClip: true, Origin: [2]int{7, 8}, ImageOffset: [2]int{2, 1},
			drawResult: drawResult{EndClipFlag: 1, Dirty: 1, Bottom: 10, Bounds: [4]int32{7, 8, 4, 3}, LastPositions: [2][2]uint16{{7, 8}, {}}, Pixels: expectedBackground}},
		{Kind: "window", Crop: 1, Clip: true, Record: true, StartClip: true, Origin: [2]int{9, 9}, ImageOffset: [2]int{2, 1},
			drawResult: drawResult{EndClipFlag: 1}},
		{Kind: "list", Sprites: 1, Crop: 1, Clip: true, Record: true, StartClip: true, RawClip: 3, Origin: [2]int{7, 8},
			FinalClip: [4]int{7, 8, 22, 21}, FinalPrimitiveClip: [4]int{7, 8, 21, 20},
			drawResult: drawResult{EndClipFlag: 3, Dirty: 1, Bottom: 10, Bounds: [4]int32{7, 8, 4, 3}, LastPositions: [2][2]uint16{{7, 8}, {}}, Pixels: expectedBackground}},
		{Kind: "progress", Sprites: 1, Crop: 1, Clip: true, Record: true, StartClip: true, RawClip: 3, Percent: 20,
			Origin: [2]int{7, 8}, ClipSavedBefore: true, FinalClip: [4]int{2, 1, 26, 25}, FinalPrimitiveClip: [4]int{2, 1, 25, 24},
			drawResult: drawResult{EndClipFlag: 2, Dirty: 1, Bottom: 10, Bounds: [4]int32{7, 8, 4, 3}, LastPositions: [2][2]uint16{{7, 8}, {}}, Pixels: expectedBackground}},
	}
	if path := os.Getenv("NOX_ORIGINAL_WIDGET_SPRITE_STATE"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		cases = nil
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE widget sprite state fixture")
		}
	}

	fixtureDir := t.TempDir()
	oldData := datapath.Data()
	datapath.SetData(fixtureDir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	auxDir := filepath.Join(fixtureDir, "auxdir")
	if err := os.Mkdir(auxDir, 0700); err != nil {
		t.Fatal(err)
	}
	names := [...]string{"widget-bg.pcx", "widget-overlay.pcx"}
	for i, rgb := range [][3]byte{{248, 0, 0}, {0, 248, 0}} {
		writeTestIndexedSpritePCX(t, filepath.Join(auxDir, names[i]), rgb)
	}
	handles.InitHigh()
	t.Cleanup(handles.Release)
	server := NewServer(nil, nil, strman.New())
	t.Cleanup(server.Close)
	client, err := NewClient(nil, nil, server)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	t.Cleanup(client.GUI.DestroyAll)
	t.Cleanup(client.r.Bag.Free)

	const renderBase = 0x973f18
	const fixedParametersOffset = 0x973f90 - renderBase
	spriteState := memmap.Slice(renderBase, 0)[:0x80]
	savedClip := memmap.Slice(0x5d4594, 0x713218-0x5d4594)[:0x2c]
	previousSpriteState, previousSavedClip := slices.Clone(spriteState), slices.Clone(savedClip)
	previousPendingClip := legacy.HorizontalSpriteClipPending_973F30()
	previousClient := noxClient
	var previousRenderData *noxrender.RenderData
	if noxClient != nil && noxClient.r != nil {
		previousRenderData = noxClient.r.Data()
	}
	noxClient = client
	data, free := noxrender.NewRenderDataHigh()
	t.Cleanup(free)
	client.r.SetData(data)
	legacy.SetCurrentRenderData_973FA8(data)
	t.Cleanup(func() {
		noxClient = previousClient
		legacy.SetCurrentRenderData_973FA8(previousRenderData)
		legacy.SetRenderClipSnapshotActive_713228(0)
		legacy.SetHorizontalSpriteClipPending_973F30(int(previousPendingClip))
		copy(savedClip, previousSavedClip)
		copy(spriteState, previousSpriteState)
	})
	frame := noximage.NewImage16(image.Rect(0, 0, 32, 32))
	client.r.SetPixBuffer(frame)
	initialPrimitiveClip := image.Rect(0, 0, 31, 31)
	toClipRect := func(values [4]int, fallback image.Rectangle) image.Rectangle {
		if values == [4]int{} {
			return fallback
		}
		return image.Rect(values[0], values[1], values[2], values[3])
	}
	data.SetRenderBounds(frame.Rect)
	var images [2]*noxrender.Image
	for i, name := range names {
		images[i] = client.r.Bag.LoadExternalImage(3, name)
		if images[i] == nil {
			t.Fatalf("could not load test sprite %q", name)
		}
	}
	const flags = gui.StatusImage | gui.StatusEnabled
	drawTemplate := gui.WindowData{TextColorVal: noxcolor.Transparent32RGBA5551, EnColorVal: noxcolor.Transparent32RGBA5551}
	radio := client.GUI.NewWindowRaw(nil, flags, 7, 8, 15, 13, gui.RadioButtonProcPre)
	radio.CopyDrawData(&drawTemplate)
	gui.RadioButtonInit(radio)
	buttonDraw, checkboxDraw := drawTemplate, drawTemplate
	labelDraw, entryDraw, listDraw, sliderDraw, progressDraw := drawTemplate, drawTemplate, drawTemplate, drawTemplate, drawTemplate
	labelDraw.Style = gui.StyleStaticText
	entryDraw.Style = gui.StyleEntryField
	listDraw.Style = gui.StyleScrollListBox
	sliderDraw.Style = gui.StyleHorizSlider
	progressDraw.Style = gui.StyleProgressBar
	window := client.GUI.NewWindowRaw(nil, flags, 7, 8, 15, 13, nil)
	window.CopyDrawData(&drawTemplate)
	window.SetDraw(nil)
	windows := map[string]*gui.Window{
		"button":   gui.NewButtonRaw(client.GUI, nil, flags, 7, 8, 15, 13, &buttonDraw),
		"checkbox": gui.NewCheckBoxRaw(client.GUI, nil, flags, 7, 8, 15, 13, &checkboxDraw),
		"radio":    radio,
		"label":    client.GUI.NewStaticTextRaw(nil, flags, 7, 8, 15, 13, &labelDraw, &gui.StaticTextData{}),
		"entry":    gui.NewEntryFieldRaw(client.GUI, nil, flags, 7, 8, 15, 13, &entryDraw, &gui.EntryFieldData{}),
		"list":     gui.NewScrollListBoxRaw(client.GUI, nil, flags, 7, 8, 15, 13, &listDraw, &gui.ScrollListBoxData{}),
		"slider":   gui.NewSliderRaw(client.GUI, nil, flags, 7, 8, 15, 13, &sliderDraw, &gui.SliderData{Max: 100}),
		"window":   window,
		"progress": gui.NewProgressBarRaw(client.GUI, nil, flags, 7, 8, 15, 13, &progressDraw),
	}
	var boundsOffsets = [4]uintptr{
		legacy.DrawnImageXOffset_973F74, legacy.DrawnImageYOffset_973F6C,
		legacy.DrawnImageWidthOffset_973F70, legacy.DrawnImageHeightOffset_973F64,
	}
	differences := 0
	for _, tc := range cases {
		win := windows[tc.Kind]
		if win == nil {
			t.Fatalf("unknown GAME.EXE widget %q", tc.Kind)
		}
		clear(frame.Pix)
		legacy.SetRenderClipSnapshotActive_713228(0)
		if tc.ClipSavedBefore {
			data.SetClipFlag(2)
			data.SetImageClipBounds(image.Rect(2, 1, 26, 25))
			data.SetPrimitiveClipBounds(image.Rect(2, 1, 25, 24))
			legacy.SaveRenderClip_49F7F0()
		}
		data.SetImageClipBounds(frame.Rect)
		data.SetPrimitiveClipBounds(initialPrimitiveClip)
		data.SetClip(tc.StartClip)
		if tc.RawClip != 0 {
			data.SetClipFlag(tc.RawClip)
		}
		legacy.SetHorizontalSpriteClipPending_973F30(bool2int(tc.Clip))
		*memmap.PtrInt32(renderBase, legacy.SpriteClipLeftOffset_973F4C) = int32(tc.Origin[0] + 1)
		*memmap.PtrInt32(renderBase, legacy.SpriteClipRightOffset_973F24) = int32(tc.Origin[0] + 3)
		*memmap.PtrUint32(renderBase, legacy.RecordImagePositionOffset_973F5C) = uint32(bool2int(tc.Record))
		*memmap.PtrUint32(renderBase, fixedParametersOffset) = 1
		for _, off := range boundsOffsets {
			*memmap.PtrInt32(renderBase, off) = 0
		}
		client.GUI.ViewportMarginsDirty_973F78 = 0
		client.r.ResetCroppedSpriteBottom_973F48()
		client.r.SetSpriteBottomCrop_47D370(tc.Crop)
		win.SetOffs(image.Pt(7, 8))
		win.Flags |= gui.StatusEnabled
		if tc.Disabled {
			win.Flags &^= gui.StatusEnabled
		}
		draw := win.DrawData()
		draw.SetStateFlags(2, tc.Highlight)
		draw.ImgPtVal = image.Pt(tc.ImageOffset[0], tc.ImageOffset[1])
		slots := [...]*noxrender.ImageHandle{&draw.BgImageHnd, &draw.EnImageHnd}
		for i, slot := range slots {
			images[i].LastDrawnX, images[i].LastDrawnY = 0, 0
			*slot = nil
			if tc.Sprites&(1<<i) != 0 {
				*slot = images[i].C()
			}
		}
		draw.HlImageHnd, draw.DisImageHnd = draw.EnImageHnd, draw.EnImageHnd
		if tc.Kind == "progress" {
			// Progress bars accept their displayed percent through WND message 0x4020.
			win.DispatchWindowMessage(gui.AsWindowEvent(0x4020, uintptr(tc.Percent), 0))
		}
		if tc.MoveOverlay {
			client.GUI.SetSpriteDrawer(func(img *noxrender.Image, pos image.Point) {
				client.r.DrawImageAt(img, pos)
				if img == images[0] {
					win.SetOffs(image.Pt(17, 18))
					draw.ImgPtVal = draw.ImgPtVal.Add(image.Pt(2, 1))
				}
			})
		}
		win.Draw()
		if tc.MoveOverlay {
			client.GUI.SetSpriteDrawer(client.r.DrawImageAt)
		}
		got := drawResult{
			EndClipFlag: data.ClipFlag(),
			Pending:     [2]uint32{uint32(legacy.HorizontalSpriteClipPending_973F30()), memmap.Uint32(renderBase, fixedParametersOffset)},
			Dirty:       client.GUI.ViewportMarginsDirty_973F78,
			Bottom:      client.r.CroppedSpriteBottom_973F48(),
		}
		for i, off := range boundsOffsets {
			got.Bounds[i] = memmap.Int32(renderBase, off)
		}
		for i, img := range images {
			got.LastPositions[i] = [2]uint16{img.LastDrawnX, img.LastDrawnY}
		}
		for y := range 4 {
			start := frame.PixOffset(tc.Origin[0], tc.Origin[1]+y)
			copy(got.Pixels[4*y:4*y+4], frame.Pix[start:start+4])
		}
		wantClip := toClipRect(tc.FinalClip, frame.Rect)
		wantPrimitiveClip := toClipRect(tc.FinalPrimitiveClip, initialPrimitiveClip)
		if got != tc.drawResult || data.ImageClipBounds() != wantClip || data.PrimitiveClipBounds() != wantPrimitiveClip {
			differences++
			if differences <= 5 {
				t.Logf("%s sprites=%d crop=%d clip=%t record=%t disabled=%t highlighted=%t moved=%t: got %+v, GAME.EXE %+v",
					tc.Kind, tc.Sprites, tc.Crop, tc.Clip, tc.Record, tc.Disabled, tc.Highlight, tc.MoveOverlay, got, tc.drawResult)
				t.Logf("clip bounds %v %v, GAME.EXE %v %v", data.ImageClipBounds(), data.PrimitiveClipBounds(), wantClip, wantPrimitiveClip)
			}
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d widget sprite states differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d widget sprite states", len(cases))
}
