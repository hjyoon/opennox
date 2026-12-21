package opennox

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 005000B0 and 00500330, captured at the 00426AC0 stream boundary.
//
//go:embed testdata/magic_wall_save_original.json
var magicWallSaveOriginal []byte

type magicWallSaveFixture struct {
	Records  []byte
	Previous []byte
	Next     uint32
	Read     []struct {
		Version  uint16
		Count    byte
		Result   int
		Consumed int64
		Creates  int
		Staged   []byte
	}
	Write []struct {
		Count       int
		Result      int
		HeaderCount byte
		Length      int
		Digest      string
	}
}

func readMagicWallSaveFixture(t *testing.T) magicWallSaveFixture {
	t.Helper()
	var fixture magicWallSaveFixture
	if err := json.Unmarshal(magicWallSaveOriginal, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Read) != 9 || len(fixture.Write) != 7 {
		t.Fatalf("original cases = %d reads, %d writes, want 9 reads and 7 writes", len(fixture.Read), len(fixture.Write))
	}
	return fixture
}

func magicWallOriginalStaging(data []byte) server.MagicWallSave {
	return server.MagicWallSave{
		GridX: data[0], GridY: data[1],
		OverlaysExistingWall: binary.LittleEndian.Uint32(data[4:8]),
		RestoreTileIndex:     data[8],
		RestoreDirection:     data[9],
		RestoreVariation:     data[10],
		TileIndex:            data[11],
		Variation:            data[12],
		Direction:            data[13],
		Health:               data[14],
	}
}

func TestMagicWallSaveReadAgainstGAMEEXE(t *testing.T) {
	fixture := readMagicWallSaveFixture(t)
	for _, sample := range fixture.Read {
		t.Run(fmt.Sprintf("version_%d_count_%d", sample.Version, sample.Count), func(t *testing.T) {
			s, walls := newMagicWallFixtureServer(t)
			s.spells.duration.Init(s)
			if !s.Spells.Dur.Init() {
				t.Fatal("cannot initialize duration spell allocator")
			}
			t.Cleanup(s.Spells.Dur.Free)
			player := &server.Player{}
			player.SetCursorPos(image.Pt(200, 300))
			update := &server.PlayerUpdateData{Player: player}
			unit := &server.Object{ObjClass: object.ClassPlayer, TypeInd: 1, UpdateData: unsafe.Pointer(update)}
			walls.savedMagicWalls_753978 = []server.MagicWallSave{magicWallOriginalStaging(fixture.Previous)}

			payload := binary.LittleEndian.AppendUint16(nil, sample.Version)
			payload = append(payload, sample.Count)
			payload = append(payload, fixture.Records[:13*int(sample.Count)]...)
			payload = binary.LittleEndian.AppendUint32(payload, fixture.Next)
			path := filepath.Join(t.TempDir(), "walls")
			if err := os.WriteFile(path, payload, 0o600); err != nil {
				t.Fatal(err)
			}
			file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()

			if got := walls.transferMagicWallSave_5000B0(file, unit); got != sample.Result {
				t.Fatalf("return = %d, want %d", got, sample.Result)
			}
			if offset, err := file.File.Seek(0, io.SeekCurrent); err != nil || offset != sample.Consumed {
				t.Fatalf("consumed = %d (%v), want %d", offset, err, sample.Consumed)
			}
			if sample.Version == 1 {
				if next, err := file.ReadU32(); err != nil || next != fixture.Next {
					t.Fatalf("next section = %#x (%v), want %#x", next, err, fixture.Next)
				}
			}
			duration := s.Spells.Dur.ListHead_753954
			if sample.Creates == 0 {
				if duration != nil {
					t.Fatal("created a duration spell without wall records")
				}
			} else if duration == nil || duration.Next != nil || duration.Caster != unit ||
				duration.Spell != uint32(spell.SPELL_WALL) || duration.Level != 3 {
				t.Fatalf("did not create the original wall duration spell: %+v", duration)
			}
			wantCount := len(sample.Staged) / 16
			if len(walls.savedMagicWalls_753978) != wantCount {
				t.Fatalf("staged count = %d, want %d", len(walls.savedMagicWalls_753978), wantCount)
			}
			for index, got := range walls.savedMagicWalls_753978 {
				if want := magicWallOriginalStaging(sample.Staged[16*index:]); got != want {
					t.Fatalf("record %d = %+v, want %+v", index, got, want)
				}
			}
			if sample.Version != 1 || sample.Count != 31 {
				return
			}
			if walls.associateSavedWalls_5003B0(unit) != 1 || len(walls.savedMagicWalls_753978) != 0 {
				t.Fatal("could not associate the staged walls")
			}
			for index := range int(sample.Count) {
				entry := fixture.Records[13*index:]
				grid := image.Pt(int(entry[4]), int(entry[5]))
				wall := s.Walls.GetWallAtGrid(grid)
				if index < wantCount {
					if wall == nil || wall.TileIndex != entry[9] || wall.Variation != entry[10] ||
						wall.Direction != entry[11] || wall.Health != entry[12] {
						t.Fatalf("staged wall %d at %v = %+v", index, grid, wall)
					}
				} else if wall != nil {
					t.Fatalf("discarded wall %d was restored at %v", index, grid)
				}
			}
		})
	}
}

func TestMagicWallSaveWriteAgainstGAMEEXE(t *testing.T) {
	fixture := readMagicWallSaveFixture(t)
	for _, sample := range fixture.Write {
		t.Run(fmt.Sprintf("count_%d", sample.Count), func(t *testing.T) {
			var walls spellWall
			tiles := make([]server.Wall, sample.Count)
			records := make([]server.MagicWall, sample.Count)
			for index := sample.Count - 1; index >= 0; index-- {
				entry := fixture.Records[13*index:]
				tiles[index] = server.Wall{
					GridX: entry[4], GridY: entry[5],
					TileIndex: entry[9], Variation: entry[10], Direction: entry[11], Health: entry[12],
				}
				records[index] = server.MagicWall{
					OverlaysExistingWall: binary.LittleEndian.Uint32(entry),
					Wall:                 &tiles[index],
					RestoreTileIndex:     entry[6],
					RestoreDirection:     entry[7],
					RestoreVariation:     entry[8],
					Next:                 walls.activeMagicWalls_75396C,
				}
				walls.activeMagicWalls_75396C = &records[index]
			}
			path := filepath.Join(t.TempDir(), "walls")
			file, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			result := walls.transferMagicWallSave_5000B0(file, nil)
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
			output, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if sample.Count > 255 {
				// The original writes a wrapped count and all the records.
				if result != 0 || !bytes.Equal(output, []byte{1, 0}) {
					t.Fatalf("oversized list result = %d, output length = %d, want failure after version word", result, len(output))
				}
				return
			}
			digest := fmt.Sprintf("%x", sha256.Sum256(output))
			if result != sample.Result || len(output) != sample.Length ||
				output[2] != sample.HeaderCount || digest != sample.Digest {
				t.Fatalf("result/length/digest = %d/%d/%s, want %d/%d/%s",
					result, len(output), digest, sample.Result, sample.Length, sample.Digest)
			}
		})
	}
}
