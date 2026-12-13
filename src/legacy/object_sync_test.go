//go:build cgo

package legacy

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestObjectNeedSyncCMatchesGo(t *testing.T) {
	got := &server.Object{KnownPlayerMask: 0x13579BDF, PendingSyncMask: 0x2468ACE0}
	want := *got
	want.NeedSync()

	objectNeedSyncC(got)
	if got.PendingSyncMask != want.PendingSyncMask {
		t.Fatalf("Field38: C = %#08x, Go = %#08x", got.PendingSyncMask, want.PendingSyncMask)
	}
	if got.KnownPlayerMask != want.KnownPlayerMask {
		t.Fatalf("C overwrote Field37: got %#08x, want %#08x", got.KnownPlayerMask, want.KnownPlayerMask)
	}
}

func TestObjectStatusMaskCMatchesGo(t *testing.T) {
	const (
		val1 = uint32(0x020000)
		val2 = uint32(0x000002)
	)
	for _, set := range []bool{false, true} {
		t.Run(map[bool]string{false: "clear", true: "set"}[set], func(t *testing.T) {
			got := &server.Object{KnownPlayerMask: 0x80000015, PendingSyncMask: 0xA5A5A5A5}
			for i := range got.RecipientSyncFlags {
				got.RecipientSyncFlags[i] = 0x5A000000 | val1 | val2 | uint32(i<<4)
			}
			want := *got
			want.UpdateSyncFlags_4E4500(val1, val2, set)

			objectStatusMaskC(got, val1, val2, set)
			if got.RecipientSyncFlags != want.RecipientSyncFlags {
				for i := range got.RecipientSyncFlags {
					if got.RecipientSyncFlags[i] != want.RecipientSyncFlags[i] {
						t.Errorf("Field140[%d]: C = %#08x, Go = %#08x", i, got.RecipientSyncFlags[i], want.RecipientSyncFlags[i])
					}
				}
			}
			if got.KnownPlayerMask != want.KnownPlayerMask || got.PendingSyncMask != want.PendingSyncMask {
				t.Fatalf("C overwrote adjacent state: Field37=%#08x Field38=%#08x", got.KnownPlayerMask, got.PendingSyncMask)
			}
		})
	}
}

func TestObjectSetOnOffCMatchesGo(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(map[bool]string{false: "disable", true: "enable"}[enabled], func(t *testing.T) {
			got := &server.Object{
				ObjClass:        object.ClassClientPersist,
				ObjFlags:        object.FlagActive | object.FlagEnabled,
				KnownPlayerMask: 0x13579BDF,
				PendingSyncMask: 0x2468ACE0,
			}
			if enabled {
				got.ObjFlags &^= object.FlagEnabled
			}
			for i := range got.RecipientSyncFlags {
				got.RecipientSyncFlags[i] = 0xA5000000 | uint32(i<<4) | uint32(i&7)
			}
			want := *got
			want.SetOnOff(enabled)

			resultOffset := objectSetOnOffC(got, enabled)
			wantOffset := unsafe.Offsetof(server.Object{}.RecipientSyncFlags) + unsafe.Sizeof(server.Object{}.RecipientSyncFlags)
			if resultOffset != wantOffset {
				t.Errorf("return offset: C = %d, want %d", resultOffset, wantOffset)
			}
			if got.ObjFlags != want.ObjFlags || got.PendingSyncMask != want.PendingSyncMask {
				t.Errorf("flags/sync: C = (%#08x, %#08x), Go = (%#08x, %#08x)", got.ObjFlags, got.PendingSyncMask, want.ObjFlags, want.PendingSyncMask)
			}
			if got.RecipientSyncFlags != want.RecipientSyncFlags {
				t.Errorf("Field140 differs: C = %#v, Go = %#v", got.RecipientSyncFlags, want.RecipientSyncFlags)
			}
			if got.KnownPlayerMask != want.KnownPlayerMask || got.ObjClass != want.ObjClass {
				t.Fatal("C overwrote state outside the original function contract")
			}
		})
	}
}

