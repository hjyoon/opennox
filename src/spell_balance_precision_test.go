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
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestInstantSpellBalanceUsesOriginalStore(t *testing.T) {
	s := NewServer(nil, nil, strman.New())
	t.Cleanup(s.Close)
	oldServer, oldGetServer, oldWallFlag := noxServer, legacy.GetServer, wallDamageEnabled_5B8198
	noxServer, legacy.GetServer = s, func() legacy.Server { return s }
	t.Cleanup(func() {
		noxServer, legacy.GetServer, wallDamageEnabled_5B8198 = oldServer, oldGetServer, oldWallFlag
	})
	oldFlags := noxflags.GetGame()
	noxflags.UnsetGame(oldFlags)
	noxflags.SetGame(noxflags.GameModeArena)
	t.Cleanup(func() {
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(oldFlags)
	})
	dir, oldData := t.TempDir(), datapath.Data()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	overrides := []byte(`LesserHealAmount: 2.99999999
DeathRayDamage: 16777219
DeathRayInRadius: 4.99999999
DeathRayOutRadius: 10.99999999
`)
	if err := os.WriteFile(filepath.Join(dir, "gamedata.yml"), overrides, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Balance.Read(); err != nil {
		t.Fatal(err)
	}

	t.Run("Lesser Heal", func(t *testing.T) {
		unit := &server.Object{ObjClass: object.ClassSimple, HealthData: &server.HealthData{Cur: 20, Max: 100}}
		arg := &server.SpellAcceptArg{Obj: unit}
		// GAME.EXE 00419C94 stores 0x403fffff and 0052DE08 converts it to 2.
		if result := s.spellAcceptInstant4FD400(spell.SPELL_LESSER_HEAL, nil, nil, nil, arg, 3); result != 1 || unit.HealthData.Cur != 22 {
			t.Fatalf("Lesser Heal result=%d HP=%d want=22", result, unit.HealthData.Cur)
		}
	})

	t.Run("Death Ray", func(t *testing.T) {
		if !s.Objs.InitHigh(6) || s.Walls.InitHigh() == 0 {
			t.Fatal("native object/wall allocation")
		}
		t.Cleanup(s.Objs.FreeObjects)
		t.Cleanup(s.Walls.Free)
		s.Map.Init()
		t.Cleanup(s.Map.Free)
		caster := s.Objs.NewObject(&server.ObjectType{})
		caster.WorldPosition = types.Ptf(80, 100)
		center := types.Ptf(100, 100)
		callback := unsafe.Pointer(new(byte))
		hits := make(map[float32]int32)
		server.RegisterObjectDamageGo(fmt.Sprintf("DeathRayBalanceFixture52D1E0/%p", callback), callback,
			func(target, source, weapon *server.Object, amount int32, kind object.DamageType) bool {
				if source != caster || weapon != nil || kind != object.DamageZapRay {
					t.Fatal("wrong Death Ray callback arguments")
				}
				distance := target.WorldPosition.X - center.X
				if _, seen := hits[distance]; seen {
					t.Fatalf("duplicate Death Ray hit at %g", distance)
				}
				hits[distance] = amount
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
		// GAME.EXE 00419C94 and 004E2700 produced these exact hits. At 11,
		// the target is just outside the outer binary32 radius.
		want := map[float32]int32{0: 16777218, 5: 16777216}
		arg := &server.SpellAcceptArg{Pos: center}
		if result := s.spellAcceptInstant4FD400(spell.SPELL_DEATH_RAY, nil, caster, caster, arg, 3); result != 1 || !maps.Equal(hits, want) {
			t.Fatalf("Death Ray result=%d hits=%v want=%v", result, hits, want)
		}
	})
}
