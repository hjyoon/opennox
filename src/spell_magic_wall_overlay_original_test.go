package opennox

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"image"
	"reflect"
	"testing"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/wall"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 004FFD00, 005004D0/005004F0, 005003B0, and 00500080.
// The fixture records the wall bytes, restore fields, and queued payloads.
//
//go:embed testdata/magic_wall_overlay_lifecycle_original.json
var magicWallOverlayLifecycleOriginal []byte

type magicWallOriginalPacket struct {
	Player int
	Data   []byte
}

type magicWallOriginalExpiry struct {
	Wall    []byte
	Packets []magicWallOriginalPacket
}

type magicWallOverlayOriginalCase struct {
	Name     string
	Grid     [2]int
	Before   []byte
	Incoming byte
	Created  int32
	Placed   []byte
	MapSaved []byte
	Record   *struct {
		Overlays  uint32
		Direction byte
		Restore   [3]byte
	}
	Expired       magicWallOriginalExpiry
	Reloaded      []byte
	ReloadExpired magicWallOriginalExpiry
}

func magicWallFixtureBytes(w *server.Wall) []byte {
	if w == nil {
		return nil
	}
	return []byte{w.Direction, w.TileIndex, w.Variation, w.SightSegments, byte(w.WallFlags), w.GridX, w.GridY, w.Health}
}

func installMagicWallFixture(t *testing.T, s *Server, grid image.Point, fields []byte) {
	t.Helper()
	if len(fields) == 0 {
		return
	}
	if len(fields) != 8 || grid != image.Pt(int(fields[5]), int(fields[6])) {
		t.Fatalf("invalid wall fixture at %v: %v", grid, fields)
	}
	w := s.Walls.CreateAtGrid(grid)
	if w == nil {
		t.Fatalf("cannot create fixture wall at %v", grid)
	}
	w.Direction, w.TileIndex, w.Variation = fields[0], fields[1], fields[2]
	w.SightSegments, w.WallFlags, w.Health = fields[3], wall.Flags(fields[4]), fields[7]
}

func newMagicWallFixtureServer(t *testing.T) (*Server, *spellWall) {
	t.Helper()
	legacy.InitBlobData()
	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Server.Close)
	if s.Walls.InitHigh() == 0 {
		t.Fatal("cannot initialize the wall grid")
	}
	t.Cleanup(s.Walls.Free)
	s.Walls.ResetDefs()
	for _, name := range []string{"StoneWall", "MagicWallSystemUseOnly", "InvisibleWallSet", "InvisibleBlockingWallSet", "WoodWall"} {
		loadTestWallDefinition(t, s, name)
	}
	s.Walls.DefinitionSlot_410D40(1).VariationPeriod = 5
	sp := &s.spells.walls
	sp.initializeMagicWallPool_4FF730(s)
	t.Cleanup(sp.releaseMagicWallPool_4FF770)
	return s, sp
}