func TestObjectSetBuffFlagsCWrapperMatchesGo(t *testing.T) {
	got := &server.Object{
		ObjClass:        object.ClassClientPersist,
		Buffs:           0x55555555,
		KnownPlayerMask: 0x13579BDF,
		PendingSyncMask: 0x2468ACE0,
	}
	for i := range got.RecipientSyncFlags {
		got.RecipientSyncFlags[i] = 0xA5000000 | uint32(i<<4) | uint32(i&7)
	}
	want := *got
	want.SetBuffFlags(0x89ABCDEF, nil)

	resultOffset := objectSetBuffFlagsC(got, 0x89ABCDEF)
	wantOffset := unsafe.Offsetof(server.Object{}.RecipientSyncFlags) + unsafe.Sizeof(server.Object{}.RecipientSyncFlags)
	if resultOffset != wantOffset {
		t.Errorf("return offset: C wrapper = %d, want %d", resultOffset, wantOffset)
	}
	if got.Buffs != want.Buffs || got.PendingSyncMask != want.PendingSyncMask || got.RecipientSyncFlags != want.RecipientSyncFlags {
		t.Error("C wrapper did not preserve the Go implementation result")
	}
}

func TestObjectSetBuffFlagsCWrapperPlayerPath(t *testing.T) {
	udMem, freeUD := alloc.MallocHigh(unsafe.Sizeof(server.PlayerUpdateData{}))
	defer freeUD()
	plMem, freePlayer := alloc.MallocHigh(unsafe.Sizeof(server.Player{}))
	defer freePlayer()
	ud := (*server.PlayerUpdateData)(udMem)
	pl := (*server.Player)(plMem)
	pl.ProtUnitBuffs = 0 // The legacy protection reset treats zero as an inactive handle.
	ud.Player = pl

	got := &server.Object{
		ObjClass:        object.ClassPlayer,
		Buffs:           0x55555555,
		KnownPlayerMask: 0x13579BDF,
		PendingSyncMask: 0x2468ACE0,
		UpdateData:      udMem,
	}
	for i := range got.RecipientSyncFlags {
		got.RecipientSyncFlags[i] = 0xA5000000 | uint32(i<<4) | uint32(i&7)
	}
	want := *got
	want.SetBuffFlags(0x89ABCDEF, func(gotPlayer *server.Player, flags uint32) {
		if gotPlayer != pl || flags != 0x89ABCDEF {
			t.Fatal("Go reference resolved the wrong native Player")
		}
	})

	resultOffset := objectSetBuffFlagsC(got, 0x89ABCDEF)
	wantOffset := unsafe.Offsetof(server.Object{}.RecipientSyncFlags) + unsafe.Sizeof(server.Object{}.RecipientSyncFlags)
	if resultOffset != wantOffset {
		t.Errorf("return offset: C wrapper = %d, want %d", resultOffset, wantOffset)
	}
	if got.Buffs != want.Buffs || got.PendingSyncMask != want.PendingSyncMask || got.RecipientSyncFlags != want.RecipientSyncFlags {
		t.Error("C wrapper player path differs from the Go implementation")
	}
}

