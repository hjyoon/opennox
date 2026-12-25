package legacy

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapTaggedWallsUseTheOwningWorldOrigin(t *testing.T) {
	InitBlobData()
	owner := newMapgenTestWallGrid(t)
	active := newMapgenTestWallGrid(t)
	flags, previousOrigin := noxflags.GetGame(), *mapWallGridOrigin_426A70()
	count := mapWindowWalls.countField(nil)
	previousCount := *count
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(flags)
		setMapWallOrigin_426A80(&previousOrigin)
		*count = previousCount
	})
	noxflags.UnsetGame(noxflags.GameMapGeneration)
	SetMapWallOrigin_426A80(4, 8)
	SetMapWallOriginInWorld_426A80(owner, ntype.MapWallGridOrigin{Column: 8, Row: 6})
	ownerWall := owner.Walls.CreateAtGrid(image.Pt(12, 14))
	wrongWall := owner.Walls.CreateAtGrid(image.Pt(16, 12))
	activeWall := active.Walls.CreateAtGrid(image.Pt(16, 12))
	if ownerWall == nil || wrongWall == nil || activeWall == nil {
		t.Fatal("could not place test walls")
	}
	region := ntype.MapRegionCorners{
		North: ntype.Point32{X: 12 * wall.GridStep, Y: 8 * wall.GridStep},
		West:  ntype.Point32{X: 8 * wall.GridStep, Y: 12 * wall.GridStep},
		East:  ntype.Point32{X: 16 * wall.GridStep, Y: 12 * wall.GridStep},
		South: ntype.Point32{X: 12 * wall.GridStep, Y: 16 * wall.GridStep},
	}
	wire := []byte{2, 0, 1, 0, 12, 0, 0, 0, 12, 0, 0, 0}
	stream := &testTaggedWallReadStream{Reader: bytes.NewReader(wire), afterRead: func(int) {}}
	if err := transferMapTaggedWalls(stream, &region, mapWindowWalls, owner); err != nil {
		t.Fatal(err)
	}
	if !ownerWall.WallFlags.Has(wall.FlagWindow) || wrongWall.WallFlags.Has(wall.FlagWindow) || activeWall.WallFlags.Has(wall.FlagWindow) {
		t.Fatal("window coordinates were not rebased using the destination world's source origin")
	}
	if got, want := *mapWallGridOrigin_426A70(), (ntype.MapWallGridOrigin{Column: 4, Row: 8}); got != want {
		t.Errorf("active wall origin = %+v, want %+v", got, want)
	}
}

