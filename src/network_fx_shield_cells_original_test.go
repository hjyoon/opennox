package opennox

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/client"
)

func TestShieldFXSpatialCellsOriginal492430(t *testing.T) {
	var fixture struct {
		GameExeSHA256, Dispatcher string
		Rows                      []struct {
			Input struct {
				Name                                                 string
				Connected, Cold, Missing, MoveAtScan, FailAllocation bool
				Direction                                            byte
				Code                                                 uint16
				LookupOffset                                         int
				Target                                               [2]int
				Candidates                                           [][4]int
			}
			Connections     int
			Lookups, ByCode []string
			Bounds          [4]int
			Visited         []int
			Spawn           [][3]int
			Owner           uint32
		}
	}
	raw, err := os.ReadFile("testdata/shield_fx_cells_original_492430.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		fixture.Dispatcher != "0x00492430" || len(fixture.Rows) != 16 {
		t.Fatal("unexpected original spherical shield reference")
	}
	for _, ref := range fixture.Rows {
		t.Run(ref.Input.Name, func(t *testing.T) {
			in := ref.Input
			var front client.Client
			const gridSide = 4
			front.Objs.SpatialGridSide_7122B0 = gridSide
			front.Objs.SpatialCells_7122AC = make([][]*client.Drawable, gridSide)
			for i := range front.Objs.SpatialCells_7122AC {
				front.Objs.SpatialCells_7122AC[i] = make([]*client.Drawable, gridSide)
			}
			candidateIDs := make(map[*client.Drawable]int)
			for i, row := range in.Candidates {
				x, y, typ, owner := row[0], row[1], row[2], row[3]
				candidate := &client.Drawable{TypeIDVal: uint32(typ), WorldPosition: image.Pt(x, y)}
				*candidate.ShieldTargetNetCodeWord() = uint32(owner)
				candidateIDs[candidate] = i + 1
				front.Objs.SpatialCells_7122AC[x/client.DrawableSpatialCellSize][y/client.DrawableSpatialCellSize] = candidate
			}
			target := &client.Drawable{WorldPosition: image.Pt(in.Target[0], in.Target[1])}
			shield := new(client.Drawable)
			var connections int
			var lookups, byCode []string
			var bounds [4]int
			var visited []int
			var spawn [][3]int
			packet := []byte{byte(netmsg.MSG_FX_SHIELD), byte(in.Code), byte(in.Code >> 8), in.Direction, 0xcc}
			before := slices.Clone(packet)
			var types sphericalShieldFXTypes
			if !in.Cold {
				for i, name := range sphericalShieldNames48EA70 {
					if name != "" {
						types.typeIDs_715168[i] = 100 + i
					}
				}
				types.initialized_71518C = true
			}
			hooks := shieldFXHooks48EA70{
				connected: func() bool {
					connections++
					return in.Connected
				},
				byCode: func(code uint16) *client.Drawable {
					if code != in.Code {
						t.Fatalf("target code = %#x, want %#x", code, in.Code)
					}
					if code&0x8000 == 0 {
						byCode = append(byCode, "dynamic")
					} else {
						byCode = append(byCode, "static")
					}
					if in.Missing {
						return nil
					}
					return target
				},
				lookup: func(name string) int {
					lookups = append(lookups, name)
					if index := slices.Index(sphericalShieldNames48EA70[:], name); index >= 0 {
						return 100 + index + in.LookupOffset
					}
					return 0
				},
				eachNear: func(rect image.Rectangle, visit func(*client.Drawable)) {
					bounds = [4]int{rect.Min.X, rect.Min.Y, rect.Max.X, rect.Max.Y}
					if in.MoveAtScan {
						target.WorldPosition = image.Pt(274, 203)
					}
					front.Objs.ForEachDrawableInRect_49AB00(rect, func(dr *client.Drawable) {
						visited = append(visited, candidateIDs[dr])
						visit(dr)
					})
				},
				spawn: func(typ int, pos image.Point) *client.Drawable {
					spawn = append(spawn, [3]int{typ, pos.X, pos.Y})
					if in.FailAllocation {
						return nil
					}
					return shield
				},
			}
			if n := handleShieldFXNative48EA70(packet, &types, hooks); n != 4 || !slices.Equal(packet, before) {
				t.Fatalf("shield consumed %d bytes with packet %x, want 4 and %x", n, packet, before)
			}
			if connections != ref.Connections || !slices.Equal(lookups, ref.Lookups) || !slices.Equal(byCode, ref.ByCode) {
				t.Errorf("connection, lookups and target calls = %d/%v/%v, want %d/%v/%v",
					connections, lookups, byCode, ref.Connections, ref.Lookups, ref.ByCode)
			}
			if bounds != ref.Bounds || !slices.Equal(visited, ref.Visited) {
				t.Errorf("bounds and cell occupants = %v/%v, want %v/%v", bounds, visited, ref.Bounds, ref.Visited)
			}
			if owner := *shield.ShieldTargetNetCodeWord(); !slices.Equal(spawn, ref.Spawn) || owner != ref.Owner {
				t.Errorf("allocations and owner = %v/%#x, want %v/%#x", spawn, owner, ref.Spawn, ref.Owner)
			}
		})
	}
}
