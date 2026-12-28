package opennox

import (
	"encoding/json"
	"math"
	"os"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestMapSpringMotionOriginal_5113A0(t *testing.T) {
	data, err := os.ReadFile("testdata/spring_original_5113a0.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Original         string `json:"original_sha256"`
		Control          uint16
		Creation, Update string
		Rows             []struct {
			Name                       string
			Mode                       uint32
			World, Next, Accel         [2][2]uint32
			Masses                     [2]uint32
			Destroyed, Removed         bool
			Initial, Measured, Applied uint32
			Queue                      int
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Original != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		fixture.Control != 0x0e3f || fixture.Creation != "00511590" || fixture.Update != "005113A0" || len(fixture.Rows) != 62 {
		t.Fatal("unexpected original spring fixture")
	}
	world := server.NewHigh(nil, nil, nil)
	t.Cleanup(world.Close)
	if !world.Objs.InitHigh(2) {
		t.Fatal("initialize spring objects")
	}
	units := [2]*server.Object{world.Objs.NewObject(&server.ObjectType{}), world.Objs.NewObject(&server.ObjectType{})}
	if units[0] == nil || units[1] == nil {
		t.Fatal("allocate spring objects")
	}
	units[0].Extent, units[1].Extent = 842, 911
	units[0].ObjNext = units[1]
	world.Objs.SetObjects(units[0])
	world.Map.Debug.Add("spring", "842 911")
	engine := &Server{Server: world}
	springs := &engine.springs
	point := func(words [2]uint32) types.Pointf {
		return types.Ptf(math.Float32frombits(words[0]), math.Float32frombits(words[1]))
	}
	for _, row := range fixture.Rows {
		t.Run(row.Name, func(t *testing.T) {
			for i, unit := range units {
				unit.WorldPosition = point(row.World[i])
				unit.NextPosition = point(row.Next[i])
				unit.ExternalAccel = types.Pointf{}
				unit.Mass = math.Float32frombits(row.Masses[i])
				unit.ObjFlags = object.FlagActive
				unit.Update = unit.CObj() // Enqueue tests the pointer for presence only.
			}
			t.Cleanup(func() {
				for !world.PendingCollisions.Empty() {
					world.PendingCollisions.Pop()
				}
			})
			springs.Reset()
			engine.applyMapDebugObjects_4D1CBF()
			spring := springs.head
			if spring == nil {
				t.Fatal("create map spring")
			}
			if rest, current, applied := math.Float32bits(spring.restLength), math.Float32bits(spring.currentLength), math.Float32bits(spring.lastAppliedLength); rest != row.Initial || current != row.Initial || applied != row.Initial || spring.modeFlags != 1 || spring.stiffness != 60 || spring.breakDistance != 256 {
				t.Errorf("initial spring state = %08x/%08x/%08x flags=%x; want %08x in each length and bit 0 set", rest, current, applied, spring.modeFlags, row.Initial)
			}
			spring.modeFlags = row.Mode
			if row.Destroyed {
				units[1].ObjFlags |= object.FlagDestroyed
			}
			springs.updateMapSprings_5113A0()
			if (springs.head == nil) != row.Removed {
				t.Errorf("spring removed = %v, want %v", springs.head == nil, row.Removed)
			}
			if !row.Removed && springs.head != nil {
				if measured, applied := math.Float32bits(spring.currentLength), math.Float32bits(spring.lastAppliedLength); measured != row.Measured || applied != row.Applied {
					t.Errorf("measured/applied lengths = %08x/%08x, want %08x/%08x", measured, applied, row.Measured, row.Applied)
				}
			}
			if row.Queue < 0 {
				if !world.PendingCollisions.Empty() {
					t.Error("unexpected collision wake")
				}
			} else {
				for i, unit := range units {
					if world.PendingCollisions.Empty() || world.PendingCollisions.Pop() != unit {
						t.Fatalf("collision wake %d did not visit its endpoint", i)
					}
				}
				if !world.PendingCollisions.Empty() {
					t.Error("unexpected additional collision wake")
				}
			}
			for i, unit := range units {
				for j, got := range [...]float32{unit.ExternalAccel.X, unit.ExternalAccel.Y} {
					want := row.Accel[i][j]
					// NaN sign and payload may differ with architecture.
					if math.Float32bits(got) != want && !(math.IsNaN(float64(got)) && math.IsNaN(float64(math.Float32frombits(want)))) {
						t.Errorf("endpoint %d acceleration[%d] = %08x, want %08x", i, j, math.Float32bits(got), want)
					}
				}
			}
		})
	}
}
