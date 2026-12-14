package server

import (
	"image"
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func playerDamageFixture4E17B0(t *testing.T) (*Object, *Object, unsafe.Pointer) {
	t.Helper()
	sound := unsafe.Pointer(new(byte))
	player := &Player{ArmorEquip: 0x405, WeaponEquip: 0x100}
	update := &PlayerUpdateData{Player: player, ArmorAbsorptionBits: math.Float32bits(0.03), State: PlayerState13}
	target := &Object{
		ObjClass:    object.ClassPlayer,
		ObjFlags:    object.FlagActive | object.FlagEnabled,
		UpdateData:  unsafe.Pointer(update),
		HealthData:  &HealthData{Cur: 20, Baseline: 20, Max: 20},
		DamageSound: sound,
	}
	source := monsterActionTestObject50A910(t)
	source.ObjClass = object.ClassMonster
	source.PreviousPosition.X = 44
	return target, source, sound
}

func playerDamageRuntime4E17B0(t *testing.T, sound unsafe.Pointer, damages *[]int32) PlayerDamageRuntime4E17B0 {
	t.Helper()
	return PlayerDamageRuntime4E17B0{
		Frame:                   func() uint32 { return 700 },
		QuestMode:               func() bool { return false },
		QuestDamageScale:        func() float32 { return 1 },
		GodMode:                 func() bool { return false },
		IsEnemy:                 func(*Object, *Object) bool { return true },
		BuffOff:                 func(*Object, EnchantID) {},
		ItemArmorValue:          func(*Object) float32 { return 0.01 },
		FireProtection:          func(*Object) float64 { return 0 },
		PlayerDamageSoundC:      sound,
		BlockSourceExcluded:     func(*Object) bool { return false },
		BlockSourceOnlyExcluded: func(*Object) bool { return false },
		BlockDirection:          func(*Object, types.Pointf) bool { return false },
		DamageClear: func(target *Object, damage int32) {
			*damages = append(*damages, damage)
			if int32(target.HealthData.Cur) <= damage {
				target.HealthData.Cur = 0
			} else {
				target.HealthData.Cur -= uint16(damage)
			}
		},
		Unsupported: func(reason string, _, _, _ *Object, _ int32, _ object.DamageType) {
			t.Fatalf("unexpected unsupported branch: %s", reason)
		},
	}
}

func TestPlayerDamageNative4E17B0SourceLessLava(t *testing.T) {
	target, _, sound := playerDamageFixture4E17B0(t)
	target.UpdateDataPlayer().ArmorAbsorptionBits = 0
	target.DamageOrigin.X = 99
	var damages []int32
	var events []string
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.QuestMode = func() bool { return true }
	runtime.QuestDamageScale = func() float32 {
		events = append(events, "quest-scale")
		return 0.5
	}
	runtime.FireProtection = func(got *Object) float64 {
		if got != target {
			t.Fatalf("FireProtection(%p), want %p", got, target)
		}
		events = append(events, "fire-protection")
		return 0.25
	}
	runtime.Audio = func(id int, got *Object) {
		if id != 104 || got != target {
			t.Fatalf("Audio(%d,%p), want (104,%p)", id, got, target)
		}
		events = append(events, "fire-sound")
	}
	runtime.BuffOff = func(got *Object, enchant EnchantID) {
		if got != target || enchant != playerDamageInvisibleEnchant4E17B0 {
			t.Fatalf("BuffOff(%p,%d)", got, enchant)
		}
		events = append(events, "buff-off")
	}
	runtime.PlayerDamageSound = func(gotTarget, gotSource *Object) {
		if gotTarget != target || gotSource != nil {
			t.Fatalf("PlayerDamageSound(%p,%p), want (%p,nil)", gotTarget, gotSource, target)
		}
		events = append(events, "damage-sound")
	}
	if handled, result := PlayerDamageNative4E17B0(target, nil, nil, 5, object.DamageLava, runtime); !handled || !result {
		t.Fatalf("source-less LAVA = handled:%t result:%t", handled, result)
	}
	// Quest scales the hit to 2. Original fire protection truncates 1.5 to 1.
	if len(damages) != 1 || damages[0] != 1 {
		t.Fatalf("LAVA damages = %v, want [1]", damages)
	}
	wantEvents := []string{"quest-scale", "fire-protection", "fire-sound", "buff-off", "damage-sound"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %v, want %v", events, wantEvents)
	}
	update := target.UpdateDataPlayer()
	if update.LastHitKind != 2 || update.LastHitCode != uint32(object.DamageLava) ||
		target.DamageOrigin != (types.Pointf{}) || target.DamageSource != nil || target.DamageType != uint32(object.DamageLava) || target.DamageFrame != 700 {
		t.Fatalf("LAVA metadata = marker:%#x/%#x pos:%v source:%p type:%d frame:%d",
			update.LastHitCode, update.LastHitKind, target.DamageOrigin, target.DamageSource, target.DamageType, target.DamageFrame)
	}
}

func TestPlayerDamageNative4E17B0WorldFlameCollision(t *testing.T) {
	target, _, sound := playerDamageFixture4E17B0(t)
	target.UpdateDataPlayer().ArmorAbsorptionBits = 0
	target.DamageOrigin = types.Ptf(99, 77)
	flame := &Object{ObjClass: object.ClassFire, PreviousPosition: types.Ptf(12, 34)}
	var damages []int32
	var events []string
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.QuestMode = func() bool { return true }
	runtime.QuestDamageScale = func() float32 {
		events = append(events, "quest-scale")
		return 0.5
	}
	runtime.FireProtection = func(got *Object) float64 {
		if got != target {
			t.Fatalf("FireProtection(%p), want %p", got, target)
		}
		events = append(events, "fire-protection")
		return 0.25
	}
	runtime.Audio = func(id int, got *Object) {
		if id != 104 || got != target {
			t.Fatalf("Audio(%d,%p), want (104,%p)", id, got, target)
		}
		events = append(events, "fire-sound")
	}
	runtime.BuffOff = func(*Object, EnchantID) {
		t.Fatal("world FLAME must not remove invisibility")
	}
	runtime.PlayerDamageSound = func(gotTarget, gotSource *Object) {
		if gotTarget != target || gotSource != flame {
			t.Fatalf("PlayerDamageSound(%p,%p), want (%p,%p)", gotTarget, gotSource, target, flame)
		}
		events = append(events, "damage-sound")
	}
	// The stock Flame collision callback supplies the Flame as both source and
	// weapon. Keep this shape aligned with the live collision dispatcher.
	if handled, result := PlayerDamageNative4E17B0(target, flame, flame, 12, object.DamageFlame, runtime); !handled || !result {
		t.Fatalf("world FLAME = handled:%t result:%t", handled, result)
	}
	if !reflect.DeepEqual(damages, []int32{4}) {
		t.Fatalf("FLAME damages = %v, want [4]", damages)
	}
	wantEvents := []string{"quest-scale", "fire-protection", "fire-sound", "damage-sound"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %v, want %v", events, wantEvents)
	}
	update := target.UpdateDataPlayer()
	if update.LastHitKind != 2 || update.LastHitCode != uint32(object.DamageFlame) ||
		target.DamageOrigin != (types.Pointf{}) || target.DamageSource != flame ||
		target.DamageType != uint32(object.DamageFlame) || target.DamageFrame != 700 {
		t.Fatalf("FLAME metadata = marker:%#x/%#x pos:%v source:%p type:%d frame:%d",
			update.LastHitCode, update.LastHitKind, target.DamageOrigin, target.DamageSource, target.DamageType, target.DamageFrame)
	}
}

func TestPlayerDamageNative4E17B0LavaDamagesEquippedArmor(t *testing.T) {
	target, _, sound := playerDamageFixture4E17B0(t)
	target.UpdateDataPlayer().ArmorAbsorptionBits = math.Float32bits(0.5)
	carry := damageArmorCarryFixture4E17B0(0.4)
	armor := &Object{
		ObjClass:   object.ClassArmor,
		ObjFlags:   object.FlagEquipped,
		Damage:     unsafe.Pointer(new(byte)),
		HealthData: &HealthData{Cur: 10, Max: 10},
		UpdateData: unsafe.Pointer(carry),
		InitData:   unsafe.Pointer(&ModifierInitData{}),
	}
	target.InvFirstItem = armor
	var damages []int32
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.ItemArmorValue = func(got *Object) float32 {
		if got != armor {
			t.Fatalf("ItemArmorValue(%p), want %p", got, armor)
		}
		return 0.5
	}
	runtime.CanDamageArmor = func(got *Object) bool { return got == armor }
	var reported bool
	runtime.DamageArmor = func(got, source, weapon *Object, damage int32, typ object.DamageType) bool {
		if got != armor || source != nil || weapon != nil || damage != 2 || typ != object.DamageLava {
			t.Fatalf("DamageArmor(%p,%p,%p,%d,%d)", got, source, weapon, damage, typ)
		}
		got.HealthData.Cur -= uint16(damage)
		return true
	}
	runtime.ReportArmorHealth = func(owner, got *Object, before, after uint16) {
		if owner != target || got != armor || before != 10 || after != 8 {
			t.Fatalf("ReportArmorHealth(%p,%p,%d,%d)", owner, got, before, after)
		}
		reported = true
	}
	if handled, result := PlayerDamageNative4E17B0(target, nil, nil, 2, object.DamageLava, runtime); !handled || !result {
		t.Fatalf("armored LAVA = handled:%t result:%t", handled, result)
	}
	_, wantCarryBits := itemDurabilityHistoricalExpected(t, 2, 0.4)
	wantCarry := math.Float32frombits(wantCarryBits)
	if armor.HealthData.Cur != 8 || math.Float32bits(*carry) != math.Float32bits(wantCarry) || !reported {
		t.Fatalf("armor state = hp:%d carry:%v reported:%t", armor.HealthData.Cur, *carry, reported)
	}
	if !reflect.DeepEqual(damages, []int32{2}) {
		t.Fatalf("player damages = %v, want [2]", damages)
	}
}

func TestPlayerDamageNative4E17B0AppliesArmorDurabilityModifier(t *testing.T) {
	target, _, sound := playerDamageFixture4E17B0(t)
	target.UpdateDataPlayer().ArmorAbsorptionBits = math.Float32bits(0.5)
	carry := damageArmorCarryFixture4E17B0(0.25)
	modifier := &ModifierEff{Defend: ModifierEffFnc{Callback: unsafe.Pointer(new(byte))}}
	init := &ModifierInitData{}
	init.Modifiers[1] = modifier
	armor := &Object{
		ObjClass:   object.ClassArmor,
		ObjFlags:   object.FlagEquipped,
		Damage:     unsafe.Pointer(new(byte)),
		HealthData: &HealthData{Cur: 10, Max: 10},
		UpdateData: unsafe.Pointer(carry),
		InitData:   unsafe.Pointer(init),
	}
	target.InvFirstItem = armor
	var damages []int32
	var modifierCalls int
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.CanApplyArmorDefend = func(m *ModifierEff) bool { return m == modifier }
	runtime.ItemArmorValue = func(got *Object) float32 {
		if got != armor {
			t.Fatalf("ItemArmorValue(%p), want %p", got, armor)
		}
		return 0.5
	}
	runtime.ApplyArmorDefend = func(gotModifier *ModifierEff, gotItem, gotOwner, gotEffective, gotSource *Object, value *float32) bool {
		if gotModifier != modifier || gotItem != armor || gotOwner != target || gotEffective != nil || gotSource != nil {
			t.Fatalf("ApplyArmorDefend(%p,%p,%p,%p,%p)", gotModifier, gotItem, gotOwner, gotEffective, gotSource)
		}
		modifierCalls++
		*value *= 0.5
		return true
	}
	runtime.CanDamageArmor = func(got *Object) bool { return got == armor }
	runtime.DamageArmor = func(got, source, weapon *Object, damage int32, typ object.DamageType) bool {
		if got != armor || source != nil || weapon != nil || damage != 1 || typ != object.DamageLava {
			t.Fatalf("DamageArmor(%p,%p,%p,%d,%d)", got, source, weapon, damage, typ)
		}
		got.HealthData.Cur -= uint16(damage)
		return true
	}
	if handled, result := PlayerDamageNative4E17B0(target, nil, nil, 3, object.DamageLava, runtime); !handled || !result {
		t.Fatalf("modified armor LAVA = handled:%t result:%t", handled, result)
	}
	if modifierCalls != 1 || armor.HealthData.Cur != 9 || math.Float32bits(*carry) != math.Float32bits(0.75) {
		t.Fatalf("armor modifier state = calls:%d hp:%d carry:%v", modifierCalls, armor.HealthData.Cur, *carry)
	}
	if !reflect.DeepEqual(damages, []int32{3}) {
		t.Fatalf("player damages = %v, want [3]", damages)
	}
}

func TestPlayerDamageNative4E17B0RejectsUnsupportedArmorModifierBeforeMutation(t *testing.T) {
	target, _, sound := playerDamageFixture4E17B0(t)
	target.UpdateDataPlayer().ArmorAbsorptionBits = math.Float32bits(0.5)
	carry := float32(0.25)
	init := &ModifierInitData{}
	init.Modifiers[1] = &ModifierEff{Defend: ModifierEffFnc{Callback: unsafe.Pointer(new(byte))}}
	armor := &Object{
		ObjClass:   object.ClassArmor,
		ObjFlags:   object.FlagEquipped,
		Damage:     unsafe.Pointer(new(byte)),
		HealthData: &HealthData{Cur: 10, Max: 10},
		UpdateData: unsafe.Pointer(&carry),
		InitData:   unsafe.Pointer(init),
	}
	target.InvFirstItem = armor
	var damages []int32
	var reason string
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.ItemArmorValue = func(*Object) float32 { t.Fatal("lookup ran during admission"); return 0 }
	runtime.CanDamageArmor = func(*Object) bool { return true }
	runtime.DamageArmor = func(*Object, *Object, *Object, int32, object.DamageType) bool {
		t.Fatal("unsupported armor mutated HP")
		return false
	}
	runtime.CanApplyArmorDefend = func(*ModifierEff) bool { return false }
	runtime.ApplyArmorDefend = func(*ModifierEff, *Object, *Object, *Object, *Object, *float32) bool {
		t.Fatal("Defend ran during admission")
		return false
	}
	runtime.Unsupported = func(got string, _, _, _ *Object, _ int32, _ object.DamageType) {
		reason = got
	}
	if handled, result := PlayerDamageNative4E17B0(target, nil, nil, 3, object.DamageLava, runtime); handled || result {
		t.Fatalf("unsupported armor modifier = handled:%t result:%t", handled, result)
	}
	if reason != "armor durability callback" || armor.HealthData.Cur != 10 ||
		math.Float32bits(carry) != math.Float32bits(0.25) || len(damages) != 0 || target.UpdateDataPlayer().LastHitKind != 0 {
		t.Fatalf("failed-closed armor state = reason:%q hp:%d carry:%v damages:%v marker:%d",
			reason, armor.HealthData.Cur, carry, damages, target.UpdateDataPlayer().LastHitKind)
	}
}

func TestPlayerDamageNative4E17B0LavaFallbackUsesOriginalProtectionScaling(t *testing.T) {
	target, _, sound := playerDamageFixture4E17B0(t)
	target.UpdateDataPlayer().ArmorAbsorptionBits = 0
	var damages []int32
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	protection := math.Float32frombits(0x3defaf0d)
	runtime.FireProtection = func(*Object) float64 { return float64(protection) }
	if handled, result := PlayerDamageNative4E17B0(target, nil, nil, 5413, object.DamageLava, runtime); !handled || !result {
		t.Fatalf("source-less LAVA = handled:%t result:%t", handled, result)
	}
	if !reflect.DeepEqual(damages, []int32{4779}) {
		t.Fatalf("LAVA fallback damages = %v, want [4779] from 004E0B30", damages)
	}
}

func TestPlayerDamageNative4E17B0SourceLessPoisonSkipsEquipment(t *testing.T) {
	target, _, sound := playerDamageFixture4E17B0(t)
	target.UpdateDataPlayer().Player.ArmorEquip = 0x3000000
	target.Buffs |= 1 << playerDamageShieldEnchant4E17B0
	target.DamageOrigin.X = 99
	carry := float32(0.4)
	armor := &Object{
		ObjClass:   object.ClassArmor,
		ObjFlags:   object.FlagEquipped,
		HealthData: &HealthData{Cur: 10, Max: 10},
		UpdateData: unsafe.Pointer(&carry),
		InitData:   unsafe.Pointer(&ModifierInitData{}),
	}
	target.InvFirstItem = armor
	var damages []int32
	var events []string
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.QuestMode = func() bool { return true }
	runtime.QuestDamageScale = func() float32 {
		events = append(events, "quest-scale")
		return 0.25
	}
	runtime.ItemArmorValue = func(*Object) float32 { t.Fatal("poison damaged armor"); return 0 }
	runtime.FireProtection = func(*Object) float64 { t.Fatal("poison checked fire protection"); return 0 }
	runtime.BuffOff = func(*Object, EnchantID) { t.Fatal("source-less poison removed invisibility") }
	runtime.PlayerDamageSound = func(gotTarget, gotSource *Object) {
		if gotTarget != target || gotSource != nil {
			t.Fatalf("PlayerDamageSound(%p,%p), want (%p,nil)", gotTarget, gotSource, target)
		}
		events = append(events, "damage-sound")
	}
	if handled, result := PlayerDamageNative4E17B0(target, nil, nil, 1, object.DamagePoison, runtime); !handled || !result {
		t.Fatalf("source-less POISON = handled:%t result:%t", handled, result)
	}
	if !reflect.DeepEqual(damages, []int32{1}) || target.HealthData.Cur != 19 {
		t.Fatalf("POISON damages = %v, player health = %d", damages, target.HealthData.Cur)
	}
	if !reflect.DeepEqual(events, []string{"quest-scale", "damage-sound"}) {
		t.Fatalf("events = %v", events)
	}
	if armor.HealthData.Cur != 10 || math.Float32bits(carry) != math.Float32bits(0.4) {
		t.Fatalf("armor changed: hp:%d carry:%v", armor.HealthData.Cur, carry)
	}
	update := target.UpdateDataPlayer()
	if update.LastHitKind != 2 || update.LastHitCode != uint32(object.DamagePoison) ||
		target.DamageOrigin != (types.Pointf{}) || target.DamageSource != nil || target.DamageType != uint32(object.DamagePoison) || target.DamageFrame != 700 {
		t.Fatalf("POISON metadata = marker:%#x/%#x pos:%v source:%p type:%d frame:%d",
			update.LastHitCode, update.LastHitKind, target.DamageOrigin, target.DamageSource, target.DamageType, target.DamageFrame)
	}
}

func TestPlayerDamageNative4E17B0SpiderBiteSequence(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	for i := 0; i < 3; i++ {
		carry := new(WeaponArmorUpdateData)
		item := &Object{
			ObjClass:    object.ClassArmor,
			ObjFlags:    object.FlagEquipped,
			Damage:      unsafe.Pointer(new(byte)),
			HealthData:  &HealthData{Cur: 10, Max: 10},
			UpdateData:  unsafe.Pointer(carry),
			InitData:    unsafe.Pointer(&ModifierInitData{}),
			InvNextItem: target.InvFirstItem,
		}
		target.InvFirstItem = item
	}
	var damages []int32
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.CanDamageArmor = func(item *Object) bool { return item.Damage != nil }
	runtime.DamageArmor = func(item, attacker, weapon *Object, amount int32, typ object.DamageType) bool {
		if attacker != source || weapon != source || typ != object.DamageBite {
			t.Fatal("BITE armor arguments")
		}
		item.HealthData.Cur -= uint16(amount)
		return true
	}
	for i := 0; i < 7; i++ {
		handled, result := PlayerDamageNative4E17B0(target, source, source, 3, object.DamageBite, runtime)
		if !handled || !result {
			t.Fatalf("hit %d = handled:%t result:%t", i, handled, result)
		}
	}
	// Seven unchanged-original startup executions retain the exact carry chain.
	want := []int32{2, 3, 3, 3, 3, 3, 3}
	if len(damages) != len(want) {
		t.Fatalf("damages = %v, want %v", damages, want)
	}
	for i := range want {
		if damages[i] != want[i] {
			t.Fatalf("damages = %v, want %v", damages, want)
		}
	}
	if target.HealthData.Cur != 0 || target.DamageSource != source || target.DamageType != uint32(object.DamageBite) ||
		target.DamageFrame != 700 || target.DamageOrigin.X != 44 {
		t.Fatalf("final target state = hp:%d source:%p type:%d frame:%d pos:%v",
			target.HealthData.Cur, target.DamageSource, target.DamageType, target.DamageFrame, target.DamageOrigin)
	}
	update := target.UpdateDataPlayer()
	if update.LastHitKind != 2 || update.LastHitCode != uint32(object.DamageBite) {
		t.Fatalf("damage marker = %#x/%#x", update.LastHitCode, update.LastHitKind)
	}
}

func TestPlayerDamageNative4E17B0MonsterMissileImpact(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	target.UpdateDataPlayer().ArmorAbsorptionBits = math.Float32bits(0.2)
	missile := &Object{
		ObjClass:         object.ClassMissile,
		PreviousPosition: types.Pointf{X: 91, Y: 37},
	}
	var damages []int32
	var soundCalls int
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.PlayerDamageSound = func(gotTarget, gotWeapon *Object) {
		if gotTarget != target || gotWeapon != missile {
			t.Fatalf("PlayerDamageSound(%p,%p), want (%p,%p)", gotTarget, gotWeapon, target, missile)
		}
		soundCalls++
	}

	if handled, result := PlayerDamageNative4E17B0(target, source, missile, 15, object.DamageImpact, runtime); !handled || !result {
		t.Fatalf("monster missile IMPACT = handled:%t result:%t", handled, result)
	}
	// The original DAMAGE_IMPACT path at 004E1F84 and 004E20F0 truncates
	// the binary32 result of 15 * (1 - float32(0.2)) to 11.
	if !reflect.DeepEqual(damages, []int32{11}) || target.HealthData.Cur != 9 {
		t.Fatalf("missile damage = calls:%v health:%d, want [11]/9", damages, target.HealthData.Cur)
	}
	update := target.UpdateDataPlayer()
	if update.DamageCarryBits != 0x3f7ffff0 {
		t.Fatalf("missile carry = %08x, want original 3f7ffff0", update.DamageCarryBits)
	}
	if update.LastHitKind != 1 || update.LastHitCode != uint32(missile.TypeInd) ||
		target.DamageOrigin != missile.PreviousPosition || target.DamageSource != missile ||
		target.DamageType != uint32(object.DamageImpact) || target.DamageFrame != 700 {
		t.Fatalf("IMPACT metadata = marker:%#x/%#x pos:%v source:%p type:%d frame:%d",
			update.LastHitCode, update.LastHitKind, target.DamageOrigin, target.DamageSource, target.DamageType, target.DamageFrame)
	}
	if source.UpdateDataMonster().PendingHitFrame != 700 || soundCalls != 1 {
		t.Fatalf("source combat state = frame:%d sound calls:%d", source.UpdateDataMonster().PendingHitFrame, soundCalls)
	}
}

func TestPlayerDamageNative4E17B0SentryGlobeZapRay(t *testing.T) {
	target, _, sound := playerDamageFixture4E17B0(t)
	target.HealthData = &HealthData{Cur: 600, Max: 600}
	target.UpdateDataPlayer().ArmorAbsorptionBits = math.Float32bits(0.75)
	armor := &Object{
		ObjClass:   object.ClassArmor,
		ObjFlags:   object.FlagEquipped,
		HealthData: &HealthData{Cur: 10, Max: 10},
		// ZAP_RAY skips armor wear, but the later flags-only Defend
		// traversal still reads the stock item's modifier init base.
		InitData: unsafe.Pointer(&ModifierInitData{}),
	}
	target.InvFirstItem = armor
	source := &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&PlayerUpdateData{Player: &Player{}})}
	const sentryType = uint16(0x51)
	sentry := &Object{
		TypeInd:          sentryType,
		ObjClass:         object.ClassSimple | object.ClassImmobile,
		PreviousPosition: types.Pointf{X: 91, Y: 37},
	}
	var damages []int32
	var events []string
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.GameplayFlag1 = func() bool { return false }
	runtime.SentryGlobeType = sentryType
	runtime.GameBallType = 0x52
	runtime.ItemArmorValue = func(*Object) float32 {
		t.Fatal("SentryGlobe ZAP_RAY damaged equipped armor")
		return 0
	}
	runtime.BuffOff = func(got *Object, enchant EnchantID) {
		if got != target || enchant != playerDamageInvisibleEnchant4E17B0 {
			t.Fatalf("BuffOff(%p,%d), want (%p,%d)", got, enchant, target, playerDamageInvisibleEnchant4E17B0)
		}
		events = append(events, "buff-off")
	}
	runtime.PlayerDamageSound = func(gotTarget, gotWeapon *Object) {
		if gotTarget != target || gotWeapon != sentry {
			t.Fatalf("PlayerDamageSound(%p,%p), want (%p,%p)", gotTarget, gotWeapon, target, sentry)
		}
		events = append(events, "damage-sound")
	}
	runtime.PlayerSetState = func(got *Object, state PlayerState) bool {
		if got != target || state != PlayerStateRecoil {
			t.Fatalf("PlayerSetState(%p,%d), want (%p,%d)", got, state, target, PlayerStateRecoil)
		}
		got.UpdateDataPlayer().State = state
		events = append(events, "hurt-state")
		return true
	}
	runtime.DamageClear = func(got *Object, damage int32) {
		if got != target || damage != 500 {
			t.Fatalf("DamageClear(%p,%d), want (%p,500)", got, damage, target)
		}
		damages = append(damages, damage)
		got.HealthData.Cur -= uint16(damage)
		events = append(events, "damage")
	}
	bindPlayerZapRayDefault4E17B0(&runtime)
	if handled, result := PlayerDamageNative4E17B0(target, source, sentry, 500, object.DamageZapRay, runtime); !handled || !result {
		t.Fatalf("SentryGlobe ZAP_RAY = handled:%t result:%t", handled, result)
	}
	if !reflect.DeepEqual(events, []string{"buff-off", "damage-sound", "hurt-state", "damage"}) {
		t.Fatalf("SentryGlobe events = %v", events)
	}
	if !reflect.DeepEqual(damages, []int32{500}) || target.HealthData.Cur != 100 || armor.HealthData.Cur != 10 {
		t.Fatalf("SentryGlobe damage = %v player:%d armor:%d", damages, target.HealthData.Cur, armor.HealthData.Cur)
	}
	update := target.UpdateDataPlayer()
	if update.LastHitKind != 1 || update.LastHitCode != uint32(sentry.TypeInd) ||
		update.State != PlayerStateRecoil || target.DamageOrigin != sentry.PreviousPosition || target.DamageSource != sentry ||
		target.DamageType != uint32(object.DamageZapRay) || target.DamageFrame != 700 {
		t.Fatalf("SentryGlobe metadata = marker:%#x/%#x state:%d pos:%v source:%p type:%d frame:%d",
			update.LastHitCode, update.LastHitKind, update.State, target.DamageOrigin, target.DamageSource, target.DamageType, target.DamageFrame)
	}
}