func TestObjectSetModifierAttrsCWrapperMatchesGo(t *testing.T) {
	mod0, freeMod0 := alloc.NewHigh(server.ModifierEff{})
	defer freeMod0()
	mod1, freeMod1 := alloc.NewHigh(server.ModifierEff{})
	defer freeMod1()
	full := server.ModifierInitData{
		Modifiers:    [4]*server.ModifierEff{mod0, nil, mod1, nil},
		TrailingWord: 0x89ABCDEF,
	}
	empty := server.ModifierInitData{TrailingWord: 0x13579BDF}
	tests := []struct {
		name     string
		class    object.Class
		subClass object.SubClass
		typeInd  uint16
		teamBase uint32
		attrs    server.ModifierInitData
	}{
		{name: "empty scans only four modifier pointers", class: object.ClassWeapon, teamBase: 11, attrs: empty},
		{name: "ineligible returns TeamBase id", class: object.ClassMissile, typeInd: 7, teamBase: 12, attrs: full},
		{name: "allowed special object", class: object.ClassWeapon | object.ClassClientPersist, teamBase: 13, attrs: full},
		{name: "forced wand accepts empty attributes", class: object.ClassWand | object.ClassPlayer, subClass: 0x00010000, teamBase: 14, attrs: empty},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attrs, freeAttrs := alloc.NewHigh(server.ModifierInitData{})
			defer freeAttrs()
			*attrs = tc.attrs
			dst, freeDst := alloc.NewHigh(server.ModifierInitData{})
			defer freeDst()
			*dst = server.ModifierInitData{
				Modifiers:    [4]*server.ModifierEff{nil, mod1, nil, mod0},
				TrailingWord: 0x2468ACE0,
			}
			wantDst := *dst
			got := &server.Object{
				TypeInd:         tc.typeInd,
				ObjClass:        tc.class,
				ObjSubClass:     tc.subClass,
				ObjFlags:        object.FlagActive,
				KnownPlayerMask: 0x80000015,
				PendingSyncMask: 0x2468ACE0,
				InitData:        unsafe.Pointer(dst),
			}
			for i := range got.RecipientSyncFlags {
				got.RecipientSyncFlags[i] = 0xA5000000 | 0x02000000 | 0x200 | uint32(i<<12)
			}
			want := *got
			want.InitData = unsafe.Pointer(&wantDst)
			applied := want.SetModifierAttrs(&tc.attrs, tc.teamBase)

			result := objectSetModifierAttrsC(got, attrs, tc.teamBase)
			forced := tc.class.Has(object.ClassWand) && uint32(tc.subClass)&0x047F0000 != 0
			var wantResult uintptr
			switch {
			case !forced && !tc.attrs.HasModifiers():
				wantResult = uintptr(unsafe.Pointer(attrs)) + unsafe.Offsetof(server.ModifierInitData{}.TrailingWord)
			case !applied:
				wantResult = uintptr(tc.teamBase)
			default:
				wantResult = uintptr(unsafe.Pointer(got)) + unsafe.Offsetof(server.Object{}.RecipientSyncFlags) + unsafe.Sizeof(server.Object{}.RecipientSyncFlags)
			}
			if result != wantResult {
				t.Errorf("return: C = %#x, want %#x", result, wantResult)
			}
			if *dst != wantDst {
				t.Errorf("attributes: C = %#v, Go = %#v", *dst, wantDst)
			}
			if got.PendingSyncMask != want.PendingSyncMask || got.RecipientSyncFlags != want.RecipientSyncFlags {
				t.Error("C wrapper object state differs from Go implementation")
			}
			if got.KnownPlayerMask != want.KnownPlayerMask || got.ObjClass != want.ObjClass || got.ObjSubClass != want.ObjSubClass || got.ObjFlags != want.ObjFlags || got.TypeInd != want.TypeInd || got.InitData != unsafe.Pointer(dst) {
				t.Fatal("C wrapper overwrote state outside the original function contract")
			}
		})
	}
}

func TestObjectSetNPCColorCWrapperMatchesGo(t *testing.T) {
	udMem, freeUD := alloc.MallocHigh(unsafe.Sizeof(server.MonsterUpdateData{}))
	defer freeUD()
	ud := (*server.MonsterUpdateData)(udMem)
	*ud = server.MonsterUpdateData{
		ArmorAbsorptionBits: 0x13579BDF,
		ElectricHitTicks:    0x24,
		ElectricHitPadding:  0x68,
	}
	for i := range ud.Color {
		ud.Color[i] = server.Color3{R: byte(0x10 + i), G: byte(0x20 + i), B: byte(0x30 + i)}
	}
	got := &server.Object{
		ObjClass:        object.ClassMonster | object.ClassClientPersist,
		ObjFlags:        object.FlagActive,
		KnownPlayerMask: 0x80000015,
		PendingSyncMask: 0x2468ACE0,
		UpdateData:      udMem,
	}
	for i := range got.RecipientSyncFlags {
		got.RecipientSyncFlags[i] = 0xA5000000 | 0x04000000 | 0x400 | uint32(i<<12)
	}
	wantUD := *ud
	want := *got
	want.UpdateData = unsafe.Pointer(&wantUD)
	color, freeColor := alloc.NewHigh(server.Color3{})
	defer freeColor()
	*color = server.Color3{R: 0xAB, G: 0xCD, B: 0xEF}
	want.SetNPCColor_4E4A90(5, color)

	resultOffset := objectSetNPCColorC(got, 5, color)
	wantOffset := unsafe.Offsetof(server.Object{}.RecipientSyncFlags) + unsafe.Sizeof(server.Object{}.RecipientSyncFlags)
	if resultOffset != wantOffset {
		t.Errorf("return offset: C wrapper = %d, want %d", resultOffset, wantOffset)
	}
	if ud.Color != wantUD.Color || ud.ArmorAbsorptionBits != wantUD.ArmorAbsorptionBits ||
		ud.ElectricHitTicks != wantUD.ElectricHitTicks || ud.ElectricHitPadding != wantUD.ElectricHitPadding {
		t.Error("C wrapper NPC update data differs from the Go implementation")
	}
	if got.PendingSyncMask != want.PendingSyncMask || got.RecipientSyncFlags != want.RecipientSyncFlags {
		t.Error("C wrapper object state differs from the Go implementation")
	}
	if got.KnownPlayerMask != want.KnownPlayerMask || got.ObjClass != want.ObjClass || got.ObjFlags != want.ObjFlags || got.UpdateData != udMem {
		t.Fatal("C wrapper overwrote state outside the original function contract")
	}
}

