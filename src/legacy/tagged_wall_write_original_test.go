package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testTaggedWallWriteStream struct {
	wire          []byte
	transferSizes []int
	afterWrite    func(int)
}

func (s *testTaggedWallWriteStream) ReadOnly() bool           { return false }
func (s *testTaggedWallWriteStream) Read([]byte) (int, error) { return 0, io.EOF }
func (s *testTaggedWallWriteStream) ReadU16() (uint16, error) { return 0, io.EOF }

func (s *testTaggedWallWriteStream) Write(p []byte) (int, error) {
	index := len(s.transferSizes)
	s.wire = append(s.wire, p...)
	s.transferSizes = append(s.transferSizes, len(p))
	s.afterWrite(index)
	return len(p), nil
}

func (s *testTaggedWallWriteStream) WriteU16(value uint16) error {
	_, err := s.ReadWriteU16(value)
	return err
}

func (s *testTaggedWallWriteStream) ReadWriteU8(value byte) (byte, error) {
	_, err := s.Write([]byte{value})
	return value, err
}

func (s *testTaggedWallWriteStream) ReadWriteU16(value uint16) (uint16, error) {
	_, err := s.Write(binary.LittleEndian.AppendUint16(nil, value))
	return value, err
}

func (s *testTaggedWallWriteStream) ReadWriteU32(value uint32) (uint32, error) {
	_, err := s.Write(binary.LittleEndian.AppendUint32(nil, value))
	return value, err
}

func TestTaggedWallWriteStateAgainstOriginal(t *testing.T) {
	var samples []struct {
		Name, Section string
		Tag           wall.Flags
		Points        [][2]int
		Swap          *int
		Live          bool
		Before, After [5]uint32
		TransferSizes []int
		Wire          []byte
	}
	data, err := os.ReadFile("testdata/tagged_wall_write_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 10 {
		t.Fatalf("original tagged wall save cases = %d, want 10", len(samples))
	}

	InitBlobData()
	srv := newMapgenTestWallGrid(t)
	counters := memmap.PtrT[[5]uint32](0x5D4594, 0x68956C-0x5D4594)
	oldCounters := *counters
	t.Cleanup(func() { *counters = oldCounters })

	sections := map[string]mapTaggedWallSection{
		"window": mapWindowWalls, "breakable": mapBreakableWalls, "secret": mapSecretWalls,
	}
	for _, sample := range samples {
		t.Run(sample.Section+"/"+sample.Name, func(t *testing.T) {
			section, ok := sections[sample.Section]
			if !ok || section.flag != sample.Tag {
				t.Fatalf("invalid native section %q, tag %#x", sample.Section, sample.Tag)
			}
			*counters = sample.Before
			srv.Walls.Reset()
			var walls [4]*server.Wall
			var firstSecret *server.SecretWall
			// CreateAtGrid prepends, so install the original list in reverse.
			for i := len(sample.Points) - 1; i >= 0; i-- {
				pos := sample.Points[i]
				w := srv.Walls.CreateAtGrid(image.Pt(pos[0], pos[1]))
				if w == nil {
					t.Fatalf("could not place case wall %v", pos)
				}
				walls[i] = w
				if section.flag == wall.FlagSecret {
					secret, free := alloc.New(server.SecretWall{})
					*secret = server.SecretWall{
						DwellSeconds: uint32(1000 + i), Flags: byte(8 + i), State: 3, SlideProgress: byte(20 + i),
						DwellFramesRemaining: uint32(3000 + i), OpenStateRecipientMask: uint32(4000 + i),
					}
					t.Cleanup(free)
					w.AttachSecret(secret, 0)
					if i == 0 {
						firstSecret = secret
					}
				}
				w.WallFlags = section.flag
				if i == 2 {
					w.WallFlags = 0
				}
				if i == 3 {
					w.WallFlags |= wall.FlagDoor
				}
			}

			stream := testTaggedWallWriteStream{afterWrite: func(index int) {
				if sample.Swap != nil && index == *sample.Swap {
					walls[1].WallFlags &^= section.flag
					walls[2].WallFlags |= section.flag
				}
				if sample.Live {
					switch index {
					case 2:
						firstSecret.DwellSeconds = 0x11223344
					case 3:
						firstSecret.Flags = 0x51
					case 4:
						firstSecret.State = 2
					case 5:
						firstSecret.SlideProgress = 7
					case 6:
						firstSecret.DwellFramesRemaining = 0x55667788
					case 7:
						firstSecret.OpenStateRecipientMask = 0x11224488
					}
				}
			}}
			if err := transferMapTaggedWalls(&stream, nil, section, nil); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(stream.wire, sample.Wire) || !slices.Equal(stream.transferSizes, sample.TransferSizes) {
				t.Errorf("%s bytes % x, writes %v, want bytes % x, writes %v", sample.Section,
					stream.wire, stream.transferSizes, sample.Wire, sample.TransferSizes)
			}
			if *counters != sample.After {
				t.Errorf("mapped counters % x, want % x", *counters, sample.After)
			}
		})
	}

	t.Run("missing secret data preserves the preflight check", func(t *testing.T) {
		srv.Walls.Reset()
		w := srv.Walls.CreateAtGrid(image.Pt(14, 14))
		w.WallFlags = wall.FlagSecret
		before := [5]uint32{10, 11, 12, 13, 14}
		*counters = before
		stream := testTaggedWallWriteStream{afterWrite: func(int) {}}
		err := transferMapTaggedWalls(&stream, nil, mapSecretWalls, nil)
		if err == nil || !strings.Contains(err.Error(), "missing secret wall data") {
			t.Fatalf("missing secret data error = %v", err)
		}
		if *counters != before || !bytes.Equal(stream.wire, []byte{2, 0}) {
			t.Fatalf("invalid secret published the count or wall data, counters %v, bytes % x", *counters, stream.wire)
		}
	})

	t.Run("secret attachment disappears after the count", func(t *testing.T) {
		srv.Walls.Reset()
		w := srv.Walls.CreateAtGrid(image.Pt(14, 14))
		secret, free := alloc.New(server.SecretWall{})
		t.Cleanup(free)
		w.AttachSecret(secret, 0)
		stream := testTaggedWallWriteStream{afterWrite: func(index int) {
			if index == 1 {
				w.SetData(nil)
			}
		}}
		err := transferMapTaggedWalls(&stream, nil, mapSecretWalls, nil)
		if err == nil || !strings.Contains(err.Error(), "missing secret wall data") {
			t.Fatalf("missing secret data error = %v", err)
		}
		if !bytes.Equal(stream.wire, []byte{2, 0, 1, 0}) {
			t.Fatalf("invalid secret published wall data, bytes % x", stream.wire)
		}
	})
}