func TestPlayerDamageNative4E17B0SentryGlobeSuppressesFriendlyZapRay(t *testing.T) {
	target, _, sound := playerDamageFixture4E17B0(t)
	target.HealthData = &HealthData{Cur: 600, Max: 600}
	target.DamageOrigin = types.Pointf{X: 12, Y: 34}
	source := &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&PlayerUpdateData{Player: &Player{}})}
	const sentryType = uint16(0x51)
	sentry := &Object{TypeInd: sentryType, ObjClass: object.ClassSimple | object.ClassImmobile}
	var damages []int32
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.GameplayFlag1 = func() bool { return false }
	runtime.SentryGlobeType = sentryType
	runtime.GameBallType = 0x52
	runtime.IsEnemy = func(gotTarget, gotSource *Object) bool {
		if gotTarget != target || gotSource != source {
			t.Fatalf("IsEnemy(%p,%p), want (%p,%p)", gotTarget, gotSource, target, source)
		}
		return false
	}
	runtime.BuffOff = func(*Object, EnchantID) { t.Fatal("friendly SentryGlobe hit removed invisibility") }
	runtime.PlayerDamageSound = func(*Object, *Object) { t.Fatal("friendly SentryGlobe hit played damage sound") }
	runtime.PlayerSetState = func(*Object, PlayerState) bool {
		t.Fatal("friendly SentryGlobe hit changed player state")
		return false
	}
	runtime.DamageClear = func(*Object, int32) { t.Fatal("friendly SentryGlobe hit dealt damage") }
	bindPlayerZapRayDefault4E17B0(&runtime)
	if handled, result := PlayerDamageNative4E17B0(target, source, sentry, 500, object.DamageZapRay, runtime); !handled || !result {
		t.Fatalf("friendly SentryGlobe ZAP_RAY = handled:%t result:%t", handled, result)
	}
	update := target.UpdateDataPlayer()
	if len(damages) != 0 || target.HealthData.Cur != 600 || update.LastHitKind != 1 ||
		update.LastHitCode != uint32(sentry.TypeInd) ||
		target.DamageOrigin != (types.Pointf{X: 12, Y: 34}) || target.DamageSource != nil {
		t.Fatalf("friendly SentryGlobe state = damage:%v health:%d marker:%#x/%#x pos:%v source:%p",
			damages, target.HealthData.Cur, update.LastHitCode, update.LastHitKind, target.DamageOrigin, target.DamageSource)
	}
}