func TestObjectSetNPCItemEquipFlagsCWrapperMatchesGo(t *testing.T) {
	oldWeaponFlags := objectNPCWeaponEquipFlags
	oldArmorFlags := objectNPCArmorEquipFlags
	defer func() {
		objectNPCWeaponEquipFlags = oldWeaponFlags
		objectNPCArmorEquipFlags = oldArmorFlags
	}()
	const (
		weaponFlags = uint32(0x00F00F00)
		armorFlags  = uint32(0x0F00F00F)
	)
	tests := []struct {
		name        string
		targetClass object.Class
		itemClass   object.Class
		equipped    int
		wantLookup  string
	}{
		{name: "exact one equips weapon", targetClass: object.ClassMonster | object.ClassClientPersist, itemClass: object.ClassWeapon, equipped: 1, wantLookup: "weapon"},
		{name: "non-one unequips armor", targetClass: object.ClassMonster, itemClass: object.ClassArmor, equipped: 2, wantLookup: "armor"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			udMem, freeUD := alloc.MallocHigh(unsafe.Sizeof(server.MonsterUpdateData{}))
			defer freeUD()
			ud := (*server.MonsterUpdateData)(udMem)
			*ud = server.MonsterUpdateData{
				BomberGlyphSpell3:  0x13579BDF,
				WeaponEquipFlags:   0xAA55AA55,
				ArmorEquipFlags:    0x55AA55AA,
				EquippedWeaponPE32: 0x2468ACE0,
			}
			got := &server.Object{
				ObjClass:        tc.targetClass,
				KnownPlayerMask: 0x80000015,
				PendingSyncMask: 0x11223344,
				UpdateData:      udMem,
			}
			for i := range got.RecipientSyncFlags {
				got.RecipientSyncFlags[i] = 0xA1000000 | uint32(i<<12) | uint32(i&3)
			}
			item := &server.Object{ObjClass: tc.itemClass, TypeInd: 0x2468, KnownPlayerMask: 0xCAFEBABE}
			wantUD := *ud
			want := *got
			want.UpdateData = unsafe.Pointer(&wantUD)
			want.SetNPCItemEquipFlags(item, tc.equipped == 1,
				func(*server.Object) uint32 { return weaponFlags },
				func(*server.Object) uint32 { return armorFlags },
			)
			var calls []string
			objectNPCWeaponEquipFlags = func(gotItem *server.Object) uint32 {
				if gotItem != item || got.PendingSyncMask != math.MaxUint32 {
					t.Error("weapon lookup argument or ordering differs")
				}
				calls = append(calls, "weapon")
				return weaponFlags
			}
			objectNPCArmorEquipFlags = func(gotItem *server.Object) uint32 {
				if gotItem != item || got.PendingSyncMask != math.MaxUint32 {
					t.Error("armor lookup argument or ordering differs")
				}
				calls = append(calls, "armor")
				return armorFlags
			}

			resultOffset := objectSetNPCItemEquipFlagsC(got, item, tc.equipped)
			wantOffset := unsafe.Offsetof(server.Object{}.RecipientSyncFlags) + unsafe.Sizeof(server.Object{}.RecipientSyncFlags)
			if resultOffset != wantOffset {
				t.Errorf("return offset: C wrapper = %d, want %d", resultOffset, wantOffset)
			}
			if len(calls) != 1 || calls[0] != tc.wantLookup {
				t.Errorf("lookups: got %v, want [%s]", calls, tc.wantLookup)
			}
			if ud.WeaponEquipFlags != wantUD.WeaponEquipFlags || ud.ArmorEquipFlags != wantUD.ArmorEquipFlags || got.PendingSyncMask != want.PendingSyncMask || got.RecipientSyncFlags != want.RecipientSyncFlags {
				t.Error("C wrapper NPC equipment state differs from Go implementation")
			}
			if ud.BomberGlyphSpell3 != 0x13579BDF || ud.EquippedWeaponPE32 != 0x2468ACE0 || got.UpdateData != udMem || item.ObjClass != tc.itemClass || item.KnownPlayerMask != 0xCAFEBABE {
				t.Fatal("C wrapper overwrote state outside the original function contract")
			}
		})
	}
}

