package opennox

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"image"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/wall"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 00534BC0 and 00534DA0, including the definition lookups, wall grid,
// removal list, and the destruction message at the 004E5420 queue boundary.
//
//go:embed testdata/magic_wall_damage_defs_original.json
var magicWallDamageDefinitionsOriginal []byte

func TestMagicWallDamageDefinitionsAgainstGAMEEXE(t *testing.T) {
	var fixture struct {
		Grid  [2]int
		Cases []struct {
			Name  string
			Steps []struct {
				Action          string
				Tile            int
				Returned        int
				Wall            []byte
				DefinitionCache [2]int32
				Packets         []magicWallOriginalPacket
			}
		}
	}
	if err := json.Unmarshal(magicWallDamageDefinitionsOriginal, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) != 4 {
		t.Fatalf("original cases = %d, want 4", len(fixture.Cases))
	}
	flags := (noxflags.GameModeQuest | noxflags.GameHost) &^ noxflags.GetGame()
	noxflags.SetGame(flags)
	t.Cleanup(func() { noxflags.UnsetGame(flags) })
	grid := image.Pt(fixture.Grid[0], fixture.Grid[1])
	for _, sample := range fixture.Cases {
		t.Run(sample.Name, func(t *testing.T) {
			s, magic := newMagicWallFixtureServer(t)
			t.Cleanup(s.Walls.ClearBreakable)
			player := s.Players.ResetInd(3)
			update := &server.PlayerUpdateData{Player: player}
			player.PlayerUnit = &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
			projectile := &server.Object{ObjClass: object.ClassMissile, ObjOwner: player.PlayerUnit}
			var packets []magicWallOriginalPacket
			s.NetSendPacketXxx = func(index int, packet []byte, related *server.Object, remove, sequence int) int {
				if related != nil || remove != 1 || sequence != server.ImportantPacketUnsequenced {
					t.Errorf("queue arguments = %p/%d/%d", related, remove, sequence)
				}
				packets = append(packets, magicWallOriginalPacket{Player: index, Data: bytes.Clone(packet)})
				return 1
			}

			for i, step := range sample.Steps {
				packets = nil
				var result int
				switch step.Action {
				case "definitions":
					s.Walls.ResetDefs()
					for index, name := range [...]string{"StoneWall", "WoodWall", "BrickWall"} {
						if index == step.Tile {
							name = "MagicWallSystemUseOnly"
						}
						loadTestWallDefinition(t, s, name)
					}
				case "place":
					s.Walls.ClearBreakable()
					s.Walls.Reset()
					magic.resetMagicWallPoolForMap_4FF790()
					tile := s.Walls.CreateAtGrid(grid)
					if tile == nil {
						t.Fatal("cannot install breakable wall")
					}
					tile.Direction = byte(server.WallDirCross)
					tile.TileIndex = byte(step.Tile)
					tile.Health = 20
					tile.WallFlags = wall.FlagBreakable
					tile.ReplicationID = 17
					s.Walls.AddBreakable(tile)
					if magic.allocateMagicWall_4FFE80(nil, tile, 0, 0, 0, 0) == nil {
						t.Fatal("cannot install magic wall record")
					}
				case "hit":
					result = s.DamageWallAt_534BC0(grid.X, grid.Y, 1, 0, projectile)
				case "destroy":
					result = s.destroyBreakableWall_534DA0(grid)
				default:
					t.Fatalf("unknown action %q", step.Action)
				}
				cache := [2]int32{magic.damageTileIndex_833E80, magic.destroyTileIndex_833E84}
				if cache != step.DefinitionCache {
					t.Errorf("step %d %s cached wall definitions = %v, want %v", i, step.Action, cache, step.DefinitionCache)
				}
				wallBytes := magicWallFixtureBytes(s.Walls.GetWallAtGridRaw(grid))
				if result != step.Returned || !bytes.Equal(wallBytes, step.Wall) {
					t.Errorf("step %d %s returned %d with wall %v, want %d with wall %v",
						i, step.Action, result, wallBytes, step.Returned, step.Wall)
				}
				if !slices.EqualFunc(packets, step.Packets, func(a, b magicWallOriginalPacket) bool {
					return a.Player == b.Player && bytes.Equal(a.Data, b.Data)
				}) {
					t.Errorf("step %d %s packets = %v, want %v", i, step.Action, packets, step.Packets)
				}
			}
		})
	}
}