func TestPlayerDamageNative4E17B0SentryGlobeGameBallFailsClosed(t *testing.T) {
	target, _, sound := playerDamageFixture4E17B0(t)
	target.HealthData = &HealthData{Cur: 600, Max: 600}
	source := &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&PlayerUpdateData{Player: &Player{}})}
	const (
		sentryType   = uint16(0x51)
		gameBallType = uint16(0x52)
	)
	sentry := &Object{TypeInd: sentryType, ObjClass: object.ClassSimple | object.ClassImmobile}
	target.OwnedFirst = &Object{TypeInd: gameBallType}
	beforeTarget := *target
	beforeUpdate := *target.UpdateDataPlayer()
	var reason string
	runtime := playerDamageRuntime4E17B0(t, sound, new([]int32))
	runtime.GameplayFlag1 = func() bool { return false }
	runtime.SentryGlobeType = sentryType
	runtime.GameBallType = gameBallType
	runtime.PlayerDamageSound = func(*Object, *Object) { t.Fatal("unsupported GameBall reached damage sound") }
	runtime.PlayerSetState = func(*Object, PlayerState) bool {
		t.Fatal("unsupported GameBall drop changed player state")
		return false
	}
	runtime.Unsupported = func(got string, _, _, _ *Object, _ int32, _ object.DamageType) { reason = got }
	bindPlayerZapRayDefault4E17B0(&runtime)
	if handled, result := PlayerDamageNative4E17B0(target, source, sentry, 500, object.DamageZapRay, runtime); !handled || !result {
		t.Fatalf("SentryGlobe GameBall = handled:%t result:%t", handled, result)
	}
	if reason != "GameBall drop" {
		t.Fatalf("SentryGlobe GameBall reason = %q", reason)
	}
	// The common entry/defense prefix already ran. Fail before HP/drop
	// side effects, without rolling back its distinct-weapon marker.
	beforeUpdate.LastHitKind, beforeUpdate.LastHitCode = 1, uint32(sentryType)
	if *target != beforeTarget || *target.UpdateDataPlayer() != beforeUpdate {
		t.Fatal("unsupported GameBall drop changed state beyond its executed prefix")
	}
}