func TestMapTaggedWallsNativeLegacyRegionAndWireOrder(t *testing.T) {
	InitBlobData()
	srv := newMapgenTestWallGrid(t)
	t.Cleanup(srv.Walls.ClearBreakable)
	savedFlags := noxflags.GetGame()
	noxflags.UnsetGame(noxflags.GameMapGeneration)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(savedFlags)
	})

	for _, offset := range []uintptr{mapWallOriginXOffset_689020, mapWallOriginYOffset_689024, mapBreakableWallNextIDOffset_689574, mapSecretWallNextIDOffset_68957C} {
		field := memmap.PtrUint32(0x5D4594, offset)
		old := *field
		t.Cleanup(func() { *field = old })
	}
	for _, section := range []mapTaggedWallSection{mapWindowWalls, mapBreakableWalls, mapSecretWalls} {
		field := section.countField(nil)
		old := *field
		t.Cleanup(func() { *field = old })
	}
	SetMapWallOrigin_426A80(5, 8)
	*memmap.PtrUint32(0x5D4594, mapBreakableWallNextIDOffset_689574) = 0
	*memmap.PtrUint32(0x5D4594, mapSecretWallNextIDOffset_68957C) = 0
	secretHead := (*unsafe.Pointer)(secretWallNativeHeadCell410550())
	savedHead := *secretHead
	t.Cleanup(func() { *secretHead = savedHead })

	pos := image.Pt(12, 12)
	center := srv.Walls.CreateAtGrid(pos)
	outside := srv.Walls.CreateAtGrid(image.Pt(32, 32))
	if center == nil || outside == nil {
		t.Fatal("create map wall fixtures")
	}
	// The left corner is three cells right of the source map origin.
	region := ntype.MapRegionCorners{
		North: ntype.Point32{X: 12 * 23, Y: 8 * 23},
		West:  ntype.Point32{X: 8 * 23, Y: 12 * 23},
		East:  ntype.Point32{X: 16 * 23, Y: 12 * 23},
		South: ntype.Point32{X: 12 * 23, Y: 16 * 23},
	}
	const openWait = 0x10203040
	encode := func(version uint16, x, y int32) []byte {
		b := binary.LittleEndian.AppendUint16(nil, version)
		b = binary.LittleEndian.AppendUint16(b, 1)
		b = binary.LittleEndian.AppendUint32(b, uint32(x))
		return binary.LittleEndian.AppendUint32(b, uint32(y))
	}
	readSection := func(section mapTaggedWallSection, b []byte) error {
		t.Helper()
		path := filepath.Join(t.TempDir(), "input.mapsection")
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer cf.Close()
		return mapRWTaggedWalls(cf, &region, section, nil)
	}
	read := func(section mapTaggedWallSection, b []byte) {
		t.Helper()
		if err := readSection(section, b); err != nil {
			t.Fatal(err)
		}
	}
	checkWritten := func(section mapTaggedWallSection, want []byte) {
		t.Helper()
		path := filepath.Join(t.TempDir(), "output.mapsection")
		cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		if err := mapRWTaggedWalls(cf, &region, section, nil); err != nil {
			_ = cf.Close()
			t.Fatal(err)
		}
		if err := cf.Close(); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("%s bytes = %x, want %x", section.flag, got, want)
		}
	}

	center.Variation = 7
	outside.WallFlags |= wall.FlagWindow | wall.FlagBreakable | wall.FlagSecret
	truncated := encode(1, 9, 12)
	binary.LittleEndian.PutUint16(truncated[2:4], 2)
	if err := readSection(mapWindowWalls, truncated); err == nil || center.WallFlags.Has(wall.FlagWindow) || center.Variation != 7 {
		t.Fatalf("truncated window section changed a live wall: %v", err)
	}
	read(mapWindowWalls, encode(1, 9, 12))
	if !center.WallFlags.Has(wall.FlagWindow) || center.Variation != 0 {
		t.Fatal("version 1 window did not clear the mapped wall variation")
	}
	checkWritten(mapWindowWalls, encode(2, 12, 12))

	truncated = encode(1, 9, 12)
	binary.LittleEndian.PutUint16(truncated[2:4], 2)
	if err := readSection(mapBreakableWalls, truncated); err == nil || center.WallFlags.Has(wall.FlagBreakable) ||
		srv.Walls.FirstBreakable() != nil || mapTaggedWallCounters_68956C().NextBreakableID != 0 {
		t.Fatalf("truncated breakable section changed a wall or registered a breakable: %v", err)
	}
	read(mapBreakableWalls, encode(1, 9, 12))
	breakable := srv.Walls.FirstBreakable()
	if !center.WallFlags.Has(wall.FlagBreakable) || center.ReplicationID != 0 ||
		breakable == nil || breakable.Wall != center || memmap.Uint32(0x5D4594, mapBreakableWallNextIDOffset_689574) != 1 {
		t.Fatal("breakable counter or server list did not track the mapped wall")
	}
	checkWritten(mapBreakableWalls, encode(1, 12, 12))

	secretV1 := binary.LittleEndian.AppendUint32(encode(1, 9, 12), openWait)
	truncated = append(bytes.Clone(secretV1), 8)
	binary.LittleEndian.PutUint16(truncated[2:4], 2)
	if err := readSection(mapSecretWalls, truncated); err == nil || center.Secret() != nil ||
		*secretHead != savedHead || mapTaggedWallCounters_68956C().NextSecretID != 0 {
		t.Fatalf("truncated secret section changed a wall or registered a secret: %v", err)
	}
	read(mapSecretWalls, append(secretV1, 8))
	secret := center.Secret()
	if secret == nil {
		t.Fatal("secret wall was not attached")
	}
	t.Cleanup(func() {
		secretWallRemoveNative4107A0(unsafe.Pointer(secret))
		center.SetData(nil)
		if alloc.TryFreePtr(unsafe.Pointer(secret)) {
			t.Error("secret wall remained allocated after removal")
		}
	})
	want := server.SecretWall{Next: (*server.SecretWall)(savedHead), GridX: 12, GridY: 12, Wall: center, DwellSeconds: openWait,
		Flags: 8, State: 3, SlideProgress: 23, OpenStateRecipientMask: ^uint32(0)}
	if *secret != want || *secretHead != unsafe.Pointer(secret) || center.ReplicationID != 0 ||
		memmap.Uint32(0x5D4594, mapSecretWallNextIDOffset_68957C) != 1 {
		t.Fatalf("secret wall = %+v, want %+v", *secret, want)
	}
	secretV2 := binary.LittleEndian.AppendUint32(encode(2, 12, 12), openWait)
	secretV2 = append(secretV2, 8, 3, 23)
	secretV2 = binary.LittleEndian.AppendUint32(secretV2, 0)
	secretV2 = binary.LittleEndian.AppendUint32(secretV2, ^uint32(0))
	checkWritten(mapSecretWalls, secretV2)

	temporary, free := alloc.New(server.Wall{})
	t.Cleanup(free)
	record := mapTaggedWallRecord{
		position: ntype.Point32{X: 12, Y: 12},
		secret:   mapSecretWallState{dwellSeconds: openWait, flags: 8, state: server.SecretWallClosing, slideProgress: 17, dwellFramesRemaining: 456, openStateRecipientMask: 7},
	}
	if err := record.apply(temporary, mapSecretWalls, 2, true, nil); err != nil {
		t.Fatal(err)
	}
	if *secretHead != unsafe.Pointer(secret) || temporary.Secret() == nil {
		t.Fatal("temporary secret wall changed the live list")
	}
	if staged := temporary.Secret(); staged.State != server.SecretWallClosing || staged.SlideProgress != 17 || staged.DwellFramesRemaining != 456 || staged.OpenStateRecipientMask != 7 {
		t.Fatalf("temporary secret wall lost stored state: %+v", staged)
	}
	if !alloc.TryFreePtr(temporary.ServerAttachment) {
		t.Error("temporary secret wall is not owned by the shared allocator")
	}
	temporary.SetData(nil)
}

