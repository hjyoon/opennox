package noxrender

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/things"
)

func TestAuxPCXEmptyRunBeforeSplitRun(t *testing.T) {
	data := make([]byte, auxPCXHeaderSize)
	copy(data, []byte{10, 5, 1, 8})
	binary.LittleEndian.PutUint16(data[8:], 1)
	binary.LittleEndian.PutUint16(data[10:], 1)
	data[65] = 3
	binary.LittleEndian.PutUint16(data[66:], 2)
	// GAME.EXE consumes the color of the empty run, then carries the
	// next run across the RGB planes and into the second row.
	data = append(data, 0xC0, 0xA5, 0xC8, 0x11, 0x22, 0x33, 0x44, 0x55)

	got, err := decodeAuxPCX_4C57C0(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{
		0x11, 0x11, 0x11, 0xFF, 0x11, 0x11, 0x11, 0xFF,
		0x11, 0x22, 0x44, 0xFF, 0x11, 0x33, 0x55, 0xFF,
	}
	if got.Bounds() != image.Rect(0, 0, 2, 2) || !bytes.Equal(got.Pix, want) {
		t.Fatalf("auxiliary PCX returned %v pixels % x, want bounds (0,0)-(2,2) and % x", got.Bounds(), got.Pix, want)
	}
}

func TestAuxPCXPaletteAndImageLifetime(t *testing.T) {
	const width, height = 4, 3
	data := make([]byte, auxPCXHeaderSize)
	copy(data, []byte{10, 5, 1, 8})
	binary.LittleEndian.PutUint16(data[8:], width-1)
	binary.LittleEndian.PutUint16(data[10:], height-1)
	data[65] = 1
	binary.LittleEndian.PutUint16(data[66:], width)
	data = append(data,
		0, 0, 0, 0,
		0, 1, 2, 0,
		0, 0, 0, 0,
		0x0C,
	)
	palette := make([]byte, auxPCXPaletteSize)
	copy(palette, []byte{255, 0, 255, 248, 0, 0, 0, 248, 0})
	data = append(data, palette...)

	root := t.TempDir()
	group := filepath.Join(root, "sprites")
	if err := os.Mkdir(group, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(group, "Flag.PCX"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	render := NewRender(nil, nil)
	t.Cleanup(render.Part.Free)
	bag := render.GetBag()
	t.Cleanup(bag.Free)
	bag.auxCatalog = readAuxImageCatalog_47A270(root)
	bag.auxCatalogLoaded = true
	indexZero := &Image{}
	bag.byIndex = []*Image{indexZero}

	// GAME.EXE 0047A960 changes directories. Neither a read error nor
	// a failed floor conversion may publish an image or strand the caller.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(group, "Flag.PCX")
	for _, tc := range []struct {
		data []byte
		typ  byte
	}{{data[:9], auxColorSprite}, {data, auxFloorTexture}} {
		if err := os.WriteFile(path, tc.data, 0600); err != nil {
			t.Fatal(err)
		}
		if got := bag.LoadExternalImage(tc.typ, "Flag.PCX"); got != nil || len(bag.auxCatalog) != 1 || bag.auxCatalog[0].image != nil {
			t.Fatal("failed PCX was cached")
		}
		if dir, err := os.Getwd(); err != nil || dir != cwd {
			t.Fatalf("working directory after failed PCX = %q, %v", dir, err)
		}
	}
	sprite := bag.ImageRef(-1, auxColorSprite, "flag.pcx")
	if sprite == nil || sprite.Type() != auxColorSprite|auxImageTypeFlag {
		t.Fatal("indexed PCX did not produce an auxiliary sprite")
	}
	if bag.LoadExternalImage(auxAlphaSprite, "FLAG.PCX") != sprite {
		t.Fatal("repeated lookup should share the original sprite")
	}
	var reference things.ImageRef
	if err := json.Unmarshal([]byte(`{"ind":3,"name":"flag.pcx\u0000note"}`), &reference); err != nil {
		t.Fatal(err)
	}
	if got := bag.ThingsImageRef(&reference); got != sprite {
		t.Fatal("external image reference did not resolve the cached PCX")
	}
	if got := bag.ThingsImageRef(&things.ImageRef{}); got != indexZero {
		t.Fatal("bag index zero did not resolve its indexed image")
	}
	frame := noximage.NewImage16(image.Rect(0, 0, width, height))
	render.SetData(newRenderData(width, height))
	render.SetPixBuffer(frame)
	render.DrawImage16(sprite, image.Point{})
	want := []uint16{0, uint16(noxcolor.RGB555Color(248, 0, 0)), uint16(noxcolor.RGB555Color(0, 248, 0)), 0}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var color uint16
			if y == 1 {
				color = want[x]
			}
			if got := frame.Pix[y*frame.Stride+x]; got != color {
				t.Fatalf("pixel (%d,%d) has %04x, want %04x", x, y, got, color)
			}
		}
	}
	bag.Free()
	if sprite.cdata != nil || len(bag.auxCatalog) != 0 {
		t.Fatal("sprite data survived catalogue release")
	}
}