func TestPlayerDamageNative4E17B0ReflectShieldMissile(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	target.Buffs |= 1 << playerDamageReflectEnchant4E17B0
	target.WorldPosition = types.Pointf{X: 10, Y: 20}
	update := target.UpdateDataPlayer()
	update.LastHitKind = 9
	missile := &Object{
		ObjClass:      object.ClassMissile,
		ObjSubClass:   object.SubClass(2),
		WorldPosition: types.Pointf{X: 91, Y: 37},
	}
	var damages []int32
	var events []string
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.BlockDirection = func(got *Object, pos types.Pointf) bool {
		if got != target || pos != missile.WorldPosition {
			t.Fatalf("Reflect Shield direction = (%p,%v), want (%p,%v)", got, pos, target, missile.WorldPosition)
		}
		events = append(events, "direction")
		return true
	}
	runtime.ProjectileReflect = func(gotMissile, gotTarget *Object) {
		if gotMissile != missile || gotTarget != target {
			t.Fatalf("Reflect Shield reflect = (%p,%p), want (%p,%p)", gotMissile, gotTarget, missile, target)
		}
		events = append(events, "reflect")
	}
	runtime.ClearOwner = func(got *Object) {
		if got != missile {
			t.Fatalf("Reflect Shield clear owner = %p, want %p", got, missile)
		}
		events = append(events, "clear-owner")
	}
	runtime.SetOwner = func(owner, got *Object) {
		if owner != target || got != missile {
			t.Fatalf("Reflect Shield set owner = (%p,%p), want (%p,%p)", owner, got, target, missile)
		}
		events = append(events, "set-owner")
	}
	runtime.ChangeOwner = func(gotMissile, gotTarget *Object) {
		if gotMissile != missile || gotTarget != target {
			t.Fatalf("Reflect Shield change owner = (%p,%p), want (%p,%p)", gotMissile, gotTarget, missile, target)
		}
		events = append(events, "change-owner")
	}
	runtime.PointFX = func(int, types.Pointf) {
		t.Fatal("IMPACT reflection sent ZapRay point FX")
	}
	runtime.Audio = func(id int, got *Object) {
		if id != 122 || got != target {
			t.Fatalf("Reflect Shield audio = (%d,%p), want (122,%p)", id, got, target)
		}
		events = append(events, "audio")
	}

	if handled, result := PlayerDamageNative4E17B0(target, source, missile, 15, object.DamageImpact, runtime); !handled || result {
		t.Fatalf("Reflect Shield missile = handled:%t result:%t", handled, result)
	}
	wantEvents := []string{"direction", "reflect", "clear-owner", "set-owner", "change-owner", "audio"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("Reflect Shield events = %v, want %v", events, wantEvents)
	}
	if len(damages) != 0 || target.HealthData.Cur != 20 || update.LastHitKind != 0 {
		t.Fatalf("Reflect Shield state = damage:%v health:%d marker:%d", damages, target.HealthData.Cur, update.LastHitKind)
	}
}

func TestPlayerDamageNative4E17B0ReflectShieldZapRay(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	target.Buffs |= 1 << playerDamageReflectEnchant4E17B0
	target.WorldPosition = types.Pointf{X: 10, Y: 20}
	source.WorldPosition = types.Pointf{X: 31, Y: 47}
	update := target.UpdateDataPlayer()
	update.LastHitKind = 8
	var damages []int32
	var events []string
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.BlockDirection = func(got *Object, pos types.Pointf) bool {
		if got != target || pos != source.WorldPosition {
			t.Fatalf("ZapRay direction = (%p,%v), want (%p,%v)", got, pos, target, source.WorldPosition)
		}
		events = append(events, "direction")
		return true
	}
	runtime.ProjectileReflect = func(*Object, *Object) {
		t.Fatal("non-missile ZapRay reflected a projectile")
	}
	runtime.PointFX = func(id int, pos types.Pointf) {
		if id != 132 || pos != target.WorldPosition {
			t.Fatalf("ZapRay point FX = (%d,%v), want (132,%v)", id, pos, target.WorldPosition)
		}
		events = append(events, "point-fx")
	}
	runtime.Audio = func(id int, got *Object) {
		if id != 122 || got != target {
			t.Fatalf("ZapRay audio = (%d,%p), want (122,%p)", id, got, target)
		}
		events = append(events, "audio")
	}

	if handled, result := PlayerDamageNative4E17B0(target, source, nil, 7, object.DamageZapRay, runtime); !handled || result {
		t.Fatalf("Reflect Shield ZapRay = handled:%t result:%t", handled, result)
	}
	if !reflect.DeepEqual(events, []string{"direction", "point-fx", "audio"}) {
		t.Fatalf("ZapRay events = %v", events)
	}
	if len(damages) != 0 || target.HealthData.Cur != 20 || update.LastHitKind != 0 {
		t.Fatalf("ZapRay state = damage:%v health:%d marker:%d", damages, target.HealthData.Cur, update.LastHitKind)
	}
}

