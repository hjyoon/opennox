package opennox

import (
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestWandUseConsumeCharge53F290(t *testing.T) {
	owner := new(server.Object)
	wand := new(server.Object)
	data := &server.WandUseData{Charge: 4, MaxCharge: 5, Progress: 80}
	wandUseConsumeCharge53F290(owner, wand, data)
	if data.Charge != 3 || data.Progress != 60 {
		t.Fatalf("charge/progress = %d/%d, want 3/60", data.Charge, data.Progress)
	}

	unlimited := &server.WandUseData{Charge: 7, Progress: 91}
	wandUseConsumeCharge53F290(owner, wand, unlimited)
	if unlimited.Charge != 7 || unlimited.Progress != 91 {
		t.Fatalf("unlimited charge/progress = %d/%d, want 7/91", unlimited.Charge, unlimited.Progress)
	}
}

func TestWandUse53F290AllowsMissingUseData(t *testing.T) {
	if !useProjectileWand_53F290(new(server.Object), new(server.Object)) {
		t.Fatal("missing use data result = false, want true")
	}
}

func TestProjectileWand53F290LaunchCoordinatesAndSpeed(t *testing.T) {
	s := newSpellBalanceTestServer(t, "{}\n")
	if s.Walls.InitHigh() == 0 {
		t.Fatal("initialize wall grid")
	}
	t.Cleanup(s.Walls.Free)
	if !s.Objs.Init(3) {
		t.Fatal("initialize projectile pool")
	}
	s.FreeObjectTypes()
	t.Cleanup(s.FreeObjectTypes)
	speed := 293
	if err := s.Types.ReadObjectType(&things.Thing{Name: "WandTestProjectile", Class: []things.Class{"MISSILE"}, Speed: &speed}); err != nil {
		t.Fatal(err)
	}
	s.SetFrame(200)
	owner := &server.Object{
		ObjClass: object.ClassMonster, FacingDirection: 7,
		WorldPosition: types.Ptf(342.9858, 848.6401), HorizontalVelocity: types.Ptf(0.81, -1.185),
	}
	owner.Shape.SetCircleRadius(11.84)
	data := &server.WandUseData{
		ProjectileType: uint32(s.Types.IndByID("WandTestProjectile")),
		Sound:          42, Flags: 1, Cooldown: 50, LastUsed: 100, Charge: 4, MaxCharge: 5,
	}
	wand := &server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(data)}}
	if !useProjectileWand_53F290(owner, wand) {
		t.Fatal("ready wand did not fire")
	}
	// GAME.EXE queues the center shot, +8, then -8. The pending list is reversed.
	want := []struct {
		direction server.Dir16
		velocity  [2]uint32
	}{
		{255, [2]uint32{0x4198ef95, 0xbfd13463}},
		{15, [2]uint32{0x418f29d7, 0x40acfa7f}},
		{7, [2]uint32{0x4196d2bb, 0x3ff90dfe}},
	}
	projectile := s.Objs.Pending
	for _, shot := range want {
		if projectile == nil {
			t.Fatalf("missing pending projectile for direction %d", shot.direction)
		}
		if projectile.ObjOwner != owner || projectile.FacingDirection != shot.direction || projectile.NextFacingDirection != shot.direction {
			t.Errorf("pending projectile owner=%p and directions=%d/%d, want %p and %d/%d",
				projectile.ObjOwner, projectile.FacingDirection, projectile.NextFacingDirection, owner, shot.direction, shot.direction)
		}
		pos := [2]uint32{math.Float32bits(projectile.WorldPosition.X), math.Float32bits(projectile.WorldPosition.Y)}
		if pos != [2]uint32{0x43b3b388, 0x44548a70} {
			t.Errorf("launch position = %08x, GAME.EXE = [43b3b388 44548a70]", pos)
		}
		vel := [2]uint32{math.Float32bits(projectile.HorizontalVelocity.X), math.Float32bits(projectile.HorizontalVelocity.Y)}
		if vel != shot.velocity {
			t.Errorf("direction %d velocity = %08x, GAME.EXE = %08x", shot.direction, vel, shot.velocity)
		}
		projectile = projectile.ObjNext
	}
	if projectile != nil || data.Charge != 3 || data.Progress != 60 || data.LastUsed != 200 {
		t.Fatalf("extra projectile %p or unexpected charge state %+v", projectile, data)
	}
}

func TestWandCast53F4F0PassesOriginalCursorAndFallbackTarget(t *testing.T) {
	for _, tc := range []struct {
		name           string
		selectedTarget bool
	}{
		{"selected target", true},
		{"caster fallback", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSpellBalanceTestServer(t, "TagDurationPerLevel: 12\n")
			s.spells.duration.Init(s)
			if !s.Spells.Dur.Init() {
				t.Fatal("initialize spell durations")
			}
			t.Cleanup(s.Spells.Dur.Free)
			if !s.Objs.Init(2) {
				t.Fatal("initialize caster and target pool")
			}
			s.NetSendPacketXxx = func(_ int, _ []byte, _ *server.Object, _, _ int) int { return 1 }
			s.SetFrame(200)
			owner, target := s.Objs.NewObject(&server.ObjectType{}), s.Objs.NewObject(&server.ObjectType{})
			if owner == nil || target == nil {
				t.Fatal("allocate caster and target")
			}
			owner.ObjClass, owner.ObjFlags = object.ClassPlayer, object.FlagActive
			target.ObjClass, target.ObjFlags = object.ClassMonster, object.FlagActive
			player := s.Players.ResetInd(11)
			player.Active, player.PlayerUnit = 1, owner
			player.CursorVec = image.Pt(16777219, -16777219)
			update := &server.PlayerUpdateData{Player: player}
			wantTarget := owner
			if tc.selectedTarget {
				update.CursorTarget, wantTarget = target, target
			}
			owner.UpdateData = unsafe.Pointer(update)
			data := &server.WandUseData{Spell: uint32(spell.SPELL_TAG), Charge: 4, MaxCharge: 5, Progress: 80, Cooldown: 50, LastUsed: 100}
			// The ForceWand subclass uses the original no-charge-consumption path.
			wand := &server.Object{ObjClass: object.ClassWand, ObjSubClass: 0x40000, UseData: server.UseDataPtr{Ptr: unsafe.Pointer(data)}}
			if !castSpellFromWand_53F4F0(owner, wand) {
				t.Fatal("ready wand did not attempt the cast")
			}
			record := s.Spells.Dur.ListHead_753954
			if record == nil || record.Target != wantTarget || record.Level != 4 {
				t.Fatalf("duration record %v, want target %p and level 4", record, wantTarget)
			}
			if want := types.Ptf(16777218, -16777218); record.AimPos != want {
				t.Errorf("aim position = %v, GAME.EXE = %v", record.AimPos, want)
			}
			if data.Flags&4 == 0 || data.Charge != 4 || data.Progress != 80 || data.LastUsed != 200 {
				t.Errorf("unexpected wand state after successful cast: %+v", data)
			}
		})
	}
}
