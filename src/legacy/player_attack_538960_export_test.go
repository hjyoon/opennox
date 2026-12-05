package legacy

import (
	"fmt"
	"image"
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type playerAttackLegacyServer538960 struct {
	Server
	srv                *server.Server
	wallDamageCalls    int
	wallDamageAttacker *server.Object
}

func (s *playerAttackLegacyServer538960) S() *server.Server {
	return s.srv
}

func (s *playerAttackLegacyServer538960) DamageWallsInArea_534FC0(
	_ image.Rectangle, _ types.Pointf, _ float32, _ int, _ object.DamageType, who *server.Object,
) bool {
	s.wallDamageCalls++
	s.wallDamageAttacker = who
	return false
}

func TestPlayerAttackExport538960KeepsNativePointerWidth(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("native-width routing regression applies to 64-bit builds")
	}

	// Keep this object in Go-managed memory. On 64-bit Linux the legacy C heap
	// may sit below 4 GiB because the test binary is non-PIE, while the Go heap
	// still exercises the native high half on every supported 64-bit host. All
	// pointer fields remain nil, so passing it for the duration of this CGo call
	// does not retain a Go pointer in C memory.
	unit := new(server.Object)
	if pointer := uintptr(unsafe.Pointer(unit)); pointer <= math.MaxUint32 {
		t.Fatalf("unit pointer = %p, want address above the ABI32 range", unit)
	}

	// An object without player update data is deliberately used here. The
	// native entry rejects it safely; the decompiled ABI32 body would truncate
	// the pointer before reading the original +748 update-data slot.
	if got := UpdateWeaponAttack_538960(unit); got != 0 {
		t.Fatalf("player attack result = %d, want 0 for missing update data", got)
	}
	runtime.KeepAlive(unit)
}

func TestPlayerAttackExport538960KeepsNestedPlayerPointersNativeWidth(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("native-width routing regression applies to 64-bit builds")
	}

	srv := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	oldGetServer := GetServer
	GetServer = func() Server { return &playerAttackLegacyServer538960{srv: srv} }
	t.Cleanup(func() { GetServer = oldGetServer })

	unit := &server.Object{ObjClass: object.ClassPlayer}
	update := &server.PlayerUpdateData{}
	player := &server.Player{UnarmedAttackAnimationWord: 23}
	weapon := &server.Object{TypeInd: math.MaxUint16}
	unit.UpdateData = unsafe.Pointer(update)
	update.Player = player
	update.EquippedWeapon = weapon
	player.Info().SetStrength(37)

	// Pin the complete graph for the duration of the C call. The regression
	// deliberately uses the Go heap because it reliably resides above 4 GiB
	// even when a Linux C allocator serves the legacy heap below that boundary.
	var pin runtime.Pinner
	pin.Pin(unit)
	pin.Pin(update)
	pin.Pin(player)
	pin.Pin(weapon)
	defer pin.Unpin()
	for name, pointer := range map[string]uintptr{
		"unit":   uintptr(unsafe.Pointer(unit)),
		"update": uintptr(unsafe.Pointer(update)),
		"player": uintptr(unsafe.Pointer(player)),
		"weapon": uintptr(unsafe.Pointer(weapon)),
	} {
		if pointer <= math.MaxUint32 {
			t.Fatalf("%s pointer = %#x, want address above the ABI32 range", name, pointer)
		}
	}

	// A deliberately unknown weapon type exits after the native C body has
	// loaded unit -> update -> player -> weapon without dereferencing a stale
	// PE32 nested pointer.
	if got := UpdateWeaponAttack_538960(unit); got != 0 {
		t.Fatalf("player attack result = %d, want 0 for an unknown weapon type", got)
	}
	if got := playerAttackNativeEntry538960(unit); got != 0 {
		t.Fatalf("C player attack entry result = %d, want 0 for an unknown weapon type", got)
	}
	if got := player.Info().Strength(); got != 37 {
		t.Fatalf("player strength = %d, want 37 after native traversal", got)
	}
	runtime.KeepAlive(unit)
	runtime.KeepAlive(update)
	runtime.KeepAlive(player)
	runtime.KeepAlive(weapon)
}