func TestPlayerDamageNative4E17B0ReflectShieldPreflightPreservesEntryPrefix(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	target.Buffs |= 1 << playerDamageReflectEnchant4E17B0
	update := target.UpdateDataPlayer()
	update.LastHitKind = 6
	missile := &Object{
		ObjClass:      object.ClassMissile,
		ObjSubClass:   object.SubClass(2),
		WorldPosition: types.Pointf{X: 91, Y: 37},
	}
	beforeTarget := *target
	beforeUpdate := *update
	beforeMissile := *missile
	var reason string
	runtime := playerDamageRuntime4E17B0(t, sound, new([]int32))
	runtime.Unsupported = func(got string, _, _, _ *Object, _ int32, _ object.DamageType) { reason = got }
	runtime.BlockDirection = func(*Object, types.Pointf) bool { return true }
	runtime.ProjectileReflect = func(*Object, *Object) { t.Fatal("unsupported Reflect Shield reflected missile") }
	runtime.ClearOwner = func(*Object) { t.Fatal("unsupported Reflect Shield cleared owner") }
	runtime.SetOwner = func(*Object, *Object) { t.Fatal("unsupported Reflect Shield set owner") }
	runtime.Audio = func(int, *Object) { t.Fatal("unsupported Reflect Shield played audio") }

	if handled, result := PlayerDamageNative4E17B0(target, source, missile, 15, object.DamageImpact, runtime); handled || result || reason != "missing Reflect Shield effect service" {
		t.Fatalf("unsupported Reflect Shield = handled:%t result:%t reason:%q", handled, result, reason)
	}
	// 004E18C4 precedes Reflect effect admission; do not roll back the clear.
	beforeUpdate.LastHitKind = 0
	if *target != beforeTarget || *update != beforeUpdate || *missile != beforeMissile {
		t.Fatal("unsupported Reflect Shield changed more than the entry marker")
	}
}

func TestPlayerDamageNative4E17B0CoopSelfDamageSuppression(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	source.ObjOwner = target
	update := target.UpdateDataPlayer()
	update.LastHitKind = 5
	var damages []int32
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.CoopMode = func() bool { return true }

	if handled, result := PlayerDamageNative4E17B0(target, source, source, 3, object.DamageBite, runtime); !handled || result {
		t.Fatalf("Coop self damage = handled:%t result:%t", handled, result)
	}
	if len(damages) != 0 || target.HealthData.Cur != 20 || update.LastHitKind != 5 {
		t.Fatalf("Coop self damage state = damage:%v health:%d marker:%d", damages, target.HealthData.Cur, update.LastHitKind)
	}
}

func TestPlayerDamageNative4E17B0ReflectShieldDoesNotBlockBite(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	target.Buffs |= 1 << playerDamageReflectEnchant4E17B0
	var damages []int32
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)

	if handled, result := PlayerDamageNative4E17B0(target, source, source, 3, object.DamageBite, runtime); !handled || !result {
		t.Fatalf("Reflect Shield BITE = handled:%t result:%t", handled, result)
	}
	wantDamage := selfStrikeOriginal4E17B0(t, false, true, object.DamageBite, 3, .03, 0, false, 1).Damage
	if !reflect.DeepEqual(damages, []int32{wantDamage}) || target.HealthData.Cur != uint16(20-wantDamage) {
		t.Fatalf("Reflect Shield BITE damage = %v health:%d", damages, target.HealthData.Cur)
	}
}

func TestPlayerDamageNative4E17B0SpiderBiteQuestDamageScale(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	target.UpdateDataPlayer().ArmorAbsorptionBits = math.Float32bits(0.2)
	var events []string
	runtime := playerDamageRuntime4E17B0(t, sound, new([]int32))
	runtime.QuestMode = func() bool { return true }
	runtime.QuestDamageScale = func() float32 {
		events = append(events, "quest-scale")
		return 0.5
	}
	runtime.BuffOff = func(got *Object, enchant EnchantID) {
		if got != target || enchant != playerDamageInvisibleEnchant4E17B0 {
			t.Fatalf("BuffOff(%p,%d)", got, enchant)
		}
		events = append(events, "buff-off")
	}
	runtime.PlayerDamageSound = func(gotTarget, gotWeapon *Object) {
		if gotTarget != target || gotWeapon != source {
			t.Fatalf("PlayerDamageSound(%p,%p), want (%p,%p)", gotTarget, gotWeapon, target, source)
		}
		events = append(events, "damage-sound")
	}
	var gotDamage int32
	runtime.DamageClear = func(got *Object, damage int32) {
		if got != target {
			t.Fatalf("DamageClear(%p,%d), want target %p", got, damage, target)
		}
		gotDamage = damage
		events = append(events, "damage")
	}

	if handled, result := PlayerDamageNative4E17B0(target, source, source, 5, object.DamageBite, runtime); !handled || !result {
		t.Fatalf("quest bite = handled:%t result:%t", handled, result)
	}
	original := selfStrikeOriginal4E17B0(t, false, true, object.DamageBite, 5, .2, 0, true, .5)
	if gotDamage != original.Damage {
		t.Fatalf("quest bite damage = %d, want %d", gotDamage, original.Damage)
	}
	wantEvents := []string{"quest-scale", "buff-off", "damage-sound", "damage"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("quest bite events = %v, want %v", events, wantEvents)
	}
	if target.UpdateDataPlayer().DamageCarryBits != original.Carry || target.DamageOrigin != source.PreviousPosition ||
		target.DamageSource != source || target.DamageType != uint32(object.DamageBite) || target.DamageFrame != 700 {
		t.Fatalf("quest bite state = carry:%#x pos:%v source:%p type:%d frame:%d",
			target.UpdateDataPlayer().DamageCarryBits, target.DamageOrigin, target.DamageSource, target.DamageType, target.DamageFrame)
	}
}

func TestPlayerDamageNative4E17B0SpiderBiteQuestScaleKeepsPositiveDamage(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	target.UpdateDataPlayer().ArmorAbsorptionBits = 0
	var damages []int32
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.QuestMode = func() bool { return true }
	runtime.QuestDamageScale = func() float32 { return 0 }

	if handled, result := PlayerDamageNative4E17B0(target, source, source, 1, object.DamageBite, runtime); !handled || !result {
		t.Fatalf("minimum quest bite = handled:%t result:%t", handled, result)
	}
	if !reflect.DeepEqual(damages, []int32{1}) {
		t.Fatalf("minimum quest bite damages = %v, want [1]", damages)
	}
}

func TestPlayerDamageNative4E17B0QuestScalePreflightDoesNotMutate(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	beforeTarget := *target
	beforeUpdate := *target.UpdateDataPlayer()
	var reason string
	runtime := playerDamageRuntime4E17B0(t, sound, new([]int32))
	runtime.QuestMode = func() bool { return true }
	runtime.QuestDamageScale = nil
	runtime.Unsupported = func(got string, _, _, _ *Object, _ int32, _ object.DamageType) { reason = got }

	if handled, result := PlayerDamageNative4E17B0(target, source, source, 3, object.DamageBite, runtime); handled || result {
		t.Fatalf("missing quest scale = handled:%t result:%t", handled, result)
	}
	if reason != "missing quest damage service" {
		t.Fatalf("missing quest scale reason = %q", reason)
	}
	if *target != beforeTarget || *target.UpdateDataPlayer() != beforeUpdate {
		t.Fatal("missing quest scale mutated player state")
	}
}

func TestPlayerDamageNative4E17B0SpiderBiteShieldBlock(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	update := target.UpdateDataPlayer()
	update.State = PlayerState16
	update.LastHitKind = 7
	update.Player.ArmorEquip = 0x1000000
	shield := &Object{
		ObjClass:    object.ClassArmor,
		ObjSubClass: object.SubClass(2),
		ObjFlags:    object.FlagEquipped,
		HealthData:  &HealthData{Cur: 10, Max: 10},
	}
	target.InvFirstItem = shield
	var damages []int32
	var events []string
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.BlockSourceExcluded = func(got *Object) bool {
		if got != source {
			t.Fatalf("block source = %p, want %p", got, source)
		}
		events = append(events, "source")
		return false
	}
	runtime.BlockDirection = func(got *Object, pos types.Pointf) bool {
		if got != target || pos != source.PreviousPosition {
			t.Fatalf("block direction = (%p,%v), want (%p,%v)", got, pos, target, source.PreviousPosition)
		}
		events = append(events, "direction")
		return true
	}
	runtime.CanDamageBlockItem = func(got *Object) bool {
		if got != shield {
			t.Fatalf("block item = %p, want %p", got, shield)
		}
		events = append(events, "preflight")
		return true
	}
	runtime.PlayerSetState = func(*Object, PlayerState) bool {
		t.Fatal("intact shield changed player state")
		return false
	}
	runtime.Audio = func(id int, got *Object) {
		if id != 878 || got != target {
			t.Fatalf("block audio = (%d,%p)", id, got)
		}
		events = append(events, "audio")
	}
	runtime.BlockDamagePercent = func() float64 {
		events = append(events, "percent")
		return 0.25
	}
	runtime.DamageBlockItem = func(item, owner, gotSource, effective *Object, amount float32, typ object.DamageType) bool {
		if item != shield || owner != target || gotSource != source || effective != source ||
			amount != 2.5 || typ != object.DamageBite {
			t.Fatalf("block damage = (%p,%p,%p,%p,%v,%d)", item, owner, gotSource, effective, amount, typ)
		}
		events = append(events, "durability")
		shield.HealthData.Cur -= 2
		return true
	}
	if handled, result := PlayerDamageNative4E17B0(target, source, source, 10, object.DamageBite, runtime); !handled || result {
		t.Fatalf("shield block = handled:%t result:%t", handled, result)
	}
	if !reflect.DeepEqual(events, []string{"source", "direction", "preflight", "audio", "percent", "durability"}) {
		t.Fatalf("block events = %v", events)
	}
	if len(damages) != 0 || target.HealthData.Cur != 20 || shield.HealthData.Cur != 8 || update.LastHitKind != 0 || update.State != PlayerState16 {
		t.Fatalf("block state = damage:%v health:%d shield:%d marker:%d state:%d",
			damages, target.HealthData.Cur, shield.HealthData.Cur, update.LastHitKind, update.State)
	}
}