func TestMapTaggedWallsNativeNonPositiveCountLeavesRecordBytes(t *testing.T) {
	InitBlobData()
	for _, section := range []mapTaggedWallSection{mapWindowWalls, mapBreakableWalls, mapSecretWalls} {
		for _, count := range []uint16{0, 0x8000, 0xffff} {
			t.Run(fmt.Sprintf("%s/%#x", section.flag, count), func(t *testing.T) {
				slot := section.countField(nil)
				previous := *slot
				t.Cleanup(func() { *slot = previous })

				const nextSectionWord = 0x78563412
				data := binary.LittleEndian.AppendUint16(nil, section.version)
				data = binary.LittleEndian.AppendUint16(data, count)
				data = binary.LittleEndian.AppendUint32(data, nextSectionWord)
				path := filepath.Join(t.TempDir(), "section.bin")
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatal(err)
				}
				cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
				if err != nil {
					t.Fatal(err)
				}
				defer cf.Close()
				if err := mapRWTaggedWalls(cf, nil, section, nil); err != nil {
					t.Fatal(err)
				}
				if *slot != count {
					t.Errorf("raw count = %#x, want %#x", *slot, count)
				}
				if word, err := cf.ReadU32(); err != nil || word != nextSectionWord {
					t.Errorf("next stream word = %#x, error %v", word, err)
				}
			})
		}
	}
}