func TestPlayerAttackExport538960RestoresNPCWandUseWithNativePointers(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("native-width routing regression applies to 64-bit builds")
	}

	srv := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.SetFrame(1)
	oldGetServer := GetServer
	GetServer = func() Server { return &playerAttackLegacyServer538960{srv: srv} }
	t.Cleanup(func() { GetServer = oldGetServer })
	oldPlayerAnimFrames := playerAnimFrames4F9F90
	playerAnimFrames4F9F90 = func(action int) (int, int) {
		if action == 31 {
			return 4, 0
		}
		return oldPlayerAnimFrames(action)
	}
	t.Cleanup(func() { playerAnimFrames4F9F90 = oldPlayerAnimFrames })

	unit := &server.Object{
		ObjClass:      object.ClassMonster,
		ObjSubClass:   object.SubClass(object.MonsterNPC),
		WorldPosition: types.Ptf(512, 768),
		NextPosition:  types.Ptf(512, 768),
	}
	update := &server.MonsterUpdateData{
		NPCStrength:                37,
		SpellSummonZombieFlags:     0xaabbcc00,
		WeaponEquipFlags:           uint32(object.WeaponStaffFireball),
		EquippedWeaponPE32:         0xec213490,
		UnarmedAttackAnimationWord: 0x11223344,
	}
	weapon := &server.Object{
		TypeInd:     0x4321,
		ObjClass:    object.ClassWand,
		ObjSubClass: object.SubClass(object.WeaponStaffFireball),
		ObjFlags:    object.FlagEquipped,
		InvHolder:   unit,
	}
	useData := &server.WandUseData{Charge: 2, MaxCharge: 2}
	modifier := &server.Modifier{TypeInd: uint32(weapon.TypeInd)}
	unit.UpdateData = unsafe.Pointer(update)
	unit.InvFirstItem = weapon
	weapon.Use = server.UseFuncPtr{Ptr: Get_nox_xxx_useLesserFireballStaff_53F290()}
	weapon.UseData = server.UseDataPtr{Ptr: unsafe.Pointer(useData)}
	srv.Modif.WeaponDefinitions_611C64 = modifier

	oldWandUse := Nox_xxx_useWand_53F290
	t.Cleanup(func() { Nox_xxx_useWand_53F290 = oldWandUse })
	var useCalls int
	Nox_xxx_useWand_53F290 = func(gotOwner, gotWeapon *server.Object) bool {
		useCalls++
		if gotOwner != unit || gotWeapon != weapon {
			t.Fatalf("NPC wand use objects = %p/%p, want %p/%p",
				gotOwner, gotWeapon, unit, weapon)
		}
		useData.Charge--
		return true
	}

	var pin runtime.Pinner
	for _, pointer := range []unsafe.Pointer{
		unsafe.Pointer(unit), unsafe.Pointer(update), unsafe.Pointer(weapon),
		unsafe.Pointer(useData), unsafe.Pointer(modifier),
	} {
		pin.Pin(pointer)
		if uintptr(pointer) <= math.MaxUint32 {
			t.Fatalf("NPC wand pointer = %p, want address above the ABI32 range", pointer)
		}
	}
	defer pin.Unpin()

	// The original fires a non-melee wand exactly on the previous/current
	// 0 -> 1 transition. Field516 deliberately contains the low half of an
	// unrelated address: the native route must resolve the equipped inventory
	// object and never reconstruct a pointer from that PE32 compatibility word.
	if got := playerAttackNativeEntry538960(unit); got != 1 {
		t.Fatalf("NPC wand attack result = %d, want active frame", got)
	}
	if useCalls != 1 || useData.Charge != 1 {
		t.Fatalf("NPC wand use = calls:%d charge:%d, want 1/1", useCalls, useData.Charge)
	}
	if update.AnimationFrame != 1 || update.SpellSummonZombieFlags != 0xaabbcc00 || update.UnarmedAttackAnimationWord != 0x11223344 {
		t.Fatalf("NPC wand state = frame:%d unrelated:%#x animation:%#x", update.AnimationFrame, update.SpellSummonZombieFlags, update.UnarmedAttackAnimationWord)
	}
	if weapon.WorldPosition != unit.WorldPosition || weapon.PreviousPosition != unit.WorldPosition {
		t.Fatalf("NPC wand position = current:%+v previous:%+v, want %+v",
			weapon.WorldPosition, weapon.PreviousPosition, unit.WorldPosition)
	}
	if !weapon.Flags().Has(object.FlagEquipped) {
		t.Fatal("charged NPC wand was unexpectedly dequipped")
	}
	runtime.KeepAlive(unit)
	runtime.KeepAlive(update)
	runtime.KeepAlive(weapon)
	runtime.KeepAlive(useData)
	runtime.KeepAlive(modifier)
}

