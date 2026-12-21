package opennox

import (
	_ "embed"
	"encoding/json"
	"image"
	"math"
	"slices"
	"testing"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 004FFA90 with the original x87 control word 0x0E3F. The native
// trace and wall-placement boundaries record cell, direction, and expiry.
//
//go:embed testdata/magic_wall_cast_grid_original.json
var magicWallCastGridOriginal []byte

func TestMagicWallCastGridAgainstGAMEEXE(t *testing.T) {
	var cases []struct {
		Name        string
		Origin, Aim [2]uint32
		Level       uint32
		Blocked     [][2]int
		Placed      [][3]int
		Result      int
		Expires     uint32
	}
	if err := json.Unmarshal(magicWallCastGridOriginal, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 18 {
		t.Fatalf("native casts = %d, want 18", len(cases))
	}
	s, sp := newMagicWallFixtureServer(t)
	s.SetTickRate(30)
	s.SetFrame(245)
	// The blocking fixture wall passes the initial spell ray trace. Segment
	// placement still recognizes a breakable wall and stops that side.
	s.Walls.DefinitionSlot_410D40(4).Flags = 0x02

	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			s.Walls.Reset()
			sp.resetMagicWallPoolForMap_4FF790()
			for _, cell := range sample.Blocked {
				w := s.Walls.CreateAtGrid(image.Pt(cell[0], cell[1]))
				if w == nil {
					t.Fatalf("cannot create blocking fixture wall at %v", cell)
				}
				w.TileIndex, w.WallFlags = 4, wall.FlagBreakable
			}
			duration := &server.DurSpell{
				Spell:           uint32(spell.SPELL_WALL),
				Level:           sample.Level,
				Caster:          new(server.Object),
				CastOrigin:      types.Ptf(math.Float32frombits(sample.Origin[0]), math.Float32frombits(sample.Origin[1])),
				AimPos:          types.Ptf(math.Float32frombits(sample.Aim[0]), math.Float32frombits(sample.Aim[1])),
				ExpirationFrame: 781,
			}
			if got := sp.Create(duration); got != sample.Result || duration.ExpirationFrame != sample.Expires {
				t.Errorf("cast result/expiry = %d/%d, want %d/%d", got, duration.ExpirationFrame, sample.Result, sample.Expires)
			}
			var placed [][3]int
			for record := sp.activeMagicWalls_75396C; record != nil; record = record.Next {
				w := record.Wall
				placed = append(placed, [3]int{int(w.GridX), int(w.GridY), int(w.Direction)})
			}
			slices.Reverse(placed)
			if !slices.Equal(placed, sample.Placed) {
				t.Errorf("created wall segments = %v, want %v", placed, sample.Placed)
			}
		})
	}
}
