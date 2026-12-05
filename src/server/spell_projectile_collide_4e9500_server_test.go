package server

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"
)

func TestSpellProjectileReflect4E0A70OriginalSpillsAndCopies(t *testing.T) {
	// GAME.EXE uses 0x0e3f during gameplay.
	projectile := &Object{
		WorldPosition:      types.Ptf(10.25, -3.5),
		PreviousPosition:   types.Ptf(math.Float32frombits(0x7fc12345), math.Float32frombits(0x80000000)),
		NextPosition:       types.Ptf(99, 88),
		HorizontalVelocity: types.Ptf(6.5, -2.25),
		FacingDirection:    200,
	}
	other := &Object{WorldPosition: types.Ptf(-2.75, 4.25)}
	spellProjectileReflect4E0A70(projectile, other)
	if got, want := math.Float32bits(projectile.HorizontalVelocity.X), uint32(0xc0a02249); got != want {
		t.Fatalf("velocity X bits = %#08x, want %#08x", got, want)
	}
	if got, want := math.Float32bits(projectile.HorizontalVelocity.Y), uint32(0x4092c8b7); got != want {
		t.Fatalf("velocity Y bits = %#08x, want %#08x", got, want)
	}
	if projectile.FacingDirection != 72 {
		t.Fatalf("direction = %d, want 72", projectile.FacingDirection)
	}
	if math.Float32bits(projectile.NextPosition.X) != 0x7fc12345 || math.Float32bits(projectile.NextPosition.Y) != 0x80000000 {
		t.Fatalf("NewPos bits = (%#08x,%#08x)", math.Float32bits(projectile.NextPosition.X), math.Float32bits(projectile.NextPosition.Y))
	}
}

func TestSpellProjectileReflect4E0A70SignedDirectionBranch(t *testing.T) {
	projectile := &Object{FacingDirection: 0x7f80}
	spellProjectileReflect4E0A70(projectile, &Object{})
	if projectile.FacingDirection != 0x8000 {
		t.Fatalf("signed-negative direction = %#04x, want 0x8000", projectile.FacingDirection)
	}

	projectile = &Object{FacingDirection: 0xff80}
	spellProjectileReflect4E0A70(projectile, &Object{})
	if projectile.FacingDirection != 0 {
		t.Fatalf("wrapped direction = %#04x, want 0", projectile.FacingDirection)
	}
}

func TestSpellProjectileWallReflect57B810NoBinary32ProductSpill(t *testing.T) {
	tiny := math.Float32frombits(1)
	projectile := &Object{HorizontalVelocity: types.Ptf(2, -3)}
	spellProjectileWallReflect57B810(&types.Pointf{X: tiny, Y: tiny}, projectile)
	if projectile.HorizontalVelocity != (types.Pointf{X: 3, Y: -2}) {
		t.Fatalf("positive tiny normal reflection = %v, want {3 -2}", projectile.HorizontalVelocity)
	}

	projectile.HorizontalVelocity = types.Ptf(math.Float32frombits(0x7fc12345), math.Float32frombits(0x80000000))
	spellProjectileWallReflect57B810(&types.Pointf{X: 1, Y: -1}, projectile)
	if math.Float32bits(projectile.HorizontalVelocity.X) != 0x80000000 || math.Float32bits(projectile.HorizontalVelocity.Y) != 0x7fc12345 {
		t.Fatalf("swap bits = (%#08x,%#08x)", math.Float32bits(projectile.HorizontalVelocity.X), math.Float32bits(projectile.HorizontalVelocity.Y))
	}

	projectile.HorizontalVelocity = types.Ptf(7, -11)
	spellProjectileWallReflect57B810(&types.Pointf{X: math.Float32frombits(0x7fc00001), Y: 1}, projectile)
	if projectile.HorizontalVelocity != (types.Pointf{X: -11, Y: 7}) {
		t.Fatalf("unordered normal reflection = %v, want {-11 7}", projectile.HorizontalVelocity)
	}
}

