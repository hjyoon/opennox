package noxrender

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
)

func TestUnavailableImageHasNoPixels_42FB5A(t *testing.T) {
	for _, imageType := range []int{7, 0x87} {
		sprite := NewRawImage(imageType, []byte{1, 2, 3})
		if pixels := sprite.Pixdata(); pixels != nil {
			t.Errorf("image type %#x returned pixels %v", imageType, pixels)
		}
	}
}

func TestSpriteOverridesReuseVideoBag(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	previous := datapath.Data()
	if !datapath.Found() {
		previous = ""
	}
	t.Cleanup(func() { datapath.SetData(previous) })
	datapath.SetData(dir)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	// Two records share the same offset because the first is empty.
	var index bytes.Buffer
	check(binary.Write(&index, binary.LittleEndian, [9]uint32{0xfaedbcea, 17, 1, 0, 0, 0, 0, 17, 2}))
	for i, name := range []string{"empty.pcx", "test.pcx"} {
		index.WriteByte(byte(len(name)))
		index.WriteString(name)
		index.WriteByte(3)
		size := uint32(i * 17)
		check(binary.Write(&index, binary.LittleEndian, [2]uint32{size, size}))
	}
	check(os.WriteFile("video.idx", index.Bytes(), 0600))
	var pixels bytes.Buffer
	check(binary.Write(&pixels, binary.LittleEndian, [4]uint32{1, 1, 8, 9}))
	pixels.WriteByte(0)
	check(os.WriteFile("video.bag", pixels.Bytes(), 0600))

	encode := func(target color.NRGBA) []byte {
		t.Helper()
		img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
		img.SetNRGBA(0, 0, target)
		var data bytes.Buffer
		check(png.Encode(&data, img))
		return data.Bytes()
	}
	loose, zipped := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	check(os.Mkdir("images", 0700))
	path := filepath.Join("images", "test.png")
	check(os.WriteFile(path, encode(loose), 0600))
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	w, err := z.Create("test.png")
	check(err)
	_, err = w.Write(encode(zipped))
	check(err)
	check(z.Close())
	check(os.WriteFile("video.bag.zip", archive.Bytes(), 0600))

	var sprites RenderSprites
	sprites.init(slog.Default())
	t.Cleanup(sprites.Free)
	check(sprites.ReadVideoBag())
	record, err := sprites.bagImageByOffset(0, 0)
	check(err)
	if record != sprites.byIndex[1].bag {
		t.Fatal("offset did not resolve to the last matching primary record")
	}
	for _, want := range []color.NRGBA{loose, zipped} {
		got, err := sprites.ImageByBagSection(0, 0)
		check(err)
		if got == nil || color.NRGBAModel.Convert(got.At(0, 0)) != want || got.Point != image.Pt(8, 9) {
			t.Fatalf("override = %v, want color %v with the stock origin", got, want)
		}
		if want == loose {
			check(os.Remove(path))
		}
	}
	primary := sprites.bag
	sprites.Free()
	check(os.Remove("video.bag.zip"))
	got, err := sprites.ImageByBagSection(0, 0)
	check(err)
	if got != nil || sprites.bag == nil || sprites.bag == primary {
		t.Fatal("override lookup after release did not reopen the current archive")
	}
}