func TestObjectGetMassCMatchesGAMEEXEContract(t *testing.T) {
	tests := []struct {
		name string
		bits uint32
	}{
		{name: "positive zero", bits: 0x00000000},
		{name: "negative zero", bits: 0x80000000},
		{name: "one", bits: 0x3F800000},
		{name: "negative finite", bits: 0xC0200000},
		{name: "smallest subnormal", bits: 0x00000001},
		{name: "largest finite", bits: 0x7F7FFFFF},
		{name: "positive infinity", bits: 0x7F800000},
		{name: "negative infinity", bits: 0xFF800000},
		{name: "quiet NaN", bits: 0x7FC12345},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := &server.Object{
				BounceScaleBits:     0x13579BDF,
				Mass:                math.Float32frombits(tc.bits),
				FacingDirection:     server.Dir16(0x2468),
				NextFacingDirection: server.Dir16(0xACE0),
			}
			beforeMass := math.Float32bits(got.Mass)
			want := float64(got.Mass)
			result := objectMassC(got)

			if math.IsNaN(want) {
				if !math.IsNaN(result) {
					t.Fatalf("mass: C = %v, want NaN", result)
				}
			} else if math.Float64bits(result) != math.Float64bits(want) {
				t.Fatalf("mass bits: C = %#016x, Go = %#016x", math.Float64bits(result), math.Float64bits(want))
			}
			if math.Float32bits(got.Mass) != beforeMass || got.BounceScaleBits != 0x13579BDF ||
				got.FacingDirection != server.Dir16(0x2468) || got.NextFacingDirection != server.Dir16(0xACE0) {
				t.Fatal("mass getter modified the object or an adjacent field")
			}
		})
	}
}

func TestObjectGetBuffsCMatchesGAMEEXEContract(t *testing.T) {
	for _, want := range []uint32{0, 1, 0x55555555, 0x80000000, 0xFFFFFFFF} {
		t.Run(fmt.Sprintf("%08x", want), func(t *testing.T) {
			obj := &server.Object{
				Buffs:                 want,
				EquipmentEnchantFlags: 0x13579BDF,
			}
			for i := range obj.BuffsDur {
				obj.BuffsDur[i] = uint16(0x1000 + i)
				obj.BuffsPower[i] = byte(0x80 + i)
			}
			beforeDur := obj.BuffsDur
			beforePower := obj.BuffsPower

			if got := objectBuffsC(obj); got != want {
				t.Fatalf("buff flags: C = %#08x, want %#08x", got, want)
			}
			if obj.Buffs != want || obj.BuffsDur != beforeDur || obj.BuffsPower != beforePower || obj.EquipmentEnchantFlags != 0x13579BDF {
				t.Fatal("buff getter modified the object or an adjacent field")
			}
		})
	}
}

