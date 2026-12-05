package opennox

import (
	"fmt"
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

func e2ePlayerThrownWeaponType(item string) (string, object.WeaponClass, bool) {
	switch item {
	case "FanChakram":
		return "FanChakramInMotion", object.WeaponShuriken, true
	case "RoundChakram":
		return "RoundChakramInMotion", object.WeaponChakram, true
	default:
		return "", 0, false
	}
}

type e2ePlayerThrownWeaponFixture struct {
	item, projectileType string
	flag                 object.WeaponClass
	unit, weapon, target *server.Object
	projectile           *server.Object
	projectileWire       uint32
	projectileScriptID   int32
	original             types.Pointf
	frame, attackFrame   uint32
	charge               uint8
	health               uint16
	lastLog              uint32
	hitHealth            uint16
}

func (f *e2ePlayerThrownWeaponFixture) currentCharge() uint8 {
	// The reusable RoundChakram has no ammo-use record. Only Shuriken's
	// stock record is meaningful here; do not require or invent one for Round.
	if f.flag != object.WeaponShuriken {
		return 0
	}
	return (*server.AmmoUseData)(f.weapon.UseData.Ptr).RemainingCharges
}

func (f *e2ePlayerThrownWeaponFixture) prepare() {
	f.unit = noxServer.Players.HostUnit()
	if f.unit == nil || f.unit.ControllingPlayer() == nil || f.unit.ControllingPlayer().PlayerClass() != player.Warrior {
		e2eError(fmt.Errorf("player thrown weapon requires a live Warrior"))
		return
	}
	f.weapon = f.unit.UpdateDataPlayer().EquippedWeapon
	if f.weapon == nil || f.weapon.ObjectTypeC().ID() != f.item || !f.weapon.Flags().Has(object.FlagEquipped) ||
		f.unit.ControllingPlayer().WeaponEquip&uint32(f.flag) == 0 || f.weapon.InvHolder != f.unit {
		e2eError(fmt.Errorf("%s was not equipped by actual inventory input: weapon=%p equip=%#x", f.item, f.weapon, f.unit.ControllingPlayer().WeaponEquip))
		return
	}
	if f.weapon.InitData == nil || f.flag == object.WeaponShuriken && f.weapon.UseData.Ptr == nil {
		e2eError(fmt.Errorf("%s lacks initialized stock ammo/modifiers", f.item))
		return
	}
	f.charge = f.currentCharge()
	f.original = f.unit.WorldPosition
	origin, direction, err := e2eWarriorAbilityArena(f.original, f.unit.Shape.Circle.Radius+4, func(from, to types.Pointf) bool {
		return e2eWarriorLaneClear(f.unit, from, to)
	})
	if err != nil {
		e2eError(err)
		return
	}
	asObjectS(f.unit).SetPos(origin)
	f.unit.HorizontalVelocity, f.unit.MovementForce, f.unit.ExternalAccel = types.Pointf{}, types.Pointf{}, types.Pointf{}
	f.target = noxServer.NewObjectByTypeID("Troll")
	if f.target == nil {
		e2eError(fmt.Errorf("player thrown weapon has no stock Troll target"))
		return
	}
	noxServer.CreateObjectAt(f.target, nil, origin.Add(direction.Mul(112)))
	noxServer.ObjectsAddPending()
	if f.target.HealthData == nil || f.target.UpdateData == nil || f.target.Damage == nil {
		e2eError(fmt.Errorf("player thrown weapon target not initialized"))
		return
	}
	// Placement, durability and ordinary waiting AI are fixture setup only.
	// Neither attack state, ammo, ownership, projectile nor damage is injected.
	asObjectS(f.target).SetMaxHealth(2000)
	f.target.UpdateDataMonster().SetAggression(0)
	f.target.ClearActionStack()
	f.target.MonsterPushAction(ai.ACTION_WAIT, noxServer.Frame()+250000)
	f.health = f.target.HealthData.Cur
	if unsafe.Sizeof(uintptr(0)) == 8 {
		pointers := []unsafe.Pointer{unsafe.Pointer(f.unit), unsafe.Pointer(f.weapon), f.unit.UpdateData}
		if f.flag == object.WeaponShuriken {
			pointers = append(pointers, f.weapon.UseData.Ptr)
		}
		for _, ptr := range pointers {
			if uintptr(ptr) <= math.MaxUint32 {
				e2eError(fmt.Errorf("player throw native fixture pointer below 4 GiB: %p", ptr))
				return
			}
		}
	}
	e2eLog.Printf("PLAYER THROW PREPARED: item=%s unit=%p weapon=%p equip=%#x flags=%#x charge=%d target=%s health=%d", f.item,
		f.unit, f.weapon, f.unit.ControllingPlayer().WeaponEquip, uint32(f.weapon.ObjFlags), f.charge, f.target.ObjectTypeC().ID(), f.health)
}

func (f *e2ePlayerThrownWeaponFixture) observeLaunch() bool {
	now := noxServer.Frame()
	for _, obj := range noxServer.Objs.AllObjects() {
		if obj.ObjOwner == f.unit && obj.ObjectTypeC().ID() == f.projectileType && !obj.Flags().Has(object.FlagDestroyed) {
			f.projectile, f.projectileWire, f.projectileScriptID = obj, obj.NetCode, obj.ScriptIDVal
			if f.flag == object.WeaponShuriken && (f.charge == 0 || f.currentCharge() != f.charge-1 || f.weapon.InvHolder != f.unit) {
				e2eError(fmt.Errorf("shuriken launch did not consume exactly one charge: %d->%d holder=%p", f.charge, f.currentCharge(), f.weapon.InvHolder))
			}
			if f.flag == object.WeaponChakram && f.weapon.InvHolder != obj {
				e2eError(fmt.Errorf("chakram launch did not transfer the weapon to its projectile: holder=%p projectile=%p", f.weapon.InvHolder, obj))
			}
			e2eLog.Printf("PLAYER THROW LAUNCHED: item=%s projectile=%p owner=%p pos=%v velocity=%v elapsed=%d", f.item,
				obj, obj.ObjOwner, obj.WorldPosition, obj.HorizontalVelocity, now-f.frame)
			return true
		}
	}
	if f.lastLog == 0 || now-f.lastLog >= 10 {
		f.lastLog = now
		update := f.unit.UpdateDataPlayer()
		e2eLog.Printf("PLAYER THROW WAIT: item=%s elapsed=%d state=%d attack-frame=%d->%d anim-frame=%d deadline=%d equipped=%p equip=%#x charge=%d->%d target-health=%d->%d stamina=%d",
			f.item, now-f.frame, update.State, f.attackFrame, f.unit.StateFrame, update.AnimationFrame, update.NextAttackFrame, update.EquippedWeapon,
			f.unit.ControllingPlayer().WeaponEquip, f.charge, f.currentCharge(), f.health, f.target.HealthData.Cur, update.Stamina)
	}
	return false
}

func (f *e2ePlayerThrownWeaponFixture) projectileInWorld() bool {
	// A naturally deleted projectile may have a reused allocator address.
	// Only inspect live objects and match both wire and script identities.
	for _, obj := range noxServer.Objs.AllObjects() {
		if obj == f.projectile && obj.NetCode == f.projectileWire && obj.ScriptIDVal == f.projectileScriptID {
			return true
		}
	}
	return false
}

func (f *e2ePlayerThrownWeaponFixture) observeHit() bool {
	if !e2eObjectInWorld(f.target) || f.target.HealthData == nil || f.target.HealthData.Cur == 0 {
		e2eError(fmt.Errorf("%s durable target disappeared before hit verification", f.item))
		return true
	}
	if f.target.HealthData.Cur < f.health {
		f.hitHealth = f.target.HealthData.Cur
		e2eLog.Printf("PLAYER THROW HIT: item=%s health=%d->%d damage=%d elapsed=%d projectile-live=%t", f.item,
			f.health, f.hitHealth, f.health-f.hitHealth, noxServer.Frame()-f.frame, f.projectileInWorld())
		return true
	}
	if f.lastLog == 0 || noxServer.Frame()-f.lastLog >= 10 {
		f.lastLog = noxServer.Frame()
		e2eLog.Printf("PLAYER THROW HIT WAIT: item=%s elapsed=%d target-health=%d projectile-live=%t", f.item,
			noxServer.Frame()-f.frame, f.target.HealthData.Cur, f.projectileInWorld())
	}
	return false
}

func (f *e2ePlayerThrownWeaponFixture) observeCompletion() bool {
	if f.projectileInWorld() {
		return false
	}
	update := f.unit.UpdateDataPlayer()
	if f.weapon.InvHolder != f.unit || update.EquippedWeapon != f.weapon || !f.weapon.Flags().Has(object.FlagEquipped) ||
		f.unit.ControllingPlayer().WeaponEquip&uint32(f.flag) == 0 || update.State == server.PlayerStateAttack {
		return false
	}
	if f.flag == object.WeaponShuriken && f.currentCharge() != f.charge-1 {
		e2eError(fmt.Errorf("shuriken completion changed charges: %d->%d", f.charge, f.currentCharge()))
	}
	e2eLog.Printf("PLAYER THROW COMPLETED: item=%s weapon=%p holder=%p equipped=%p equip=%#x charge=%d->%d elapsed=%d target-health=%d->%d",
		f.item, f.weapon, f.weapon.InvHolder, update.EquippedWeapon, f.unit.ControllingPlayer().WeaponEquip, f.charge,
		f.currentCharge(), noxServer.Frame()-f.frame, f.health, f.hitHealth)
	return true
}

// CheckPlayerThrownWeapon asserts launch, natural damage and completion.
// A timeout is a regression result, not a passing "unsupported" fallback.
// The scenario grants stock inventory and equips through actual UI input;
// this action observes real mouse/button -> network -> player attack -> world.
// Chakram must return and re-equip the original weapon; Shuriken must disappear
// without consuming another charge. No projectile or result is injected.
func (sc *e2eScenario) CheckPlayerThrownWeapon(item, name string) {
	projectileType, flag, ok := e2ePlayerThrownWeaponType(item)
	if !ok {
		e2eError(fmt.Errorf("unknown player thrown weapon %q", item))
		return
	}
	f := &e2ePlayerThrownWeaponFixture{item: item, projectileType: projectileType, flag: flag}
	sc.addWhen(0, name+" prepare", 1200, func() bool {
		return noxServer.Players.HostUnit() != nil && noxClient.ClientPlayerUnit() != nil && nox_client_isConnected()
	}, f.prepare)
	sc.Wait(12, name+" publish target and player placement")
	sc.add(0, name+" actual attack button", func() {
		f.frame, f.attackFrame = noxServer.Frame(), f.unit.StateFrame
		mouse := noxClient.Viewport().ToScreenPos(image.Pt(int(f.target.WorldPosition.X), int(f.target.WorldPosition.Y)))
		e2eQueueInput(&seat.MouseMoveEvent{Pos: mouse}, &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
		e2eLog.Printf("PLAYER THROW INPUT: item=%s frame=%d target=%v mouse=%v", f.item, f.frame, f.target.WorldPosition, mouse)
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
	sc.addWhen(1, name+" actual projectile launch", 90, f.observeLaunch, func() {})
	sc.Screen(name + " launched")
	sc.addWhen(0, name+" actual target damage", 120, f.observeHit, func() {})
	sc.Screen(name + " hit")
	sc.addWhen(0, name+" natural projectile completion and equipment", 360, f.observeCompletion, func() {})
	sc.Screen(name + " completed")
	sc.add(0, name+" cleanup fixture", func() {
		noxServer.DelayedDelete(f.target)
		asObjectS(f.unit).SetPos(f.original)
	})
}
