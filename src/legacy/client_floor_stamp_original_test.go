package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func TestPackedFloorStampsAgainstGAMEEXE_476AE0(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_FLOOR_STAMPS")
	if path == "" {
		t.Skip("set NOX_ORIGINAL_FLOOR_STAMPS to the replay output from verify-game-exe-indirect-dispatch.py")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Bytes, Sprite            string
		World, Wrap              [2]int
		Current, Previous, Final uint32
		Disabled, Animated       bool
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) != 12 {
		t.Fatalf("want 12 original RGB555 stamps, got %d: %v", len(cases), err)
	}
	sprite, err := hex.DecodeString(cases[0].Sprite)
	if err != nil || len(sprite) < 17 {
		t.Fatalf("invalid original sprite: %v", err)
	}
	previousData := ""
	if datapath.Found() {
		previousData = datapath.Data()
	}
	dir := t.TempDir()
	t.Chdir(dir)
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(previousData) })
	const name = "floor-stamp"
	size := uint32(len(sprite))
	var index bytes.Buffer
	if err := binary.Write(&index, binary.LittleEndian, [9]uint32{0xfaedbcea, size, 1, 0, 0, 0, 0, size, 1}); err != nil {
		t.Fatal(err)
	}
	index.WriteByte(byte(len(name)))
	index.WriteString(name)
	index.WriteByte(4) // RGB555 run-length image.
	if err := binary.Write(&index, binary.LittleEndian, [2]uint32{size, size}); err != nil {
		t.Fatal(err)
	}
	for file, data := range map[string][]byte{"video.bag": sprite, "video.idx": index.Bytes()} {
		if err := os.WriteFile(file, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	handles.Init()
	t.Cleanup(handles.Release)
	bag := noxrender.NewRender(slog.Default(), nil).GetBag()
	t.Cleanup(bag.Free)
	if err := bag.ReadVideoBag(); err != nil {
		t.Fatal(err)
	}
	img := bag.ImageByIndex(0).C()
	if img == nil {
		t.Fatal("synthetic floor sprite is missing from the archive")
	}
	priorCache, priorStart, priorEnd := floorCache, floorBufferStart_973CA0, floorBufferEnd_973CD0
	priorWords, priorDisplay := legacyWords, *clientDisplayStorageNative
	priorPass := FloorStampPass_5ACD44()
	t.Cleanup(func() {
		floorCache, floorBufferStart_973CA0, floorBufferEnd_973CD0 = priorCache, priorStart, priorEnd
		legacyWords, *clientDisplayStorageNative = priorWords, priorDisplay
		legacyAddressableWords.floorStampPass_5ACD44 = priorPass
	})
	const width, height, stride = 12, 10, 32
	SetFloorBufferWorldX_973CB8(100)
	SetFloorBufferWorldY_973CBC(200)
	clientDisplayStorageNative.floorBufferPixelWidth_973CA4 = width
	clientDisplayStorageNative.floorBufferPixelHeight_973CAC = height
	clientDisplayStorageNative.floorBufferByteStride_973CA8 = stride
	for i, tc := range cases {
		want, err := hex.DecodeString(tc.Bytes)
		if err != nil || len(want) != height*stride || tc.Sprite != cases[0].Sprite {
			t.Fatalf("case %d has invalid pixels or an inconsistent sprite: %v", i, err)
		}
		buffer := bytes.Repeat([]byte{0x41}, len(want))
		start := unsafe.Pointer(&buffer[0])
		SetFloorBufferStart_973CA0(start)
		SetFloorBufferEnd_973CD0(unsafe.Add(start, len(buffer)))
		SetFloorBufferWrapX_973CC8(tc.Wrap[0])
		SetFloorBufferWrapY_973CCC(tc.Wrap[1])
		floorCache.active, floorCache.bag = true, bag
		legacyAddressableWords.floorStampPass_5ACD44 = tc.Current
		static := staticDrawRecord{image: img}
		frames := [...]noxrender.ImageHandle{nil, img}
		animated := randomDrawRecord{images: &frames[0], count: 2}
		drawable := client.Drawable{
			WorldPosition: image.Pt(tc.World[0], tc.World[1]), ImageAnchorAndBoundsFlag: 2 | 3<<8,
			Elevation: 1, SpriteZOffset: 1, FloorStampPass: tc.Previous,
			DrawFuncPtr: clientDrawParserIDs.static, DrawData: unsafe.Pointer(&static),
		}
		if tc.Disabled {
			drawable.ObjClass = object.ClassReadable
		}
		if tc.Animated {
			drawable.DrawFuncPtr = clientDrawParserIDs.animate
			drawable.DrawData = unsafe.Pointer(&animated)
			drawable.AnimationFrame = 1
		}
		StampDrawableIntoFloor_476AE0(nil, &drawable)
		if drawable.FloorStampPass != tc.Final || !bytes.Equal(buffer, want) {
			t.Errorf("case %d: pass = %d, want %d, same pixels = %t", i, drawable.FloorStampPass, tc.Final, bytes.Equal(buffer, want))
		}
	}
	t.Logf("matched %d original RGB555 floor stamp buffers and pass values", len(cases))
}