func TestObjectNullableGettersCMatchGAMEEXEContract(t *testing.T) {
	oldTypeByInd := objectInitDataSizeByTypeInd
	defer func() {
		objectInitDataSizeByTypeInd = oldTypeByInd
	}()

	lookups := 0
	objectInitDataSizeByTypeInd = func(ind int) *server.ObjectType {
		lookups++
		t.Fatalf("nil object unexpectedly looked up type %d", ind)
		return nil
	}
	if got := objectNetCodeC(nil); got != 0 {
		t.Fatalf("nil net code: got %#08x, want 0", got)
	}
	if got := objectTypeIndC(nil); got != 0 {
		t.Fatalf("nil type index: got %#04x, want 0", got)
	}
	if got := objectInitDataC(nil); got != nil {
		t.Fatalf("nil init data: got %p, want nil", got)
	}
	if got := objectInitDataSizeC(nil); got != 0 {
		t.Fatalf("nil init data size: got %#08x, want 0", got)
	}
	if got := objectIDC(nil); got != nil {
		t.Fatalf("nil ID: got %p, want nil", got)
	}
	if lookups != 0 {
		t.Fatalf("nil object performed %d type lookups", lookups)
	}

	id, freeID := alloc.MallocHigh(8)
	defer freeID()
	initData, freeInitData := alloc.MallocHigh(8)
	defer freeInitData()
	adjacent, freeAdjacent := alloc.MallocHigh(8)
	defer freeAdjacent()

	obj := &server.Object{
		IDPtr:            id,
		TypeInd:          0xFEDC,
		TypeIndexPadding: 0x2468,
		Worth:            0x13579BDF,
		NetCode:          0x89ABCDEF,
		Extent:           0x10203040,
		Init:             adjacent,
		InitData:         initData,
		Collide:          adjacent,
	}
	objectInitDataSizeByTypeInd = func(ind int) *server.ObjectType {
		lookups++
		if ind != int(obj.TypeInd) {
			t.Fatalf("type lookup: got %#x, want %#x", ind, obj.TypeInd)
		}
		return &server.ObjectType{InitDataSize: uintptr(^uint32(0))}
	}

	if got := objectNetCodeC(obj); got != obj.NetCode {
		t.Fatalf("net code: got %#08x, want %#08x", got, obj.NetCode)
	}
	if got := objectTypeIndC(obj); got != obj.TypeInd {
		t.Fatalf("type index: got %#04x, want %#04x", got, obj.TypeInd)
	}
	if got := objectInitDataC(obj); got != initData {
		t.Fatalf("init data: got %p, want %p", got, initData)
	}
	if got := objectInitDataSizeC(obj); got != ^uint32(0) {
		t.Fatalf("init data size: got %#08x, want %#08x", got, ^uint32(0))
	}
	if got := objectIDC(obj); got != id {
		t.Fatalf("ID: got %p, want %p", got, id)
	}
	if lookups != 1 {
		t.Fatalf("non-nil object performed %d type lookups, want 1", lookups)
	}
	if obj.IDPtr != id || obj.TypeInd != 0xFEDC || obj.TypeIndexPadding != 0x2468 ||
		obj.Worth != 0x13579BDF || obj.NetCode != 0x89ABCDEF || obj.Extent != 0x10203040 ||
		obj.Init != adjacent || obj.InitData != initData || obj.Collide != adjacent {
		t.Fatal("nullable getter modified the object or an adjacent field")
	}

	objectInitDataSizeByTypeInd = func(int) *server.ObjectType {
		return nil
	}
	if got := objectInitDataSizeC(obj); got != 0 {
		t.Fatalf("missing object type size: got %#08x, want 0", got)
	}
}

func TestObjectHasSyncDataCWrapperPreservesWidth(t *testing.T) {
	oldHasSyncData := objectHasSyncData
	defer func() {
		objectHasSyncData = oldHasSyncData
	}()

	obj := &server.Object{
		TypeInd:            0xFEDC,
		TypeIndexPadding:   0x2468,
		LifetimeStartFrame: 0x13579BDF,
		StateFrame:         0x89ABCDEF,
	}
	var keys []uint32
	objectHasSyncData = func(got *server.Object, key uint32) bool {
		if got != obj {
			t.Fatalf("object: got %p, want %p", got, obj)
		}
		keys = append(keys, key)
		return key == ^uint32(0)
	}

	if !objectHasSyncDataC(obj, ^uint32(0)) {
		t.Fatal("maximum uint32 key: C wrapper returned false, want true")
	}
	if objectHasSyncDataC(obj, 0x80000000) {
		t.Fatal("high-bit key: C wrapper returned true, want false")
	}
	if len(keys) != 2 || keys[0] != ^uint32(0) || keys[1] != 0x80000000 {
		t.Fatalf("keys across CGo: got %#v, want [%#x %#x]", keys, ^uint32(0), uint32(0x80000000))
	}
	if obj.TypeInd != 0xFEDC || obj.TypeIndexPadding != 0x2468 || obj.LifetimeStartFrame != 0x13579BDF || obj.StateFrame != 0x89ABCDEF {
		t.Fatal("C wrapper modified the object or an adjacent field")
	}
}