func TestPlayerDamageNative4E17B0MissileShieldBlockReflectsAndTransfersOwner(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	update := target.UpdateDataPlayer()
	update.State = PlayerState16
	update.LastHitKind = 7
	update.Player.ArmorEquip = 0x1000000
	shield := &Object{
		ObjClass:    object.ClassArmor,
		ObjSubClass: object.SubClass(2),
		ObjFlags:    object.FlagEquipped,
		HealthData:  &HealthData{Cur: 10, Max: 10},
	}
	target.InvFirstItem = shield
	missile := &Object{
		ObjClass:         object.ClassMissile,
		TypeInd:          901,
		PreviousPosition: types.Pointf{X: 91, Y: 37},
	}
	var damages []int32
	var events []string
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.BlockSourceExcluded = func(got *Object) bool {
		if got != missile {
			t.Fatalf("block source = %p, want missile %p", got, missile)
		}
		events = append(events, "source")
		return false
	}
	runtime.BlockDirection = func(got *Object, pos types.Pointf) bool {
		if got != target || pos != missile.PreviousPosition {
			t.Fatalf("block direction = (%p,%v), want (%p,%v)", got, pos, target, missile.PreviousPosition)
		}
		events = append(events, "direction")
		return true
	}
	runtime.CanDamageBlockItem = func(got *Object) bool {
		if got != shield {
			t.Fatalf("block item = %p, want %p", got, shield)
		}
		events = append(events, "preflight")
		return true
	}
	runtime.PlayerSetState = func(*Object, PlayerState) bool {
		t.Fatal("intact shield changed player state")
		return false
	}
	runtime.Audio = func(id int, got *Object) {
		if id != 878 || got != target {
			t.Fatalf("block audio = (%d,%p)", id, got)
		}
		events = append(events, "audio")
	}
	runtime.ProjectileReflect = func(gotMissile, gotTarget *Object) {
		if gotMissile != missile || gotTarget != target {
			t.Fatalf("reflect = (%p,%p), want (%p,%p)", gotMissile, gotTarget, missile, target)
		}
		events = append(events, "reflect")
	}
	runtime.ClearOwner = func(got *Object) {
		if got != missile {
			t.Fatalf("clear owner = %p, want %p", got, missile)
		}
		events = append(events, "clear-owner")
	}
	runtime.SetOwner = func(owner, got *Object) {
		if owner != target || got != missile {
			t.Fatalf("set owner = (%p,%p), want (%p,%p)", owner, got, target, missile)
		}
		events = append(events, "set-owner")
	}
	runtime.BlockDamagePercent = func() float64 {
		events = append(events, "percent")
		return 0.25
	}
	runtime.DamageBlockItem = func(item, owner, gotSource, effective *Object, amount float32, typ object.DamageType) bool {
		if item != shield || owner != target || gotSource != source || effective != missile ||
			amount != 2.5 || typ != object.DamageImpact {
			t.Fatalf("block damage = (%p,%p,%p,%p,%v,%d)", item, owner, gotSource, effective, amount, typ)
		}
		events = append(events, "durability")
		shield.HealthData.Cur -= 2
		return true
	}
	if handled, result := PlayerDamageNative4E17B0(target, source, missile, 10, object.DamageImpact, runtime); !handled || result {
		t.Fatalf("missile shield block = handled:%t result:%t", handled, result)
	}
	wantEvents := []string{
		"source", "direction", "preflight", "audio", "reflect", "clear-owner", "set-owner", "percent", "durability",
	}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("missile block events = %v, want %v", events, wantEvents)
	}
	if len(damages) != 0 || target.HealthData.Cur != 20 || shield.HealthData.Cur != 8 || update.LastHitKind != 1 || update.LastHitCode != uint32(missile.TypeInd) {
		t.Fatalf("missile block state = damage:%v health:%d shield:%d marker:%d",
			damages, target.HealthData.Cur, shield.HealthData.Cur, update.LastHitKind)
	}
}

func TestPlayerDamageNative4E17B0MissileShieldPreflightNeedsOwnerServices(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	update := target.UpdateDataPlayer()
	update.State = PlayerState16
	update.LastHitKind = 9
	update.Player.ArmorEquip = 0x1000000
	missile := &Object{ObjClass: object.ClassMissile, TypeInd: 902, PreviousPosition: types.Pointf{X: 91, Y: 37}}
	beforeTarget := *target
	beforeUpdate := *update
	beforeMissile := *missile
	var reason string
	runtime := playerDamageRuntime4E17B0(t, sound, new([]int32))
	runtime.Unsupported = func(got string, _, _, _ *Object, _ int32, _ object.DamageType) { reason = got }
	runtime.BlockSourceExcluded = func(*Object) bool { return false }
	runtime.BlockDirection = func(*Object, types.Pointf) bool { return true }
	runtime.ProjectileReflect = func(*Object, *Object) { t.Fatal("unsupported block reflected missile") }
	if handled, result := PlayerDamageNative4E17B0(target, source, missile, 10, object.DamageImpact, runtime); handled || result || reason != "missing projectile owner service" {
		t.Fatalf("unsupported missile shield = handled:%t result:%t reason:%q", handled, result, reason)
	}
	// Distinct missile attribution precedes shield owner-service admission.
	beforeUpdate.LastHitKind, beforeUpdate.LastHitCode = 1, uint32(missile.TypeInd)
	if *target != beforeTarget || *update != beforeUpdate || *missile != beforeMissile {
		t.Fatal("unsupported missile shield changed more than its entry attribution")
	}
}

func TestPlayerDamageNative4E17B0ShieldBreakChangesState(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	update := target.UpdateDataPlayer()
	update.State = PlayerState16
	update.Player.ArmorEquip = 0x1000000
	shield := &Object{ObjSubClass: object.SubClass(2), ObjFlags: object.FlagEquipped}
	target.InvFirstItem = shield
	var damages []int32
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.BlockSourceExcluded = func(*Object) bool { return false }
	runtime.BlockDirection = func(*Object, types.Pointf) bool { return true }
	runtime.BlockDamagePercent = func() float64 { return 1 }
	runtime.CanDamageBlockItem = func(*Object) bool { return true }
	runtime.DamageBlockItem = func(*Object, *Object, *Object, *Object, float32, object.DamageType) bool {
		shield.ObjFlags |= object.FlagDestroyed
		return true
	}
	runtime.PlayerSetState = func(got *Object, state PlayerState) bool {
		if got != target || state != PlayerState13 {
			t.Fatalf("PlayerSetState(%p,%d)", got, state)
		}
		update.State = state
		return true
	}
	runtime.Audio = func(int, *Object) {}
	if handled, result := PlayerDamageNative4E17B0(target, source, source, 3, object.DamageBite, runtime); !handled || result {
		t.Fatalf("broken shield block = %t/%t", handled, result)
	}
	if update.State != PlayerState13 || len(damages) != 0 {
		t.Fatalf("broken shield state = %d, damages = %v", update.State, damages)
	}
}