func TestPlayerAttackExport538960RestoresNPCExhaustedWandDequipWithNativePointers(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("native-width routing regression applies to 64-bit builds")
	}

	srv := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.SetFrame(1)
	oldGetServer := GetServer
	GetServer = func() Server { return &playerAttackLegacyServer538960{srv: srv} }
	t.Cleanup(func() { GetServer = oldGetServer })
	oldPlayerAnimFrames := playerAnimFrames4F9F90
	playerAnimFrames4F9F90 = func(action int) (int, int) {
		if action == 31 {
			return 4, 0
		}
		return oldPlayerAnimFrames(action)
	}
	t.Cleanup(func() { playerAnimFrames4F9F90 = oldPlayerAnimFrames })
	oldWeaponEquipFlags := objectNPCWeaponEquipFlags
	objectNPCWeaponEquipFlags = func(*server.Object) uint32 {
		return uint32(object.WeaponStaffSulphorousFlare)
	}
	t.Cleanup(func() { objectNPCWeaponEquipFlags = oldWeaponEquipFlags })

	unit := &server.Object{
		ObjClass:      object.ClassMonster,
		ObjSubClass:   object.SubClass(object.MonsterNPC),
		WorldPosition: types.Ptf(640, 480),
		NextPosition:  types.Ptf(640, 480),
	}
	update := &server.MonsterUpdateData{
		NPCStrength:                37,
		SpellSummonZombieFlags:     0x55667700,
		WeaponEquipFlags:           uint32(object.WeaponStaffSulphorousFlare),
		EquippedWeaponPE32:         0xec213490,
		UnarmedAttackAnimationWord: 0xaabbcc44,
	}
	weapon := &server.Object{
		TypeInd:     0x2345,
		ObjClass:    object.ClassWand,
		ObjSubClass: object.SubClass(object.WeaponStaffSulphorousFlare),
		ObjFlags:    object.FlagEquipped,
		InvHolder:   unit,
	}
	useData := &server.WandUseData{Charge: 1, MaxCharge: 1}
	initData := &server.ModifierInitData{}
	modifier := &server.Modifier{TypeInd: uint32(weapon.TypeInd)}
	unit.UpdateData = unsafe.Pointer(update)
	unit.InvFirstItem = weapon
	weapon.Use = server.UseFuncPtr{Ptr: Get_nox_xxx_useLesserFireballStaff_53F290()}
	weapon.UseData = server.UseDataPtr{Ptr: unsafe.Pointer(useData)}
	weapon.InitData = unsafe.Pointer(initData)
	srv.Modif.WeaponDefinitions_611C64 = modifier

	oldWandUse := Nox_xxx_useWand_53F290
	t.Cleanup(func() { Nox_xxx_useWand_53F290 = oldWandUse })
	var useCalls int
	Nox_xxx_useWand_53F290 = func(gotOwner, gotWeapon *server.Object) bool {
		useCalls++
		if gotOwner != unit || gotWeapon != weapon {
			t.Fatalf("NPC exhausted wand objects = %p/%p, want %p/%p",
				gotOwner, gotWeapon, unit, weapon)
		}
		useData.Charge--
		return true
	}

	var pin runtime.Pinner
	for _, pointer := range []unsafe.Pointer{
		unsafe.Pointer(unit), unsafe.Pointer(update), unsafe.Pointer(weapon),
		unsafe.Pointer(useData), unsafe.Pointer(initData), unsafe.Pointer(modifier),
	} {
		pin.Pin(pointer)
		if uintptr(pointer) <= math.MaxUint32 {
			t.Fatalf("NPC exhausted wand pointer = %p, want address above the ABI32 range", pointer)
		}
	}
	defer pin.Unpin()

	if got := playerAttackNativeEntry538960(unit); got != 1 {
		t.Fatalf("NPC exhausted wand attack result = %d, want active frame", got)
	}
	if useCalls != 1 || useData.Charge != 0 {
		t.Fatalf("NPC exhausted wand use = calls:%d charge:%d, want 1/0", useCalls, useData.Charge)
	}
	if weapon.Flags().Has(object.FlagEquipped) {
		t.Fatal("exhausted NPC wand remains equipped")
	}
	if update.WeaponEquipFlags != 0 || update.EquippedWeaponPE32 != 0 {
		t.Fatalf("NPC exhausted wand equipment = flags:%#x field516:%#x, want 0/0",
			update.WeaponEquipFlags, update.EquippedWeaponPE32)
	}
	if update.AnimationFrame != 1 || update.SpellSummonZombieFlags != 0x55667700 || update.UnarmedAttackAnimationWord != 0xaabbcc00 {
		t.Fatalf("NPC exhausted wand state = frame:%d unrelated:%#x animation:%#x", update.AnimationFrame, update.SpellSummonZombieFlags, update.UnarmedAttackAnimationWord)
	}
	runtime.KeepAlive(unit)
	runtime.KeepAlive(update)
	runtime.KeepAlive(weapon)
	runtime.KeepAlive(useData)
	runtime.KeepAlive(initData)
	runtime.KeepAlive(modifier)
}

func TestPlayerAttackExport538960RestoresNPCStaffHitWithNativePointers(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("native-width routing regression applies to 64-bit builds")
	}

	srv := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.Map.Init()
	t.Cleanup(srv.Map.Free)
	srv.SetFrame(2)
	bridge := &playerAttackLegacyServer538960{srv: srv}
	oldGetServer := GetServer
	GetServer = func() Server { return bridge }
	t.Cleanup(func() { GetServer = oldGetServer })
	oldPlayerAnimFrames := playerAnimFrames4F9F90
	playerAnimFrames4F9F90 = func(action int) (int, int) {
		if action == 29 {
			return 4, 0
		}
		return oldPlayerAnimFrames(action)
	}
	t.Cleanup(func() { playerAnimFrames4F9F90 = oldPlayerAnimFrames })

	unit := &server.Object{
		ObjClass:      object.ClassMonster,
		ObjSubClass:   object.SubClass(object.MonsterNPC),
		WorldPosition: types.Ptf(321, 654),
		NextPosition:  types.Ptf(321, 654),
	}
	unit.Shape.Kind = server.ShapeKindCircle
	unit.Shape.Circle.Radius = 5
	unit.Shape.Circle.RadiusSquared = 25
	update := &server.MonsterUpdateData{
		NPCStrength:                37,
		SpellSummonZombieFlags:     0x55667701,
		AnimationFrame:             1,
		WeaponEquipFlags:           uint32(object.WeaponStaff),
		EquippedWeaponPE32:         0xf6b88ee0,
		UnarmedAttackAnimationWord: 0x99aabbcc,
	}
	weapon := &server.Object{
		TypeInd:     0x1234,
		ObjClass:    object.ClassWand,
		ObjSubClass: object.SubClass(object.WeaponStaff),
		ObjFlags:    object.FlagEquipped,
		InvHolder:   unit,
	}
	modifier := &server.Modifier{
		TypeInd:                  uint32(weapon.TypeInd),
		RequiredStrength:         20,
		DamageCoefficientOrArmor: 1.5,
		Range:                    40,
		MinimumDamage:            10,
	}
	unit.UpdateData = unsafe.Pointer(update)
	unit.InvFirstItem = weapon
	srv.Modif.WeaponDefinitions_611C64 = modifier

	var pin runtime.Pinner
	for _, pointer := range []unsafe.Pointer{
		unsafe.Pointer(unit), unsafe.Pointer(update), unsafe.Pointer(weapon), unsafe.Pointer(modifier),
	} {
		pin.Pin(pointer)
		if uintptr(pointer) <= math.MaxUint32 {
			t.Fatalf("NPC staff pointer = %p, want address above the ABI32 range", pointer)
		}
	}
	defer pin.Unpin()

	if got := playerAttackNativeEntry538960(unit); got != 1 {
		t.Fatalf("NPC staff attack result = %d, want active middle frame", got)
	}
	if update.AnimationFrame != 2 || update.SpellSummonZombieFlags != 0x55667701 || update.UnarmedAttackAnimationWord != 0x99aabbcc {
		t.Fatalf("NPC staff state = frame:%d unrelated:%#x animation:%#x", update.AnimationFrame, update.SpellSummonZombieFlags, update.UnarmedAttackAnimationWord)
	}
	if bridge.wallDamageCalls != 1 || bridge.wallDamageAttacker != weapon {
		t.Fatalf("NPC staff wall damage = calls:%d attacker:%p, want 1/%p",
			bridge.wallDamageCalls, bridge.wallDamageAttacker, weapon)
	}
	if weapon.WorldPosition != unit.WorldPosition || weapon.PreviousPosition != unit.WorldPosition {
		t.Fatalf("NPC staff position = current:%+v previous:%+v, want %+v",
			weapon.WorldPosition, weapon.PreviousPosition, unit.WorldPosition)
	}
	runtime.KeepAlive(unit)
	runtime.KeepAlive(update)
	runtime.KeepAlive(weapon)
	runtime.KeepAlive(modifier)
}

