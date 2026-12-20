//go:build cgo

package legacy

import (
	"fmt"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerAttackNPC538960CompleteFrameCycle(t *testing.T) {
	for _, weaponKind := range []struct {
		name      string
		flag      object.WeaponClass
		class     object.Class
		animation int
	}{
		{"Sword", object.WeaponSword, object.ClassWeapon, 27},
		{"LongSword", object.WeaponLongSword, object.ClassWeapon, 28},
		{"StaffWooden", object.WeaponStaff, object.ClassWand, 29},
	} {
		for _, duration := range []int{0, 2} {
			t.Run(fmt.Sprintf("%s/duration-%d", weaponKind.name, duration), func(t *testing.T) {
				srv := server.NewHigh(nil, nil, strman.New())
				t.Cleanup(srv.Close)
				srv.Map.Init()
				t.Cleanup(srv.Map.Free)
				bridge := &playerAttackLegacyServer538960{srv: srv}
				oldServer, oldFrames := GetServer, playerAnimFrames4F9F90
				GetServer = func() Server { return bridge }
				playerAnimFrames4F9F90 = func(animation int) (int, int) {
					if animation != weaponKind.animation {
						t.Fatalf("animation=%d want=%d", animation, weaponKind.animation)
					}
					return 6, duration
				}
				t.Cleanup(func() { GetServer, playerAnimFrames4F9F90 = oldServer, oldFrames })
				unit := &server.Object{ObjClass: object.ClassMonster, ObjSubClass: object.SubClass(object.MonsterNPC), WorldPosition: types.Ptf(321, 654)}
				unit.Shape.Kind, unit.Shape.Circle.Radius = server.ShapeKindCircle, 5
				update := &server.MonsterUpdateData{NPCStrength: 37, WeaponEquipFlags: uint32(weaponKind.flag), SpellFlags: [server.SpellsMax]uint32{spell.SPELL_SUMMON_ZOMBIE: 0xdeadbeef}, UnarmedAttackAnimationWord: 0x99aabbcc}
				weapon := &server.Object{TypeInd: 0x1234, ObjClass: weaponKind.class, ObjSubClass: object.SubClass(weaponKind.flag), ObjFlags: object.FlagEquipped, InvHolder: unit}
				modifier := &server.Modifier{TypeInd: uint32(weapon.TypeInd), RequiredStrength: 20, DamageCoefficientOrArmor: 1.5, Range: 40, MinimumDamage: 10}
				unit.UpdateData, unit.InvFirstItem = unsafe.Pointer(update), weapon
				srv.Modif.WeaponDefinitions_611C64 = modifier
				var pin runtime.Pinner
				for _, p := range []unsafe.Pointer{unsafe.Pointer(unit), unsafe.Pointer(update), unsafe.Pointer(weapon), unsafe.Pointer(modifier)} {
					pin.Pin(p)
				}
				defer pin.Unpin()
				step := uint32(duration + 1)
				for cycle := uint32(0); cycle < 3; cycle++ {
					unit.StateFrame, update.AnimationFrame = 100+cycle*100, 0
					beforeHits := bridge.wallDamageCalls
					for tick := uint32(0); tick <= 6*step; tick++ {
						srv.SetFrame(unit.StateFrame + tick)
						wantFrame, wantResult := uint8(min(tick/step, 5)), 1
						if tick >= 6*step {
							wantResult = 0
						}
						// Repeated updates within one frame must not repeat the
						// midpoint hit; the byte also feeds NPC network packets.
						for repeat := 0; repeat < 2; repeat++ {
							got := playerAttackNativeEntry538960(unit)
							if got != wantResult || update.AnimationFrame != wantFrame || update.SpellFlags[spell.SPELL_SUMMON_ZOMBIE] != 0xdeadbeef || update.UnarmedAttackAnimationWord != 0x99aabbcc {
								t.Fatalf("cycle=%d tick=%d repeat=%d result=%d frame=%d unrelated=%#x animation=%#x want=%d/%d/unchanged", cycle, tick, repeat, got, update.AnimationFrame, update.SpellFlags[spell.SPELL_SUMMON_ZOMBIE], update.UnarmedAttackAnimationWord, wantResult, wantFrame)
							}
						}
					}
					if bridge.wallDamageCalls != beforeHits+1 || bridge.wallDamageAttacker != weapon {
						t.Fatalf("cycle %d hits=%d want exactly one", cycle, bridge.wallDamageCalls-beforeHits)
					}
				}
			})
		}
	}
}