func TestMagicWallOverlayLifecycleAgainstGAMEEXE(t *testing.T) {
	var cases []magicWallOverlayOriginalCase
	if err := json.Unmarshal(magicWallOverlayLifecycleOriginal, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 12 {
		t.Fatalf("original lifecycle cases = %d, want 12", len(cases))
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		noxflags.SetGame(noxflags.GameHost)
		t.Cleanup(func() { noxflags.UnsetGame(noxflags.GameHost) })
	}
	s, sp := newMagicWallFixtureServer(t)

	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			s.Walls.Reset()
			sp.resetMagicWallPoolForMap_4FF790()
			grid := image.Pt(sample.Grid[0], sample.Grid[1])
			installMagicWallFixture(t, s, grid, sample.Before)
			caster := new(server.Object)
			active := &server.DurSpell{Spell: uint32(spell.SPELL_WALL), Caster: caster}
			if got := sp.placeMagicWallSegment_4FFD00(active, grid.X, grid.Y, sample.Incoming); got != sample.Created {
				t.Errorf("placement returned %d, want %d", got, sample.Created)
			}
			placed := s.Walls.GetWallAtGrid(grid)
			if got := magicWallFixtureBytes(placed); !bytes.Equal(got, sample.Placed) {
				t.Fatalf("placed wall = %v, want %v", got, sample.Placed)
			}
			record := sp.activeMagicWalls_75396C
			if sample.Record == nil {
				if record != nil {
					t.Fatal("a skipped placement registered a duration record")
				}
				return
			}
			if record == nil || record.Wall != placed || record.Spell != active {
				t.Fatal("the placement was not registered for the active spell and wall")
			}
			if got := [3]byte{record.RestoreTileIndex, record.RestoreDirection, record.RestoreVariation}; got != sample.Record.Restore ||
				record.OverlaysExistingWall != sample.Record.Overlays || record.OverlayDirection != sample.Record.Direction {
				t.Errorf("restore fields = %v, overlay = %d/%d, want %v, %d/%d", got, record.OverlaysExistingWall,
					record.OverlayDirection, sample.Record.Restore, sample.Record.Overlays, sample.Record.Direction)
			}
			saved := server.MagicWallSave{
				GridX: placed.GridX, GridY: placed.GridY,
				OverlaysExistingWall: record.OverlaysExistingWall,
				RestoreTileIndex:     record.RestoreTileIndex, RestoreDirection: record.RestoreDirection, RestoreVariation: record.RestoreVariation,
				TileIndex: placed.TileIndex, Variation: placed.Variation, Direction: placed.Direction, Health: placed.Health,
			}
			sp.applyWallDirectionsForSave_5004D0()
			mapSaved := magicWallFixtureBytes(placed)
			if !bytes.Equal(mapSaved, sample.MapSaved) {
				t.Errorf("wall during map save = %v, want %v", mapSaved, sample.MapSaved)
			}
			sp.restoreMagicWallDirections_5004F0()
			if got := magicWallFixtureBytes(placed); !bytes.Equal(got, sample.Placed) {
				t.Errorf("active wall after map save = %v, want %v", got, sample.Placed)
			}

			expire := func(name string, duration *server.DurSpell, want magicWallOriginalExpiry) {
				var packets []magicWallOriginalPacket
				s.NetSendPacketXxx = func(player int, data []byte, related *server.Object, remove, sequence int) int {
					packets = append(packets, magicWallOriginalPacket{player, bytes.Clone(data)})
					if related != nil || remove != 1 || sequence != server.ImportantPacketUnsequenced {
						t.Errorf("%s queue options = %p/%d/%d", name, related, remove, sequence)
					}
					return 1
				}
				sp.activeMagicWalls_75396C.ReplicatedPlayers = 0x80000008
				sp.Destroy(duration)
				if got := magicWallFixtureBytes(s.Walls.GetWallAtGrid(grid)); !bytes.Equal(got, want.Wall) ||
					!reflect.DeepEqual(packets, want.Packets) || sp.activeMagicWalls_75396C != nil {
					t.Errorf("%s wall and packets = %v/%v, want %v/%v", name, got, packets, want.Wall, want.Packets)
				}
			}
			expire("expired", active, sample.Expired)

			s.Walls.Reset()
			if len(sample.Before) != 0 {
				installMagicWallFixture(t, s, grid, mapSaved)
			}
			reloaded := &server.DurSpell{Spell: uint32(spell.SPELL_WALL), Caster: caster}
			s.Spells.Dur.ListHead_753954 = reloaded
			sp.savedMagicWalls_753978 = []server.MagicWallSave{saved}
			if sp.associateSavedWalls_5003B0(caster) != 1 || sp.activeMagicWalls_75396C == nil ||
				sp.activeMagicWalls_75396C.Spell != reloaded || len(sp.savedMagicWalls_753978) != 0 {
				t.Fatal("the saved wall was not associated with the reloaded spell")
			}
			if got := magicWallFixtureBytes(s.Walls.GetWallAtGrid(grid)); !bytes.Equal(got, sample.Reloaded) {
				t.Errorf("reloaded wall = %v, want %v", got, sample.Reloaded)
			}
			expire("expired after reload", reloaded, sample.ReloadExpired)
			s.Spells.Dur.ListHead_753954 = nil
		})
	}
}