func TestPlayerAttackExport538960KeepsArmedHitPointersNativeWidth(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("native-width routing regression applies to 64-bit builds")
	}

	srv := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.Map.Init()
	t.Cleanup(srv.Map.Free)
	if srv.Walls.InitHigh() == 0 {
		t.Fatal("cannot initialize wall grid")
	}
	t.Cleanup(srv.Walls.Free)
	srv.SetFrame(2)
	directionX := memmap.PtrFloat32(0x587000, 194136)
	directionY := memmap.PtrFloat32(0x587000, 194140)
	oldDirectionX, oldDirectionY := *directionX, *directionY
	*directionX, *directionY = 1, 0
	t.Cleanup(func() {
		*directionX, *directionY = oldDirectionX, oldDirectionY
	})
	bridge := &playerAttackLegacyServer538960{srv: srv}
	oldGetServer := GetServer
	GetServer = func() Server { return bridge }
	t.Cleanup(func() { GetServer = oldGetServer })
	oldPlayerAnimFrames := playerAnimFrames4F9F90
	playerAnimFrames4F9F90 = func(action int) (int, int) {
		if action == 28 {
			return 4, 0
		}
		return oldPlayerAnimFrames(action)
	}
	t.Cleanup(func() { playerAnimFrames4F9F90 = oldPlayerAnimFrames })

	unit := &server.Object{
		ObjClass:        object.ClassPlayer,
		WorldPosition:   types.Ptf(321, 654),
		NextPosition:    types.Ptf(321, 654),
		FacingDirection: 0,
	}
	update := &server.PlayerUpdateData{AnimationFrame: 1}
	player := &server.Player{WeaponEquip: 0x200, UnarmedAttackAnimationWord: 23}
	weapon := &server.Object{TypeInd: 0x1234}
	modifier := &server.Modifier{
		TypeInd:                  uint32(weapon.TypeInd),
		RequiredStrength:         20,
		DamageCoefficientOrArmor: 1.5,
		Range:                    40,
		MinimumDamage:            10,
	}
	targetUpdate := &server.MonsterUpdateData{}
	target := &server.Object{
		TypeInd:       math.MaxUint16,
		ObjClass:      object.ClassMonster,
		ObjFlags:      object.FlagActive,
		WorldPosition: types.Ptf(346, 654),
		NextPosition:  types.Ptf(346, 654),
		UpdateData:    unsafe.Pointer(targetUpdate),
		Material:      0,
	}
	unit.Shape.Kind = server.ShapeKindCircle
	unit.Shape.Circle.Radius = 5
	unit.Shape.Circle.RadiusSquared = 25
	target.Shape.Kind = server.ShapeKindCircle
	target.Shape.Circle.Radius = 5
	target.Shape.Circle.RadiusSquared = 25
	unit.UpdateData = unsafe.Pointer(update)
	update.Player = player
	update.EquippedWeapon = weapon
	player.Info().SetStrength(37)
	srv.Modif.WeaponDefinitions_611C64 = modifier

	damagePointer := objectDamageNativeProbePtr()
	var damageCalls int
	server.RegisterObjectDamageGo(
		fmt.Sprintf("PlayerAttackNativeWidth%d", objectDamageNativeTestSequence.Add(1)),
		damagePointer,
		func(gotTarget, gotSource, gotWeapon *server.Object, damage int32, typ object.DamageType) bool {
			damageCalls++
			if gotTarget != target || gotSource != unit || gotWeapon != weapon {
				t.Fatalf("attack objects = %p/%p/%p, want %p/%p/%p",
					gotTarget, gotSource, gotWeapon, target, unit, weapon)
			}
			if damage != 36 || typ != object.DamageBlade {
				t.Fatalf("attack damage = %d/%d, want 36/%d", damage, typ, object.DamageBlade)
			}
			return true
		},
	)
	target.Damage = damagePointer
	srv.Map.AddObjectToIndex(target)
	foundTarget := false
	srv.Map.EachObjInRect(types.Rectf{
		Min: types.Ptf(unit.WorldPosition.X-45, unit.WorldPosition.Y-45),
		Max: types.Ptf(unit.WorldPosition.X+45, unit.WorldPosition.Y+45),
	}, func(candidate *server.Object) bool {
		foundTarget = foundTarget || candidate == target
		return true
	})
	if !foundTarget {
		t.Fatal("armed target is missing from the attack map index")
	}
	if !srv.IsEnemyTo(unit, target) {
		t.Fatal("armed target is not considered an enemy")
	}
	if !srv.CanInteract(unit, target, 1) {
		t.Fatal("armed target cannot interact with the attacker")
	}

	var pin runtime.Pinner
	for _, pointer := range []unsafe.Pointer{
		unsafe.Pointer(unit), unsafe.Pointer(update), unsafe.Pointer(player),
		unsafe.Pointer(weapon), unsafe.Pointer(modifier), unsafe.Pointer(target),
		unsafe.Pointer(targetUpdate),
	} {
		pin.Pin(pointer)
		if uintptr(pointer) <= math.MaxUint32 {
			t.Fatalf("native attack pointer = %p, want address above the ABI32 range", pointer)
		}
	}
	defer pin.Unpin()

	// Frame two is the actual attack frame for this four-frame weapon animation.
	// It reaches damage/range calculation, modifier dispatch, the complete trace,
	// and wall damage with every object and modifier above the ABI32 range.
	if got := playerAttackNativeEntry538960(unit); got != 1 {
		t.Fatalf("armed attack result = %d, want active middle frame", got)
	}
	if weapon.WorldPosition != unit.WorldPosition || weapon.PreviousPosition != unit.WorldPosition {
		t.Fatalf("weapon position = current:%+v previous:%+v, want %+v",
			weapon.WorldPosition, weapon.PreviousPosition, unit.WorldPosition)
	}
	if update.AnimationFrame != 2 || player.Info().Strength() != 37 {
		t.Fatalf("armed state = frame:%d strength:%d, want 2/37",
			update.AnimationFrame, player.Info().Strength())
	}
	if bridge.wallDamageCalls != 1 || bridge.wallDamageAttacker != weapon {
		t.Fatalf("armed wall damage = calls:%d attacker:%p, want 1/%p",
			bridge.wallDamageCalls, bridge.wallDamageAttacker, weapon)
	}
	if damageCalls != 1 {
		t.Fatalf("armed target damage calls = %d, want 1", damageCalls)
	}
	runtime.KeepAlive(unit)
	runtime.KeepAlive(update)
	runtime.KeepAlive(player)
	runtime.KeepAlive(weapon)
	runtime.KeepAlive(modifier)
	runtime.KeepAlive(target)
	runtime.KeepAlive(targetUpdate)
}

