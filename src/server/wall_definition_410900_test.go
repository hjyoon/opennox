package server

import (
	"encoding/binary"
	"image"
	"io"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func wallArchiveTestRecord(t *testing.T, end uint32) *binfile.MemFile {
	t.Helper()
	const start = 3
	data := make([]byte, start+4)
	string8 := func(text string) {
		data = append(data, byte(len(text)))
		data = append(data, text...)
	}
	count := func(value byte) {
		for len(data)%8 != 0 {
			data = append(data, 0xff)
		}
		data = append(data, value, 0x12, 0xab, 0x09, 0xfa, 0x45, 0xbe, 0x77)
	}
	string8("TestWall")
	data = binary.LittleEndian.AppendUint32(data, 1)
	data = binary.LittleEndian.AppendUint32(data, 0x12340020)
	data = binary.LittleEndian.AppendUint32(data, 0x56780050)
	data = append(data, 0x9a, 56)
	count(1)
	string8("Fragment")
	string8("Open")
	string8("Close")
	string8("Break")
	data = append(data, 3)
	for direction := WallDirUp; direction <= WallDirLeftHalfArrowUp; direction++ {
		if direction != WallDirDown {
			count(0)
			continue
		}
		count(1)
		for spriteVariant := range 4 {
			data = binary.LittleEndian.AppendUint32(data, 0xfffffff9)
			data = binary.LittleEndian.AppendUint32(data, uint32(20+spriteVariant))
			if spriteVariant == 2 {
				data = binary.LittleEndian.AppendUint32(data, 0xffffffff)
				data = append(data, 4)
				string8("wall.pcx\x00ignored")
			} else {
				data = binary.LittleEndian.AppendUint32(data, uint32(100+spriteVariant))
			}
		}
	}
	data = binary.LittleEndian.AppendUint32(data, end)
	data = append(data, "next"...)
	owned, _ := alloc.CloneSlice(data)
	file := binfile.NewMemFile(unsafe.Pointer(&owned[0]), len(owned))
	t.Cleanup(file.Free)
	_, _ = file.Seek(start, io.SeekStart)
	return file
}

func TestWallArchiveAlignedCountsAndReload(t *testing.T) {
	walls := new(serverWalls)
	const endMarker = 0x454e4420
	file := wallArchiveTestRecord(t, endMarker)
	if err := walls.ReadWall(file); err != nil {
		t.Fatal(err)
	}
	definition := walls.DefByInd(0)
	if len(walls.Defs()) != 1 || definition.Name() != "TestWall" ||
		definition.Material != 32 || definition.ReservedMaterialWord != 80 ||
		definition.Health != 56 || definition.BrickCount != 1 || definition.BrickObject(0) != "Fragment" ||
		definition.OpenSound() != "Open" || definition.CloseSound() != "Close" || definition.BreakSound() != "Break" ||
		definition.VariationPeriod != 3 {
		t.Fatal("wall metadata differs from the source record")
	}
	if got := string(file.Data()); got != "next" {
		t.Fatalf("server reader left %q after WALL", got)
	}
	var handles [4]byte
	imagesRead := 0
	resolver := func(index int, kind byte, name string) unsafe.Pointer {
		if imagesRead >= len(handles) {
			t.Fatal("client read beyond the four sprite variants")
		}
		variant := imagesRead
		imagesRead++
		if variant == 2 {
			if index != -1 || kind != 4 || name != "wall.pcx" {
				t.Fatalf("named image = (%d, %d, %q)", index, kind, name)
			}
		} else if index != 100+variant || kind != 0 || name != "" {
			t.Fatalf("bag image = (%d, %d, %q)", index, kind, name)
		}
		return unsafe.Pointer(&handles[variant])
	}
	clientFile := wallArchiveTestRecord(t, endMarker)
	if err := walls.ReadWallSprites_46A010(clientFile, resolver); err != nil {
		t.Fatal(err)
	}
	if imagesRead != 4 || string(clientFile.Data()) != "next" {
		t.Fatalf("client read %d images, remainder %q", imagesRead, clientFile.Data())
	}
	for variant := range handles {
		if definition.Variations(int(WallDirDown), variant) != 1 ||
			definition.DrawOffset(int(WallDirDown), 0, variant) != image.Pt(-7, 20+variant) ||
			definition.Sprite(int(WallDirDown), 0, variant) != unsafe.Pointer(&handles[variant]) {
			t.Fatalf("incorrect wall sprite variant %d", variant)
		}
	}

	previous := *definition
	bad := wallArchiveTestRecord(t, 0)
	dropImages := func(int, byte, string) unsafe.Pointer { return nil }
	if err := walls.ReadWallSprites_46A010(bad, dropImages); err == nil {
		t.Fatal("accepted a missing WALL terminator")
	}
	if *definition != previous {
		t.Fatal("failed reload modified the live wall record")
	}
}
