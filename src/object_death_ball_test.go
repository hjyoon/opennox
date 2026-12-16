package opennox

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestDeathBallUpdateOriginalAgeAndRadius53D080(t *testing.T) {
	s := NewServer(nil, nil, strman.New())
	t.Cleanup(s.Close)
	oldServer := noxServer
	noxServer = s
	t.Cleanup(func() { noxServer = oldServer })
	s.SetTickRate(30)
	if !s.Objs.InitHigh(12) || s.Walls.InitHigh() == 0 {
		t.Fatal("Death Ball test map allocation")
	}
	t.Cleanup(s.Walls.Free)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	oldWallFlag := wallDamageEnabled_5B8198
	t.Cleanup(func() { wallDamageEnabled_5B8198 = oldWallFlag })

	dir, oldData := t.TempDir(), datapath.Data()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	overrides := []byte(`DeathBallInRadius: 4.99999999
DeathBallOutRadius: 10.99999999
DeathBallNearbyDamage: 16777219
`)
	if err := os.WriteFile(filepath.Join(dir, "gamedata.yml"), overrides, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Balance.Read(); err != nil {
		t.Fatal(err)
	}

	center := types.Ptf(100, 100)
	damageTaken := make(map[float32]int32)
	var ball *server.Object
	callback := unsafe.Pointer(new(byte))
	server.RegisterObjectDamageGo(fmt.Sprintf("DeathBallUpdateFixture53D080/%p", callback), callback,
		func(target, source, weapon *server.Object, damage int32, kind object.DamageType) bool {
			if source != ball || weapon != nil || kind != object.DamageCrush {
				t.Fatal("Death Ball damage changed its source or type")
			}
			damageTaken[target.WorldPosition.X-center.X] = damage
			return true
		})
	for _, distance := range []float32{0, 5, 11} {
		target := s.Objs.NewObject(&server.ObjectType{})
		target.ObjClass, target.ObjFlags, target.Damage = object.ClassSimple, object.FlagActive, callback
		target.Shape.Kind = server.ShapeKindCircle
		target.Shape.Circle.Radius, target.Shape.Circle.RadiusSquared = 1, 1
		target.WorldPosition = center.Add(types.Ptf(distance, 0))
		target.NextPosition = target.WorldPosition
		s.Map.AddObjectToIndex(target)
	}

	// Captured at 0053D080 with the original startup mode and a 30 Hz clock.
	for _, tc := range []struct {
		name         string
		frame, start uint32
		hit, expired bool
	}{
		{"negative age", 100, 101, false, false},
		{"signed minimum", 100, 0x80000064, false, false},
		{"tenth frame", 100, 90, false, false},
		{"first damage frame", 100, 89, true, false},
		{"last active frame", 120, 0, true, false},
		{"first expired frame", 130, 9, true, true},
		{"clock wrap", 10, 0xfffffffa, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clear(damageTaken)
			ball = s.Objs.NewObject(&server.ObjectType{})
			ball.ObjClass, ball.ObjFlags = object.ClassMissile, object.FlagActive
			ball.WorldPosition, ball.LifetimeStartFrame = center, tc.start
			s.SetFrame(tc.frame)
			updateDeathBall_53D080(ball)
			want := map[float32]int32{}
			if tc.hit {
				want = map[float32]int32{0: 16777218, 5: 16777216}
			}
			if !maps.Equal(damageTaken, want) || ball.Flags().Has(object.FlagDestroyed) != tc.expired {
				t.Fatalf("hits=%v want=%v expired=%t want=%t", damageTaken, want,
					ball.Flags().Has(object.FlagDestroyed), tc.expired)
			}
			if tc.expired && (s.Objs.PendingDeletionList != ball || ball.DeletionMarkedFrame != tc.frame) {
				t.Fatal("the expired Death Ball was not queued on the current frame")
			}
		})
	}
}