func TestPlayerAttackExport538960PreservesUnarmedAndRestoresWoodenStaffLifecycle(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("native-width routing regression applies to 64-bit builds")
	}

	tests := []struct {
		name          string
		equipment     uint32
		action        int
		hitFrame      uint32
		wantResult    int
		wantStored    uint8
		wantDamage    int32
		wantDamageTyp object.DamageType
		withWeapon    bool
	}{
		{
			name:          "unarmed",
			action:        23,
			hitFrame:      4,
			wantResult:    0,
			wantStored:    3,
			wantDamage:    6,
			wantDamageTyp: object.DamageClaw,
		},
		{
			name:          "wooden staff",
			equipment:     uint32(object.WeaponStaff),
			action:        29,
			hitFrame:      2,
			wantResult:    1,
			wantStored:    2,
			wantDamage:    36,
			wantDamageTyp: object.DamageBlade,
			withWeapon:    true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := server.NewHigh(nil, nil, strman.New())
			t.Cleanup(srv.Close)
			srv.Map.Init()
			t.Cleanup(srv.Map.Free)
			if srv.Walls.InitHigh() == 0 {
				t.Fatal("cannot initialize wall grid")
			}
			t.Cleanup(srv.Walls.Free)
			directionX := memmap.PtrFloat32(0x587000, 194136)
			directionY := memmap.PtrFloat32(0x587000, 194140)
			oldDirectionX, oldDirectionY := *directionX, *directionY
			*directionX, *directionY = 1, 0
			t.Cleanup(func() {
				*directionX, *directionY = oldDirectionX, oldDirectionY
			})
			bridge := &playerAttackLegacyServer538960{srv: srv}
			oldGetServer := GetServer
			GetServer = func() Server { return bridge }
			t.Cleanup(func() { GetServer = oldGetServer })
			oldPlayerAnimFrames := playerAnimFrames4F9F90
			playerAnimFrames4F9F90 = func(action int) (int, int) {
				if action == tc.action {
					return 4, 0
				}
				return oldPlayerAnimFrames(action)
			}
			t.Cleanup(func() { playerAnimFrames4F9F90 = oldPlayerAnimFrames })

			unit := &server.Object{
				ObjClass:        object.ClassPlayer,
				WorldPosition:   types.Ptf(120, 160),
				NextPosition:    types.Ptf(120, 160),
				FacingDirection: 0,
			}
			unit.Shape.Kind = server.ShapeKindCircle
			unit.Shape.Circle.Radius = 5
			unit.Shape.Circle.RadiusSquared = 25
			update := &server.PlayerUpdateData{}
			player := &server.Player{WeaponEquip: tc.equipment, UnarmedAttackAnimationWord: uint16(tc.action)}
			unit.UpdateData = unsafe.Pointer(update)
			update.Player = player
			player.Info().SetStrength(37)

			var weapon *server.Object
			var modifier *server.Modifier
			if tc.withWeapon {
				weapon = &server.Object{
					TypeInd:     0x1234,
					ObjClass:    object.ClassWeapon,
					ObjSubClass: object.SubClass(object.WeaponStaff),
				}
				modifier = &server.Modifier{
					TypeInd:                  uint32(weapon.TypeInd),
					RequiredStrength:         20,
					DamageCoefficientOrArmor: 1.5,
					Range:                    40,
					MinimumDamage:            10,
				}
				update.EquippedWeapon = weapon
				srv.Modif.WeaponDefinitions_611C64 = modifier
			}

			targetUpdate := &server.MonsterUpdateData{}
			target := &server.Object{
				TypeInd:       math.MaxUint16,
				ObjClass:      object.ClassMonster,
				ObjFlags:      object.FlagActive,
				WorldPosition: types.Ptf(145, 160),
				NextPosition:  types.Ptf(145, 160),
				UpdateData:    unsafe.Pointer(targetUpdate),
			}
			target.Shape.Kind = server.ShapeKindCircle
			target.Shape.Circle.Radius = 5
			target.Shape.Circle.RadiusSquared = 25

			damagePointer := objectDamageNativeProbePtr()
			var damageCalls int
			server.RegisterObjectDamageGo(
				fmt.Sprintf("PlayerAttackLifecycle%d", objectDamageNativeTestSequence.Add(1)),
				damagePointer,
				func(gotTarget, gotSource, gotWeapon *server.Object, damage int32, typ object.DamageType) bool {
					damageCalls++
					if gotTarget != target || gotSource != unit || gotWeapon != weapon {
						t.Fatalf("attack objects = %p/%p/%p, want %p/%p/%p",
							gotTarget, gotSource, gotWeapon, target, unit, weapon)
					}
					if damage != tc.wantDamage || typ != tc.wantDamageTyp {
						t.Fatalf("attack damage = %d/%d, want %d/%d",
							damage, typ, tc.wantDamage, tc.wantDamageTyp)
					}
					return true
				},
			)
			target.Damage = damagePointer
			srv.Map.AddObjectToIndex(target)

			var pin runtime.Pinner
			pointers := []unsafe.Pointer{
				unsafe.Pointer(unit), unsafe.Pointer(update), unsafe.Pointer(player),
				unsafe.Pointer(target), unsafe.Pointer(targetUpdate),
			}
			if weapon != nil {
				pointers = append(pointers, unsafe.Pointer(weapon), unsafe.Pointer(modifier))
			}
			for _, pointer := range pointers {
				pin.Pin(pointer)
				if uintptr(pointer) <= math.MaxUint32 {
					t.Fatalf("attack lifecycle pointer = %p, want address above the ABI32 range", pointer)
				}
			}
			defer pin.Unpin()

			// Starting the attack establishes the original player deadline but must
			// not apply damage before the animation's designated hit frame.
			srv.SetFrame(0)
			if got := playerAttackNativeEntry538960(unit); got != 1 {
				t.Fatalf("attack start result = %d, want active animation", got)
			}
			if update.NextAttackFrame != 4 || update.AnimationFrame != 0 {
				t.Fatalf("attack start state = deadline:%d frame:%d, want 4/0",
					update.NextAttackFrame, update.AnimationFrame)
			}
			if damageCalls != 0 || bridge.wallDamageCalls != 0 {
				t.Fatalf("attack start damage = object:%d walls:%d, want 0/0",
					damageCalls, bridge.wallDamageCalls)
			}

			srv.SetFrame(tc.hitFrame)
			if got := playerAttackNativeEntry538960(unit); got != tc.wantResult {
				t.Fatalf("attack hit result = %d, want %d", got, tc.wantResult)
			}
			if update.NextAttackFrame != 4 || update.AnimationFrame != tc.wantStored {
				t.Fatalf("attack hit state = deadline:%d frame:%d, want 4/%d",
					update.NextAttackFrame, update.AnimationFrame, tc.wantStored)
			}
			if damageCalls != 1 {
				t.Fatalf("target damage calls = %d, want 1", damageCalls)
			}
			wantWallAttacker := unit
			if weapon != nil {
				wantWallAttacker = weapon
			}
			if bridge.wallDamageCalls != 1 || bridge.wallDamageAttacker != wantWallAttacker {
				t.Fatalf("wall damage = calls:%d attacker:%p, want 1/%p",
					bridge.wallDamageCalls, bridge.wallDamageAttacker, wantWallAttacker)
			}
			if tc.wantResult != 0 {
				srv.SetFrame(4)
				if got := playerAttackNativeEntry538960(unit); got != 0 {
					t.Fatalf("attack completion result = %d, want completed animation", got)
				}
				if update.NextAttackFrame != 4 || update.AnimationFrame != 3 {
					t.Fatalf("attack completion state = deadline:%d frame:%d, want 4/3",
						update.NextAttackFrame, update.AnimationFrame)
				}
				if damageCalls != 1 || bridge.wallDamageCalls != 1 {
					t.Fatalf("attack completion damage = object:%d walls:%d, want 1/1",
						damageCalls, bridge.wallDamageCalls)
				}
			}

			runtime.KeepAlive(unit)
			runtime.KeepAlive(update)
			runtime.KeepAlive(player)
			runtime.KeepAlive(weapon)
			runtime.KeepAlive(modifier)
			runtime.KeepAlive(target)
			runtime.KeepAlive(targetUpdate)
		})
	}
}

