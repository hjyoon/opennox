package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"io"
	"os"
	"reflect"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testTaggedWallReadStream struct {
	*bytes.Reader
	transferSizes []int
	afterRead     func(int)
}

func (s *testTaggedWallReadStream) ReadOnly() bool            { return true }
func (s *testTaggedWallReadStream) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func (s *testTaggedWallReadStream) WriteU16(uint16) error     { return io.ErrClosedPipe }

func (s *testTaggedWallReadStream) Read(p []byte) (int, error) {
	n, err := s.Reader.Read(p)
	if n > 0 {
		s.transferSizes = append(s.transferSizes, n)
		s.afterRead(n)
	}
	return n, err
}

func (s *testTaggedWallReadStream) ReadU16() (uint16, error) {
	var field [2]byte
	_, err := io.ReadFull(s, field[:])
	return binary.LittleEndian.Uint16(field[:]), err
}

func (s *testTaggedWallReadStream) ReadWriteU8(byte) (byte, error) {
	var field [1]byte
	_, err := io.ReadFull(s, field[:])
	return field[0], err
}

func (s *testTaggedWallReadStream) ReadWriteU16(uint16) (uint16, error) { return s.ReadU16() }
func (s *testTaggedWallReadStream) ReadWriteU32(uint32) (uint32, error) {
	var field [4]byte
	_, err := io.ReadFull(s, field[:])
	return binary.LittleEndian.Uint32(field[:]), err
}

type taggedWallReadSecret struct {
	X, Y                   int32
	Dwell, Remaining, Mask uint32
	Flags, State, Progress byte
}

type taggedWallReadWall struct {
	X, Y      byte
	Variation byte
	Staged    bool
	ID        uint16
	Secret    *taggedWallReadSecret
}