func TestPlayerDamageNative4E17B0ShieldStanceNeedsFrontHit(t *testing.T) {
	for _, test := range []struct {
		name   string
		state  PlayerState
		front  bool
		weapon uint32
	}{
		{name: "rear hit", state: PlayerState16, front: false},
		{name: "ordinary stance", state: PlayerState13, front: true},
		{name: "sword does not block bite", state: PlayerState13, front: true, weapon: 0x400 | 0x7ff8000},
	} {
		t.Run(test.name, func(t *testing.T) {
			target, source, sound := playerDamageFixture4E17B0(t)
			update := target.UpdateDataPlayer()
			update.State = test.state
			update.Player.ArmorEquip = 0x1000000
			update.Player.WeaponEquip = test.weapon
			var damages []int32
			runtime := playerDamageRuntime4E17B0(t, sound, &damages)
			runtime.BlockSourceExcluded = func(*Object) bool { return false }
			directions := 0
			runtime.BlockDirection = func(obj *Object, pos types.Pointf) bool {
				// 004E1B40 checks facing before 004E1B56 reads the stance,
				// including ordinary/sword stances that cannot block BITE.
				if obj != target || pos != source.PreviousPosition {
					t.Fatal("wrong entry direction arguments")
				}
				directions++
				return test.front
			}
			if handled, result := PlayerDamageNative4E17B0(target, source, source, 3, object.DamageBite, runtime); !handled || !result {
				t.Fatalf("unblocked bite = %t/%t", handled, result)
			}
			wantDamage := selfStrikeOriginal4E17B0(t, false, true, object.DamageBite, 3, .03, 0, false, 1).Damage
			if !reflect.DeepEqual(damages, []int32{wantDamage}) {
				t.Fatalf("unblocked bite damages = %v", damages)
			}
			if directions != 1 || update.State != test.state || update.Player.ArmorEquip != 0x1000000 || update.Player.WeaponEquip != test.weapon || update.LastHitKind != 2 || update.LastHitCode != uint32(object.DamageBite) {
				t.Fatal("facing repeated, an inactive block changed stance/equipment, or the BITE marker was lost")
			}
		})
	}
}

func TestPlayerDamageNative4E17B0ShieldExcludesFistType(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	target.UpdateDataPlayer().State = PlayerState16
	target.UpdateDataPlayer().Player.ArmorEquip = 0x1000000
	var damages []int32
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.BlockSourceExcluded = func(got *Object) bool {
		if got != source {
			t.Fatalf("excluded source = %p, want %p", got, source)
		}
		return true
	}
	runtime.BlockDirection = func(*Object, types.Pointf) bool {
		t.Fatal("excluded source checked shield direction")
		return false
	}
	if handled, result := PlayerDamageNative4E17B0(target, source, source, 3, object.DamageBite, runtime); !handled || !result {
		t.Fatalf("excluded source bite = %t/%t", handled, result)
	}
	wantDamage := selfStrikeOriginal4E17B0(t, false, true, object.DamageBite, 3, .03, 0, false, 1).Damage
	if !reflect.DeepEqual(damages, []int32{wantDamage}) {
		t.Fatalf("excluded source damages = %v", damages)
	}
}

func TestPlayerDamageNative4E17B0ShieldAdmissionPreservesClearedPrefix(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	update := target.UpdateDataPlayer()
	update.State = PlayerState16
	update.LastHitKind = 9
	update.Player.ArmorEquip = 0x1000000
	target.InvFirstItem = &Object{ObjSubClass: object.SubClass(2), ObjFlags: object.FlagEquipped}
	beforeTarget := *target
	beforeUpdate := *update
	// 004E18C4 clears the cached marker before facing and 004E1BFD's
	// shield-wear admission. Rejection must preserve every other field.
	beforeUpdate.LastHitKind = 0
	var reason string
	runtime := playerDamageRuntime4E17B0(t, sound, new([]int32))
	runtime.Unsupported = func(got string, _, _, _ *Object, _ int32, _ object.DamageType) { reason = got }
	runtime.BlockSourceExcluded = func(*Object) bool { return false }
	runtime.BlockDirection = func(*Object, types.Pointf) bool { return true }
	runtime.BlockDamagePercent = func() float64 { return 1 }
	runtime.Audio = func(int, *Object) { t.Fatal("unsupported block played audio") }
	runtime.DamageBlockItem = func(*Object, *Object, *Object, *Object, float32, object.DamageType) bool {
		t.Fatal("unsupported block damaged shield")
		return false
	}
	runtime.CanDamageBlockItem = func(*Object) bool { return false }
	runtime.PlayerSetState = func(*Object, PlayerState) bool { return true }
	if handled, result := PlayerDamageNative4E17B0(target, source, source, 3, object.DamageBite, runtime); handled || result || reason != "shield durability callback" {
		t.Fatalf("unsupported shield = handled:%t result:%t reason:%q", handled, result, reason)
	}
	if *target != beforeTarget || *update != beforeUpdate {
		t.Fatal("unsupported shield changed fields beyond the cleared entry marker")
	}
}

func TestPlayerDamageNative4E17B0RejectsLateDefendBeforeMutation(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	marker := unsafe.Pointer(new(byte))
	modifier := &ModifierEff{Defend: ModifierEffFnc{Callback: marker}}
	target.InvFirstItem = &Object{
		ObjClass: object.ClassWeapon,
		ObjFlags: object.FlagEquipped,
		InitData: unsafe.Pointer(&ModifierInitData{Modifiers: [4]*ModifierEff{nil, nil, modifier}}),
	}
	beforeTarget := *target
	beforeUpdate := *target.UpdateDataPlayer()
	var reason string
	runtime := playerDamageRuntime4E17B0(t, sound, new([]int32))
	runtime.Unsupported = func(got string, _, _, _ *Object, _ int32, _ object.DamageType) { reason = got }
	handled, result := PlayerDamageNative4E17B0(target, source, source, 3, object.DamageBite, runtime)
	if handled || result || reason != "late equipped-item defend effect" {
		t.Fatalf("result = %t/%t reason %q", handled, result, reason)
	}
	if *target != beforeTarget || *target.UpdateDataPlayer() != beforeUpdate {
		t.Fatal("unsupported branch mutated player state")
	}
}

func TestPlayerDamageNative4E17B0AppliesLateDefendInInventoryOrder(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	firstMarker := unsafe.Pointer(new(byte))
	secondMarker := unsafe.Pointer(new(byte))
	first := &ModifierEff{Defend: ModifierEffFnc{Callback: firstMarker}}
	second := &ModifierEff{Defend: ModifierEffFnc{Callback: secondMarker}}
	item := &Object{
		ObjClass: object.ClassWeapon,
		ObjFlags: object.FlagEquipped,
		InitData: unsafe.Pointer(&ModifierInitData{Modifiers: [4]*ModifierEff{
			nil, nil, first, second,
		}}),
	}
	target.InvFirstItem = item
	var (
		canCalls  []*ModifierEff
		events    []string
		gotDamage int32
	)
	runtime := playerDamageRuntime4E17B0(t, sound, new([]int32))
	runtime.CanApplyLateDefend = func(modifier *ModifierEff) bool {
		canCalls = append(canCalls, modifier)
		return true
	}
	runtime.BuffOff = func(got *Object, enchant EnchantID) {
		if got != target || enchant != playerDamageInvisibleEnchant4E17B0 {
			t.Fatalf("BuffOff(%p, %d)", got, enchant)
		}
		events = append(events, "buff-off")
	}
	runtime.ApplyLateDefend = func(
		modifier *ModifierEff,
		gotItem, gotTarget, gotWeapon, gotSource *Object,
		damage int32,
		typ object.DamageType,
	) int32 {
		if gotItem != item || gotTarget != target || gotWeapon != source || gotSource != source || typ != object.DamageBite {
			t.Fatalf("late defend args = modifier:%p item:%p target:%p weapon:%p source:%p damage:%d type:%d",
				modifier, gotItem, gotTarget, gotWeapon, gotSource, damage, typ)
		}
		if target.UpdateDataPlayer().LastHitKind != 2 || target.DamageOrigin != source.PreviousPosition {
			t.Fatalf("late defend order = marker:%d position:%+v", target.UpdateDataPlayer().LastHitKind, target.DamageOrigin)
		}
		switch modifier {
		case first:
			events = append(events, "first-defend")
			return damage + 4
		case second:
			events = append(events, "second-defend")
			return damage * 2
		default:
			t.Fatalf("unexpected modifier %p", modifier)
			return damage
		}
	}
	runtime.PlayerDamageSound = func(gotTarget, gotWeapon *Object) {
		if gotTarget != target || gotWeapon != source {
			t.Fatalf("damage sound args = %p/%p", gotTarget, gotWeapon)
		}
		events = append(events, "damage-sound")
	}
	runtime.DamageClear = func(got *Object, damage int32) {
		if got != target {
			t.Fatalf("damage target = %p, want %p", got, target)
		}
		gotDamage = damage
		events = append(events, "damage")
	}

	if handled, result := PlayerDamageNative4E17B0(target, source, source, 3, object.DamageBite, runtime); !handled || !result {
		t.Fatalf("late-defend bite = %t/%t", handled, result)
	}
	if !reflect.DeepEqual(canCalls, []*ModifierEff{first, second, first, second}) {
		t.Fatalf("admission then live callback checks = %v, want [%p %p %p %p]", canCalls, first, second, first, second)
	}
	wantDamage := (selfStrikeOriginal4E17B0(t, false, true, object.DamageBite, 3, .03, 0, false, 1).Damage + 4) * 2
	if gotDamage != wantDamage {
		t.Fatalf("late-defend damage = %d, want %d", gotDamage, wantDamage)
	}
	wantEvents := []string{"buff-off", "first-defend", "second-defend", "damage-sound", "damage"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %v, want %v", events, wantEvents)
	}
}