func TestPlayerAttackExport538960KeepsUnarmedTracePointersNativeWidth(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("native-width routing regression applies to 64-bit builds")
	}

	srv := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.Map.Init()
	t.Cleanup(srv.Map.Free)
	bridge := &playerAttackLegacyServer538960{srv: srv}
	oldGetServer := GetServer
	GetServer = func() Server { return bridge }
	t.Cleanup(func() { GetServer = oldGetServer })

	unit := &server.Object{
		ObjClass:      object.ClassPlayer,
		WorldPosition: types.Ptf(120, 160),
		NextPosition:  types.Ptf(120, 160),
	}
	update := &server.PlayerUpdateData{}
	player := &server.Player{UnarmedAttackAnimationWord: 23}
	unit.UpdateData = unsafe.Pointer(update)
	update.Player = player
	player.Info().SetStrength(37)

	var pin runtime.Pinner
	pin.Pin(unit)
	pin.Pin(update)
	pin.Pin(player)
	defer pin.Unpin()
	for name, pointer := range map[string]uintptr{
		"unit": uintptr(unsafe.Pointer(unit)), "update": uintptr(unsafe.Pointer(update)),
		"player": uintptr(unsafe.Pointer(player)),
	} {
		if pointer <= math.MaxUint32 {
			t.Fatalf("%s pointer = %#x, want address above the ABI32 range", name, pointer)
		}
	}

	// With an empty animation table the original unarmed branch attacks on
	// frame zero. This reaches the complete native trace and wall-damage path,
	// rather than returning before the first nested unit callback.
	if got := playerAttackNativeEntry538960(unit); got != 0 {
		t.Fatalf("unarmed attack result = %d, want completed zero-count animation", got)
	}
	if bridge.wallDamageCalls != 1 || bridge.wallDamageAttacker != unit {
		t.Fatalf("wall damage = calls:%d attacker:%p, want 1/%p",
			bridge.wallDamageCalls, bridge.wallDamageAttacker, unit)
	}
	if update.AnimationFrame != math.MaxUint8 {
		t.Fatalf("unarmed stored frame = %d, want original zero-count clamp 255", update.AnimationFrame)
	}
	runtime.KeepAlive(unit)
	runtime.KeepAlive(update)
	runtime.KeepAlive(player)
}