func TestSpellProjectileInversionNative4FA4F0(t *testing.T) {
	var inversionMarker, wrongMarker byte
	inversion := unsafe.Pointer(&inversionMarker)
	weak := &ModifierEff{DefendCollide: ModifierEffFnc{Callback: inversion, IntArg: 0}}
	wrong := &ModifierEff{DefendCollide: ModifierEffFnc{Callback: unsafe.Pointer(&wrongMarker), IntArg: 9}}
	strong := &ModifierEff{DefendCollide: ModifierEffFnc{Callback: inversion, IntArg: 2}}
	firstData := &ModifierInitData{Modifiers: [4]*ModifierEff{nil, nil, weak, wrong}}
	secondData := &ModifierInitData{Modifiers: [4]*ModifierEff{nil, nil, strong}}
	second := &Object{ObjFlags: 0x100, ObjClass: 0x1000, InitData: unsafe.Pointer(secondData)}
	first := &Object{ObjFlags: 0x100, ObjClass: 0x10000000, InitData: unsafe.Pointer(firstData), InvNextItem: second}
	target := &Object{InvFirstItem: first}
	projectile := &Object{}
	if got := spellProjectileInversionNative4FA4F0(target, projectile, inversion); got != 1 {
		t.Fatalf("native inversion = %d, want 1", got)
	}
	strong.DefendCollide.IntArg = math.MinInt32
	if got := spellProjectileInversionNative4FA4F0(target, projectile, inversion); got != 0 {
		t.Fatalf("negative inversion = %d, want 0", got)
	}
}

func TestSpellProjectileCollideNative4E9500GreatSwordAndAccept(t *testing.T) {
	owner := &Object{}
	source := &Object{}
	player := &Player{WeaponEquip: 0x400}
	playerUpdate := &PlayerUpdateData{State: PlayerState13, Player: player}
	other := &Object{ObjClass: 4, FacingDirection: 17, UpdateData: unsafe.Pointer(playerUpdate)}
	update := &SpellProjectileUpdateData{Owner: owner, Target: other, Source: source, SpellID: 31, Level: 7}
	projectile := &Object{
		WorldPosition:      types.Ptf(3, 4),
		PreviousPosition:   types.Ptf(8, 9),
		HorizontalVelocity: types.Ptf(1, 2),
		FacingDirection:    250,
		UpdateData:         unsafe.Pointer(update),
	}
	events := make([]string, 0, 16)
	spellProjectileCollideNative4E9500(projectile, other, nil, spellProjectileNativeDeps4E9500{
		runtime: SpellProjectileCollideRuntime4E9500{
			CheckDirection: func(first types.Pointf, direction int16, second types.Pointf) int32 {
				events = append(events, "direction")
				if first != other.WorldPosition || direction != int16(other.FacingDirection) || second != projectile.PreviousPosition {
					t.Fatalf("direction args = (%v,%d,%v)", first, direction, second)
				}
				return 1
			},
			ChangeOwner: func(gotProjectile, gotOther *Object) {
				events = append(events, "owner")
				if gotProjectile != projectile || gotOther != other {
					t.Fatal("wrong owner arguments")
				}
			},
			SetPlayerState: func(obj *Object, state PlayerState) bool {
				events = append(events, "state")
				playerUpdate.State = state
				return true
			},
			SpellAccept: func(spellID spell.ID, gotSource, gotOwner, gotProjectile *Object, arg *SpellAcceptArg, level int) bool {
				events = append(events, "accept")
				if spellID != 31 || gotSource != source || gotOwner != owner || gotProjectile != projectile || arg.Obj != other || arg.Pos != (types.Pointf{}) || level != 7 {
					t.Fatalf("spell args = (%d,%p,%p,%p,%v,%d)", spellID, gotSource, gotOwner, gotProjectile, *arg, level)
				}
				return false
			},
			DelayedDelete: func(obj *Object) {
				events = append(events, "delete")
				if obj != projectile {
					t.Fatal("wrong deleted object")
				}
			},
		},
		randomInt: func(minimum, maximum int32) int32 {
			events = append(events, "random")
			if minimum != 18 || maximum != 20 {
				t.Fatalf("random bounds = %d..%d", minimum, maximum)
			}
			return 18
		},
		playerAnimFrames: func(action int32) (int32, int32) {
			events = append(events, "frames")
			if action != 48 {
				t.Fatalf("action = %d, want 48", action)
			}
			return 11, 15
		},
		audio: func(id uint32, obj *Object) {
			events = append(events, "audio")
			if id != 890 || obj != other {
				t.Fatalf("audio = (%d,%p)", id, obj)
			}
		},
	})
	want := []string{"direction", "random", "audio", "owner", "state", "frames", "accept", "delete"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	if playerUpdate.State != PlayerState18 || playerUpdate.AnimationFrame != 10 {
		t.Fatalf("state/frame = %d/%d, want 18/10", playerUpdate.State, playerUpdate.AnimationFrame)
	}
	if projectile.FacingDirection != 122 || projectile.NextPosition != projectile.PreviousPosition {
		t.Fatalf("projectile direction/NewPos = %d/%v", projectile.FacingDirection, projectile.NextPosition)
	}
}
