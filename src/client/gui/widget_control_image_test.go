package gui

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func loadControlImageTestSprites(t *testing.T, render *noxrender.NoxRender) [5]*noxrender.Image {
	t.Helper()
	t.Cleanup(render.Bag.Free)
	if err := os.Mkdir(datapath.Data("auxdir"), 0700); err != nil {
		t.Fatal(err)
	}
	var names [5]string
	for i := range names {
		// Each sprite has a different width so the draw callback can identify it.
		width, height := i+2, 3
		stride := (width + 1) &^ 1
		palette := 128 + stride*height
		pcx := make([]byte, palette+1+768)
		copy(pcx, []byte{10, 5, 1, 8})
		binary.LittleEndian.PutUint16(pcx[8:], uint16(width-1))
		binary.LittleEndian.PutUint16(pcx[10:], uint16(height-1))
		pcx[65] = 1
		binary.LittleEndian.PutUint16(pcx[66:], uint16(stride))
		for j := 128; j < palette; j++ {
			pcx[j] = 1
		}
		pcx[128] = 0
		pcx[palette] = 0x0c
		copy(pcx[palette+4:], []byte{byte(48 + i*40), byte(200 - i*40), 120})
		names[i] = fmt.Sprintf("control-%d.pcx", i+1)
		if err := os.WriteFile(datapath.Data("auxdir", names[i]), pcx, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var images [5]*noxrender.Image
	for i, name := range names {
		images[i] = render.Bag.LoadExternalImage(3, name)
		if images[i] == nil {
			t.Fatalf("could not load test sprite %q", name)
		}
	}
	return images
}

func TestImageControlDrawingAgainstGameEXE(t *testing.T) {
	type captionDraw struct {
		Origin, Size [2]int
		Smooth       bool
	}
	type drawCase struct {
		Kind                            string
		Enabled, Shared, Mutate, Center bool
		Smooth, StartSmooth, EndSmooth  bool
		State, Color, EndColor          uint32
		Missing                         uint8
		Size                            [2]int
		Text                            string
		Sprites                         [][3]int
		Caption                         *captionDraw
	}
	size := [2]int{41, 21}
	cases := []drawCase{
		{Kind: "button", Enabled: true, Mutate: true, Size: size, Sprites: [][3]int{{1, 35, 48}, {2, 25, 52}},
			Text: "Nox", Color: 0x7fff7fff, EndColor: 0x7fff7fff, Caption: &captionDraw{Origin: [2]int{43, 48}, Size: [2]int{41, 0}}},
		{Kind: "checkbox", Enabled: true, Mutate: true, Size: size, Sprites: [][3]int{{1, 39, 53}, {5, 29, 57}},
			Text: "Nox", Color: 0x7fff7fff, EndColor: 0x7fff7fff, Caption: &captionDraw{Origin: [2]int{52, 48}, Size: [2]int{41, 0}}},
		{Kind: "radio", Enabled: true, Mutate: true, Size: size, Sprites: [][3]int{{1, 41, 35}, {5, 27, 55}},
			Text: "Nox", Color: 0x80007fff, EndColor: 0x80007fff, Caption: &captionDraw{Origin: [2]int{60, 48}, Size: [2]int{41, 0}}},
	}
	if path := os.Getenv("NOX_ORIGINAL_IMAGE_CONTROL"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		cases = nil
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE image control fixture")
		}
	}
	render := listBoxTestRender(t)
	images := loadControlImageTestSprites(t, render)
	g := New(render)
	defer func() { g.DestroyAll(); g.alloc.Free() }()
	parent := g.NewWindowRaw(nil, StatusEnabled, 19, 23, 100, 100, nil)
	win := g.NewWindowRaw(parent, StatusEnabled, 13, 18, size[0], size[1], nil)
	radio := RadioButtonData{}
	win.WidgetData = radio.CWidgetData()
	pixels := noximage.NewImage16(render.Data().RenderBounds())
	reference := noximage.NewImage16(render.Data().RenderBounds())
	face := render.Fonts.DefaultFont()
	probeGlyph := &noxfont.Bitmap{Rect: image.Rect(0, 0, 5, 5), Stride: 1, Pix: []byte{0, 0, 0x20, 0, 0}}
	probeFace := &noxfont.Font{Ranges: []noxfont.Range{{StartChar: 'A', EndChar: 'A', Glyphs: []*noxfont.Bitmap{probeGlyph}}}}
	drawSmoothingProbe := func() {
		render.Data().SetTextColorPacked(0x7fff7fff)
		render.DrawString(probeFace, "A", image.Pt(5, 110))
	}
	render.SetPixBuffer(pixels)
	render.SetTextSmooting(false)
	drawSmoothingProbe()
	render.SetPixBuffer(reference)
	render.SetTextSmooting(true)
	drawSmoothingProbe()
	if slices.Equal(pixels.Pix, reference.Pix) {
		t.Fatal("the smoothing probe must draw different pixels for each smoothing state")
	}
	procs := map[string]WindowDrawFunc{
		"button":   drawButtonWithImage_4A8380,
		"checkbox": drawCheckboxImage_4A9050,
		"radio":    drawRadioButtonWithImage_4A8A20,
	}
	spriteDifferences, pixelDifferences, colorDifferences := 0, 0, 0
	for _, tc := range cases {
		proc := procs[tc.Kind]
		if proc == nil {
			t.Fatalf("unknown GAME.EXE image control %q", tc.Kind)
		}
		parent.SetPos(image.Pt(19, 23))
		win.Flags = StatusImage
		if tc.Enabled {
			win.Flags |= StatusEnabled
		}
		if tc.Smooth {
			win.Flags |= StatusSmoothText
		}
		radio.CenterLabel = 0
		if tc.Center {
			radio.CenterLabel = 1
		}
		win.SetSize(image.Pt(tc.Size[0], tc.Size[1]))
		win.DrawData().SetImagePoint(image.Pt(3, 7))
		separateDraw := WindowData{Window: win, ImgPtVal: image.Pt(9, -6)}
		draw := &separateDraw
		if tc.Shared {
			draw = win.DrawData()
		}
		draw.Window = win
		draw.StateFlags = tc.State
		draw.SetText(tc.Text)
		draw.TextColorVal = tc.Color
		slots := [...]*noxrender.ImageHandle{&draw.BgImageHnd, &draw.EnImageHnd, &draw.HlImageHnd, &draw.DisImageHnd, &draw.SelImageHnd}
		for i, slot := range slots {
			*slot = nil
			if tc.Missing&(1<<i) == 0 {
				*slot = images[i].C()
			}
		}
		var got [][3]int
		render.OnImageDrawBounds = func(pos, size image.Point) {
			got = append(got, [3]int{size.X - 1, pos.X, pos.Y})
			if tc.Mutate && len(got) == 1 {
				parent.SetPos(image.Pt(50, 57))
				win.DrawData().SetImagePoint(image.Pt(-7, 11))
				if !tc.Shared {
					draw.SetImagePoint(image.Pt(-5, 14))
				}
				draw.StateFlags |= controlStateSelected
			}
		}
		clear(pixels.Pix)
		render.SetPixBuffer(pixels)
		render.SetTextSmooting(tc.StartSmooth)
		render.Data().SetTextColorPacked(0x02000200)
		if gotResult := proc(win, draw); gotResult != 1 {
			t.Fatalf("%s draw returned %d, want 1", tc.Kind, gotResult)
		}
		if !slices.Equal(got, tc.Sprites) {
			spriteDifferences++
			if spriteDifferences <= 5 {
				t.Logf("%s enabled=%t state=%#x missing=%#x shared=%t mutate=%t: sprites %v, GAME.EXE %v",
					tc.Kind, tc.Enabled, tc.State, tc.Missing, tc.Shared, tc.Mutate, got, tc.Sprites)
			}
		}
		render.OnImageDrawBounds = nil
		if gotColor := render.Data().TextColorPacked(); gotColor != tc.EndColor {
			colorDifferences++
			if colorDifferences <= 5 {
				t.Logf("%s caption color %#x left renderer color %#x, GAME.EXE %#x", tc.Kind, tc.Color, gotColor, tc.EndColor)
			}
		}
		drawSmoothingProbe()
		clear(reference.Pix)
		render.SetPixBuffer(reference)
		for _, call := range tc.Sprites {
			render.DrawImage16(images[call[0]-1], image.Pt(call[1], call[2]))
		}
		if caption := tc.Caption; caption != nil {
			pos := image.Pt(caption.Origin[0], caption.Origin[1])
			bounds := image.Rectangle{Min: pos, Max: pos.Add(image.Pt(caption.Size[0], caption.Size[1]))}
			render.SetTextSmooting(caption.Smooth)
			render.Data().SetTextColorPacked(tc.Color)
			render.DrawStringWrapped(face, tc.Text, bounds)
		}
		render.SetTextSmooting(tc.EndSmooth)
		drawSmoothingProbe()
		if !slices.Equal(pixels.Pix, reference.Pix) {
			pixelDifferences++
			if pixelDifferences <= 5 {
				t.Logf("%s enabled=%t state=%#x text=%q shared=%t mutate=%t: pixels differ", tc.Kind, tc.Enabled, tc.State, tc.Text, tc.Shared, tc.Mutate)
			}
		}
	}
	if spriteDifferences != 0 || pixelDifferences != 0 || colorDifferences != 0 {
		t.Fatalf("of %d image control cases, %d differ in sprite calls, %d in pixels and %d in packed text color",
			len(cases), spriteDifferences, pixelDifferences, colorDifferences)
	}
	t.Logf("matched %d image control draws", len(cases))
}