func TestPlayerAttackExport538960RestoresWarcryWithNativePointers(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("native-width routing regression applies to 64-bit builds")
	}

	srv := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.Map.Init()
	t.Cleanup(srv.Map.Free)
	srv.SetFrame(3)
	oldGetServer := GetServer
	GetServer = func() Server { return &playerAttackLegacyServer538960{srv: srv} }
	t.Cleanup(func() { GetServer = oldGetServer })

	unit := &server.Object{
		ObjClass:      object.ClassPlayer,
		WorldPosition: types.Ptf(400, 500),
		NextPosition:  types.Ptf(400, 500),
		StateFrame:    0,
	}
	update := &server.PlayerUpdateData{AnimationFrame: 2}
	player := &server.Player{UnarmedAttackAnimationWord: 23}
	unit.UpdateData = unsafe.Pointer(update)
	update.Player = player
	record := &server.ExecAbilityClass{
		Unit: unit, Ability: server.AbilityWarcry, Active: 1,
	}
	srv.Abils.SetExecHead(record)

	var pin runtime.Pinner
	pin.Pin(unit)
	pin.Pin(update)
	pin.Pin(player)
	defer pin.Unpin()
	for name, pointer := range map[string]uintptr{
		"unit": uintptr(unsafe.Pointer(unit)), "update": uintptr(unsafe.Pointer(update)),
		"player": uintptr(unsafe.Pointer(player)),
	} {
		if pointer <= math.MaxUint32 {
			t.Fatalf("%s pointer = %#x, want address above the ABI32 range", name, pointer)
		}
	}

	oldCounterSpell := CastCounterspell_52BBB0
	t.Cleanup(func() { CastCounterspell_52BBB0 = oldCounterSpell })
	var calls int
	var gotSpell spell.ID
	var gotUnit [3]*server.Object
	CastCounterspell_52BBB0 = func(
		id spell.ID, a2, a3, a4 *server.Object, _ *server.SpellAcceptArg, _ int,
	) int {
		calls++
		gotSpell = id
		gotUnit = [3]*server.Object{a2, a3, a4}
		return 1
	}

	// GAME.EXE fires Warcry exactly on the 2 -> 3 animation transition. The
	// empty animation table intentionally yields a zero frame count after the
	// effect, which also exercises the original deactivation and frame clamp.
	if got := playerAttackNativeEntry538960(unit); got != 0 {
		t.Fatalf("warcry attack result = %d, want completed animation", got)
	}
	if calls != 1 || gotSpell != spell.SPELL_COUNTERSPELL ||
		gotUnit != [3]*server.Object{unit, unit, unit} {
		t.Fatalf("counterspell = calls:%d spell:%d units:%p/%p/%p, want 1/%d/%p/%p/%p",
			calls, gotSpell, gotUnit[0], gotUnit[1], gotUnit[2],
			spell.SPELL_COUNTERSPELL, unit, unit, unit)
	}
	if record.Active != 0 {
		t.Fatalf("warcry active value = %d, want deactivated", record.Active)
	}
	if update.AnimationFrame != math.MaxUint8 {
		t.Fatalf("warcry stored frame = %d, want original zero-count clamp 255", update.AnimationFrame)
	}
	runtime.KeepAlive(unit)
	runtime.KeepAlive(update)
	runtime.KeepAlive(player)
}