func TestPlayerDamageNative4E17B0EntryGates(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	var damages []int32
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	target.ObjFlags |= object.FlagDead
	if handled, result := PlayerDamageNative4E17B0(target, source, source, 3, object.DamageBite, runtime); !handled || result {
		t.Fatalf("dead gate = %t/%t", handled, result)
	}
	target.ObjFlags &^= object.FlagDead
	target.Buffs |= 1 << playerDamageInvulnerableEnchant4E17B0
	if handled, result := PlayerDamageNative4E17B0(target, source, source, 3, object.DamageBite, runtime); !handled || !result {
		t.Fatalf("invulnerability gate = %t/%t", handled, result)
	}
	if len(damages) != 0 {
		t.Fatalf("entry gate applied damage: %v", damages)
	}
}

func TestPlayerDamageNative4E17B0AppliesVampirism(t *testing.T) {
	target, source, sound := playerDamageFixture4E17B0(t)
	target.UpdateDataPlayer().ArmorAbsorptionBits = 0
	target.WorldPosition = types.Pointf{X: 40.5, Y: 41.5}
	source.WorldPosition = types.Pointf{X: 30.5, Y: 31.5}
	source.Buffs = uint32(1) << damageVampirismEnchant4E0B30
	source.BuffsPower[damageVampirismEnchant4E0B30] = 2
	var damages []int32
	var events []string
	runtime := playerDamageRuntime4E17B0(t, sound, &damages)
	runtime.BuffOff = func(got *Object, enchant EnchantID) {
		if got != target || enchant != playerDamageInvisibleEnchant4E17B0 {
			t.Fatalf("BuffOff(%p, %d), want (%p, %d)", got, enchant, target, playerDamageInvisibleEnchant4E17B0)
		}
		events = append(events, "buff-off")
	}
	runtime.PlayerDamageSound = func(gotTarget, gotWeapon *Object) {
		if gotTarget != target || gotWeapon != source {
			t.Fatalf("PlayerDamageSound(%p, %p), want (%p, %p)", gotTarget, gotWeapon, target, source)
		}
		events = append(events, "damage-sound")
	}
	runtime.Audio = func(id int, got *Object) {
		if id != damageVampirismSound4E0B30 || got != source {
			t.Fatalf("Audio(%d, %p), want (%d, %p)", id, got, damageVampirismSound4E0B30, source)
		}
		events = append(events, "vampirism-audio")
	}
	runtime.BalanceFloatInd = func(key string, index int) float64 {
		if key != damageVampirismBalance4E0B30 || index != 1 {
			t.Fatalf("BalanceFloatInd(%q, %d), want (%q, 1)", key, index, damageVampirismBalance4E0B30)
		}
		events = append(events, "vampirism-balance")
		return 0.5
	}
	runtime.AdjustHP = func(got *Object, amount int32) {
		if got != source || amount != 2 {
			t.Fatalf("AdjustHP(%p, %d), want (%p, 2)", got, amount, source)
		}
		events = append(events, "vampirism-heal")
	}
	runtime.VampirismFX = func(id int, gotSource, gotTarget image.Point, amount uint16) {
		if id != damageVampirismFX4E0B30 || gotSource != (image.Pt(30, 32)) ||
			gotTarget != (image.Pt(40, 42)) || amount != 2 {
			t.Fatalf("VampirismFX(%d, %v, %v, %d)", id, gotSource, gotTarget, amount)
		}
		events = append(events, "vampirism-fx")
	}
	runtime.DamageClear = func(got *Object, damage int32) {
		if got != target || damage != 5 {
			t.Fatalf("DamageClear(%p, %d), want (%p, 5)", got, damage, target)
		}
		damages = append(damages, damage)
		events = append(events, "damage")
	}

	if handled, result := PlayerDamageNative4E17B0(target, source, source, 5, object.DamageBite, runtime); !handled || !result {
		t.Fatalf("Vampirism bite = handled:%t result:%t", handled, result)
	}
	if !reflect.DeepEqual(damages, []int32{5}) {
		t.Fatalf("damages = %v, want [5]", damages)
	}
	want := []string{
		"buff-off", "damage-sound", "vampirism-audio", "vampirism-balance",
		"vampirism-heal", "vampirism-fx", "damage",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestPlayerDamageNative4E17B0ScriptedMonsterCrush(t *testing.T) {
	update := &MonsterUpdateData{DamageCarryBits: math.Float32bits(0.4), ArmorAbsorptionBits: math.Float32bits(0.5)}
	target := &Object{
		ObjClass: object.ClassMonster, ObjSubClass: 0x10,
		UpdateData: unsafe.Pointer(update), HealthData: &HealthData{Cur: 20, Max: 20},
	}
	source := &Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{})}
	weapon := &Object{TypeInd: 110, ObjClass: object.ClassWeapon}
	carry := damageArmorCarryFixture4E17B0(0.4)
	armor := &Object{
		ObjClass: object.ClassArmor, ObjFlags: object.FlagEquipped,
		Damage:     unsafe.Pointer(new(byte)),
		UpdateData: unsafe.Pointer(carry), InitData: unsafe.Pointer(&ModifierInitData{}),
		HealthData: &HealthData{Cur: 10, Max: 10},
	}
	target.InvFirstItem = armor
	var armorDamage, defaultDamage int32
	runtime := PlayerDamageRuntime4E17B0{
		QuestMode:      func() bool { return false },
		ItemArmorValue: func(got *Object) float32 { return 0.5 },
		CanDamageArmor: func(got *Object) bool { return got == armor },
		DamageArmor: func(got, gotSource, gotWeapon *Object, damage int32, typ object.DamageType) bool {
			if got != armor || gotSource != source || gotWeapon != weapon || typ != object.DamageCrush {
				t.Fatalf("DamageArmor(%p,%p,%p,%d,%d)", got, gotSource, gotWeapon, damage, typ)
			}
			armorDamage = damage
			got.HealthData.Cur -= uint16(damage)
			return true
		},
		DefaultDamage: func(got, gotSource, gotWeapon *Object, damage int32, typ object.DamageType) bool {
			if got != target || gotSource != source || gotWeapon != weapon || typ != object.DamageCrush {
				t.Fatalf("DefaultDamage(%p,%p,%p,%d,%d)", got, gotSource, gotWeapon, damage, typ)
			}
			defaultDamage = damage
			return true
		},
		Unsupported: func(reason string, _, _, _ *Object, _ int32, _ object.DamageType) {
			t.Fatalf("scripted monster CRUSH rejected: %s", reason)
		},
	}
	if handled, result := PlayerDamageNative4E17B0(target, source, weapon, 9, object.DamageCrush, runtime); !handled || !result {
		t.Fatalf("scripted monster CRUSH = handled:%t result:%t", handled, result)
	}
	if defaultDamage != 7 || armorDamage != 2 || armor.HealthData.Cur != 8 {
		t.Fatalf("damage split = unit:%d armor:%d armor health:%d", defaultDamage, armorDamage, armor.HealthData.Cur)
	}
	if got := math.Float32frombits(update.DamageCarryBits); math.Abs(float64(got-0.15)) > 1e-6 {
		t.Fatalf("fractional carry = %v, want 0.15", got)
	}
	if math.Abs(float64(*carry-0.4)) > 1e-6 || update.LastHitKind != 1 || update.LastHitCode != 110 {
		t.Fatalf("monster state = armor carry:%v hit:%d/%d", *carry, update.LastHitCode, update.LastHitKind)
	}
}

func TestPlayerDamageNative4E17B0ScriptedMonsterAirborneElectric(t *testing.T) {
	update := &MonsterUpdateData{DamageCarryBits: math.Float32bits(0.25)}
	target := &Object{
		ObjClass: object.ClassMonster, ObjSubClass: 0x10,
		UpdateData: unsafe.Pointer(update), HealthData: &HealthData{Cur: 20, Max: 20},
	}
	source := &Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{})}
	var gotDamage int32
	runtime := PlayerDamageRuntime4E17B0{
		QuestMode:          func() bool { return false },
		ElectricArmorScale: func(got *Object) float32 { return 0.5 },
		DefaultDamage: func(got, gotSource, gotWeapon *Object, damage int32, typ object.DamageType) bool {
			if got != target || gotSource != source || gotWeapon != nil || typ != object.DamageAirborneElectric {
				t.Fatalf("DefaultDamage(%p,%p,%p,%d,%d)", got, gotSource, gotWeapon, damage, typ)
			}
			gotDamage = damage
			return true
		},
		Unsupported: func(reason string, _, _, _ *Object, _ int32, _ object.DamageType) {
			t.Fatalf("scripted monster AIRBORNE_ELECTRIC rejected: %s", reason)
		},
	}
	if handled, result := PlayerDamageNative4E17B0(target, source, nil, 1, object.DamageAirborneElectric, runtime); !handled || !result {
		t.Fatalf("scripted monster AIRBORNE_ELECTRIC = handled:%t result:%t", handled, result)
	}
	if gotDamage != 1 || math.Float32bits(math.Float32frombits(update.DamageCarryBits)) != math.Float32bits(0.75) ||
		update.LastHitKind != 2 || update.LastHitCode != uint32(object.DamageAirborneElectric) {
		t.Fatalf("electric state = damage:%d carry:%v hit:%d/%d",
			gotDamage, math.Float32frombits(update.DamageCarryBits), update.LastHitCode, update.LastHitKind)
	}
}