func TestTaggedWallReadStateAgainstOriginal(t *testing.T) {
	var samples []struct {
		Name, Section string
		At            *int
		Origin        *uint32
		Staged        bool
		Count         *uint16
		CountAddress  uintptr
		CountWord     uint32
		NextIDs       [2]uint32
		TransferSizes []int
		Wire          []byte
		Walls         []taggedWallReadWall
		Registered    [][2]byte
	}
	data, err := os.ReadFile("testdata/tagged_wall_read_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 17 {
		t.Fatalf("original tagged wall read cases = %d, want 17", len(samples))
	}

	InitBlobData()
	srv := newMapgenTestWallGrid(t)
	counters := mapTaggedWallCounters_68956C()
	origin := mapWallGridOrigin_426A70()
	secretHead := (*unsafe.Pointer)(secretWallNativeHeadCell410550())
	oldCounters, oldOrigin, oldSecret, oldStaged := *counters, *origin, *secretHead, mapStaging.wallHead
	oldFlags := noxflags.GetGame()
	t.Cleanup(func() {
		*counters, *origin, *secretHead, mapStaging.wallHead = oldCounters, oldOrigin, oldSecret, oldStaged
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	sections := map[string]mapTaggedWallSection{
		"window": mapWindowWalls, "breakable": mapBreakableWalls, "secret": mapSecretWalls,
	}
	region := ntype.MapRegionCorners{
		North: ntype.Point32{X: 12 * wall.GridStep, Y: 8 * wall.GridStep},
		West:  ntype.Point32{X: 8 * wall.GridStep, Y: 12 * wall.GridStep},
		East:  ntype.Point32{X: 16 * wall.GridStep, Y: 12 * wall.GridStep},
		South: ntype.Point32{X: 12 * wall.GridStep, Y: 16 * wall.GridStep},
	}

	for _, sample := range samples {
		t.Run(sample.Section+"/"+sample.Name, func(t *testing.T) {
			section, ok := sections[sample.Section]
			if !ok {
				t.Fatalf("fixture section %q", sample.Section)
			}
			srv.Walls.Reset()
			mapStaging.wallHead, *secretHead = nil, nil
			noxflags.UnsetGame(noxflags.GameMapGeneration)
			SetMapWallOrigin_426A80(2, 2)
			counters.NextBreakableID, counters.NextSecretID = 0x10001, 0xffff
			countWord := memmap.PtrUint32(0x5D4594, sample.CountAddress-0x5D4594)
			*countWord = 0xafed1234

			var fixtures [2][]*server.Wall
			t.Cleanup(func() {
				for i, walls := range fixtures {
					for _, w := range walls {
						if secret := w.Secret(); secret != nil {
							if i == 0 {
								secretWallRemoveNative4107A0(unsafe.Pointer(secret))
							} else {
								alloc.Free(secret)
							}
							w.SetData(nil)
						}
					}
				}
				FreeMapgenWallList503F40(false)
				srv.Walls.ClearBreakable()
			})
			for _, x := range []int{14, 16, 18} {
				w := srv.Walls.CreateAtGrid(image.Pt(x, 14))
				staged := mapStageWall504290(int8(x), 14)
				if w == nil || staged == nil {
					t.Fatalf("place live and staged walls at (%d, 14)", x)
				}
				w.Variation, staged.Wall.Variation = 7, 7
				fixtures[0] = append(fixtures[0], w)
				fixtures[1] = append(fixtures[1], staged.Wall)
			}

			positions := 0
			stream := testTaggedWallReadStream{Reader: bytes.NewReader(sample.Wire), afterRead: func(width int) {
				if width != 8 {
					return
				}
				if sample.At != nil && positions == *sample.At {
					if sample.Origin != nil {
						SetMapWallOrigin_426A80(*sample.Origin, 2)
					}
					if sample.Staged {
						noxflags.SetGame(noxflags.GameMapGeneration)
					}
					if sample.Count != nil {
						*section.countField(nil) = *sample.Count
					}
				}
				positions++
			}}
			if err := transferMapTaggedWalls(&stream, &region, section, nil); err != nil {
				t.Fatal(err)
			}

			var walls []taggedWallReadWall
			for i, list := range fixtures {
				for _, w := range list {
					if !w.WallFlags.Has(section.flag) {
						continue
					}
					got := taggedWallReadWall{X: w.GridX, Y: w.GridY, Variation: w.Variation, Staged: i == 1, ID: w.ReplicationID}
					if secret := w.Secret(); secret != nil {
						got.Secret = &taggedWallReadSecret{
							X: secret.GridX, Y: secret.GridY, Dwell: secret.DwellSeconds, Remaining: secret.DwellFramesRemaining,
							Mask: secret.OpenStateRecipientMask, Flags: secret.Flags, State: secret.State, Progress: secret.SlideProgress,
						}
					}
					walls = append(walls, got)
				}
			}
			var registered [][2]byte
			for n := srv.Walls.FirstBreakable(); n != nil; n = n.Next() {
				registered = append(registered, [2]byte{n.Wall.GridX, n.Wall.GridY})
			}
			for n := secretWallFirstNative410780(); n != nil; n = n.Next {
				registered = append(registered, [2]byte{n.Wall.GridX, n.Wall.GridY})
			}
			if !reflect.DeepEqual(walls, sample.Walls) || !slices.Equal(registered, sample.Registered) {
				detail, _ := json.Marshal(walls)
				want, _ := json.Marshal(sample.Walls)
				t.Errorf("loaded walls %s, registered %v, want walls %s, registered %v", detail, registered, want, sample.Registered)
			}
			if ids := [2]uint32{counters.NextBreakableID, counters.NextSecretID}; ids != sample.NextIDs || *countWord != sample.CountWord ||
				!slices.Equal(stream.transferSizes, sample.TransferSizes) {
				t.Errorf("wall reads %v, count %#x, IDs %v, want reads %v, count %#x, IDs %v",
					stream.transferSizes, *countWord, ids, sample.TransferSizes, sample.CountWord, sample.NextIDs)
			}
		})
	}
}