func TestPlayerAttackExport538960RestoresBerserkWithNativePointers(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("native-width routing regression applies to 64-bit builds")
	}

	srv := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.SetFrame(7)
	oldGetServer := GetServer
	GetServer = func() Server { return &playerAttackLegacyServer538960{srv: srv} }
	t.Cleanup(func() { GetServer = oldGetServer })

	unit := &server.Object{
		ObjClass:          object.ClassPlayer,
		StateFrame:        0,
		FacingDirection:   64,
		MovementForce:     types.Ptf(1, -2),
		MovementSpeed:     -1,
		BaseMovementSpeed: 2.5,
	}
	update := &server.PlayerUpdateData{AnimationFrame: 6}
	player := &server.Player{UnarmedAttackAnimationWord: 23}
	unit.UpdateData = unsafe.Pointer(update)
	update.Player = player
	record := &server.ExecAbilityClass{
		Unit: unit, Ability: server.AbilityBerserk, Active: 1,
	}
	srv.Abils.SetExecHead(record)

	var pin runtime.Pinner
	pin.Pin(unit)
	pin.Pin(update)
	pin.Pin(player)
	defer pin.Unpin()
	if pointer := uintptr(unsafe.Pointer(unit)); pointer <= math.MaxUint32 {
		t.Fatalf("unit pointer = %#x, want address above the ABI32 range", pointer)
	}

	cosine, sine := server.SinCosDir(byte(unit.FacingDirection))
	wantSpeed := float32(15)
	wantForce := types.Ptf(1+wantSpeed*cosine, -2+wantSpeed*sine)
	if got := playerAttackNativeEntry538960(unit); got != 0 {
		t.Fatalf("berserk attack result = %d, want completed zero-count animation", got)
	}
	if unit.MovementSpeed != wantSpeed || unit.MovementForce != wantForce {
		t.Fatalf("berserk motion = speed:%g force:%+v, want %g/%+v",
			unit.MovementSpeed, unit.MovementForce, wantSpeed, wantForce)
	}
	if update.AnimationFrame != math.MaxUint8 || record.Active != 1 {
		t.Fatalf("berserk state = frame:%d active:%d, want 255/1", update.AnimationFrame, record.Active)
	}

	unit.Buffs = uint32(1) << server.ENCHANT_HELD
	unit.MovementSpeed = -7
	unit.MovementForce = types.Ptf(9, 11)
	update.AnimationFrame = 8
	if got := playerAttackNativeEntry538960(unit); got != 0 {
		t.Fatalf("held berserk attack result = %d, want blocked", got)
	}
	if unit.MovementSpeed != -7 || unit.MovementForce != types.Ptf(9, 11) || update.AnimationFrame != 8 {
		t.Fatalf("held berserk mutated state = speed:%g force:%+v frame:%d",
			unit.MovementSpeed, unit.MovementForce, update.AnimationFrame)
	}
	runtime.KeepAlive(unit)
	runtime.KeepAlive(update)
	runtime.KeepAlive(player)
}

func TestPlayerAttackWarcryStunnable538960MatchesOriginalMask(t *testing.T) {
	eligible := &server.Object{
		ObjClass:    object.ClassMonster,
		ObjSubClass: object.SubClass(object.MonsterWarcryStun),
	}
	if !playerAttackWarcryStunnable538960(eligible) {
		t.Fatal("eligible Warcry monster was rejected")
	}
	for name, target := range map[string]*server.Object{
		"nil":            nil,
		"player":         {ObjClass: object.ClassPlayer, ObjSubClass: eligible.ObjSubClass},
		"wrong-subclass": {ObjClass: object.ClassMonster},
		"dead":           {ObjClass: eligible.ObjClass, ObjSubClass: eligible.ObjSubClass, ObjFlags: object.FlagDead},
		"destroyed":      {ObjClass: eligible.ObjClass, ObjSubClass: eligible.ObjSubClass, ObjFlags: object.FlagDestroyed},
		"dead-destroyed": {ObjClass: eligible.ObjClass, ObjSubClass: eligible.ObjSubClass, ObjFlags: object.FlagDead | object.FlagDestroyed},
	} {
		if playerAttackWarcryStunnable538960(target) {
			t.Fatalf("%s target passed the original Warcry mask", name)
		}
	}
}

func TestPlayerAttackWarcryStunPublicC539B90(t *testing.T) {
	target, freeTarget := alloc.NewHigh(server.Object{})
	source, freeSource := alloc.NewHigh(server.Object{})
	defer freeTarget()
	defer freeSource()
	*target = server.Object{
		ObjClass:    object.ClassMonster | object.ClassClientPersist,
		ObjSubClass: object.SubClass(object.MonsterWarcryStun),
		ObjFlags:    object.FlagActive,
	}
	*source = server.Object{}
	if unsafe.Sizeof(uintptr(0)) == 8 &&
		(uintptr(unsafe.Pointer(target)) <= math.MaxUint32 || uintptr(unsafe.Pointer(source)) <= math.MaxUint32) {
		t.Fatalf("the two C callback arguments must be native addresses above 4 GiB: %p and %p", target, source)
	}
	want := *target
	old := buffApplyExportImpl4FF380
	t.Cleanup(func() { buffApplyExportImpl4FF380 = old })
	calls := 0
	buffApplyExportImpl4FF380 = func(got *server.Object, enchant int32, duration int16, power int8) {
		calls++
		if got != target || enchant != int32(server.ENCHANT_HELD) || duration != 90 || power != 3 {
			t.Fatalf("original stun arguments differ: %p, %d, %d, %d", got, enchant, duration, power)
		}
	}
	playerAttackWarcryStunCallC539B90(target, nil)
	playerAttackWarcryStunCallC539B90(nil, source)
	playerAttackWarcryStunCallC539B90(target, source)
	if calls != 1 || *target != want {
		t.Fatalf("stun callback count = %d, target unchanged = %t", calls, *target == want)
	}
}