func TestObjectRaiseCMatchesGo(t *testing.T) {
	tests := []struct {
		name string
		from float32
		to   float32
	}{
		{name: "changed", from: 2.5, to: 7.25},
		{name: "equal", from: 2.5, to: 2.5},
		{name: "negative zero", from: float32(math.Copysign(0, -1)), to: 0},
		{name: "source NaN is unordered", from: math.Float32frombits(0x7FC00001), to: 7.25},
		{name: "target NaN is unordered", from: 2.5, to: math.Float32frombits(0x7FC00002)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := &server.Object{
				ObjClass:        object.ClassPlayer,
				Elevation:       tc.from,
				KnownPlayerMask: 0x13579BDF,
				PendingSyncMask: 0x2468ACE0,
			}
			for i := range got.RecipientSyncFlags {
				got.RecipientSyncFlags[i] = 0xA5000000 | uint32(i<<4) | uint32(i&7)
			}
			want := *got
			want.Raise(tc.to)

			objectRaiseC(got, tc.to)
			if math.Float32bits(got.Elevation) != math.Float32bits(want.Elevation) {
				t.Errorf("elevation: C = %#08x, Go = %#08x", math.Float32bits(got.Elevation), math.Float32bits(want.Elevation))
			}
			if got.PendingSyncMask != want.PendingSyncMask {
				t.Errorf("Field38: C = %#08x, Go = %#08x", got.PendingSyncMask, want.PendingSyncMask)
			}
			if got.RecipientSyncFlags != want.RecipientSyncFlags {
				t.Errorf("Field140 differs: C = %#v, Go = %#v", got.RecipientSyncFlags, want.RecipientSyncFlags)
			}
			if got.KnownPlayerMask != want.KnownPlayerMask || got.ObjClass != want.ObjClass {
				t.Fatal("C overwrote state outside the original function contract")
			}
		})
	}
}

func TestObjectMarkAnimFrameCMatchesGo(t *testing.T) {
	got := &server.Object{
		ObjClass:        object.ClassImmobile,
		SyncAnimFrame:   0xAAAAAAAA,
		KnownPlayerMask: 0x13579BDF,
		PendingSyncMask: 0x2468ACE0,
	}
	for i := range got.RecipientSyncFlags {
		got.RecipientSyncFlags[i] = 0x5A000000 | uint32(i<<4) | uint32(i&7)
	}
	want := *got
	want.MarkAnimFrame(0xFEDCBA98)

	resultOffset := objectMarkAnimFrameC(got, 0xFEDCBA98)
	wantOffset := unsafe.Offsetof(server.Object{}.RecipientSyncFlags) + unsafe.Sizeof(server.Object{}.RecipientSyncFlags)
	if resultOffset != wantOffset {
		t.Errorf("return offset: C = %d, want %d", resultOffset, wantOffset)
	}
	if got.SyncAnimFrame != want.SyncAnimFrame || got.PendingSyncMask != want.PendingSyncMask {
		t.Errorf("frame/sync: C = (%#08x, %#08x), Go = (%#08x, %#08x)", got.SyncAnimFrame, got.PendingSyncMask, want.SyncAnimFrame, want.PendingSyncMask)
	}
	if got.RecipientSyncFlags != want.RecipientSyncFlags {
		t.Errorf("Field140 differs: C = %#v, Go = %#v", got.RecipientSyncFlags, want.RecipientSyncFlags)
	}
	if got.KnownPlayerMask != want.KnownPlayerMask || got.ObjClass != want.ObjClass {
		t.Fatal("C overwrote state outside the original function contract")
	}
}
