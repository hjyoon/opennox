package server

import (
	"fmt"
	"reflect"
	"testing"
	"unsafe"
)

func TestPlayerMakeDefItems4EF7D0NativeLayout(t *testing.T) {
	wantObjectSize := uintptr(780)
	wantObjectClass := uintptr(8)
	wantObjectFlags := uintptr(16)
	wantInventoryNext := uintptr(496)
	wantInventoryFirst := uintptr(504)
	wantObject130 := uintptr(520)
	wantSlowStacks := uintptr(541)
	wantHealthData := uintptr(556)
	wantObjectUpdate := uintptr(748)
	wantUpdateSize := uintptr(556)
	wantHarpoonTarget := uintptr(132)
	wantHarpoonBolt := uintptr(136)
	wantUpdateField47 := uintptr(188)
	wantTrapSpells := uintptr(192)
	wantTrapCount := uintptr(212)
	wantSpellStart := uintptr(216)
	wantTrackedObjectRefreshOffset := uintptr(268)
	wantUpdatePlayer := uintptr(276)
	wantQuestExit := uintptr(312)
	wantQuestWarp := uintptr(316)
	wantPlayerSize := uintptr(4828)
	wantPlayerIndex := uintptr(2064)
	wantPlayerInfo := uintptr(2185)
	wantPlayerDone := uintptr(4700)
	wantModifierSize := uintptr(20)
	wantModifierTrailingWord := uintptr(16)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantObjectSize = 928
		wantObjectClass = 12
		wantObjectFlags = 20
		wantInventoryNext = 528
		wantInventoryFirst = 544
		wantObject130 = 576
		wantSlowStacks = 601
		wantHealthData = 616
		wantObjectUpdate = 872
		wantUpdateSize = 656
		wantHarpoonTarget = 152
		wantHarpoonBolt = 160
		wantUpdateField47 = 240
		wantTrapSpells = 244
		wantTrapCount = 264
		wantSpellStart = 268
		wantTrackedObjectRefreshOffset = 328
		wantUpdatePlayer = 336
		wantQuestExit = 400
		wantQuestWarp = 408
		wantPlayerSize = 6160
		wantPlayerIndex = 2068
		wantPlayerInfo = 2189
		wantPlayerDone = 6004
		wantModifierSize = 40
		wantModifierTrailingWord = 32
	}

	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Object size", unsafe.Sizeof(Object{}), wantObjectSize},
		{"Object.ObjClass", unsafe.Offsetof(Object{}.ObjClass), wantObjectClass},
		{"Object.ObjFlags", unsafe.Offsetof(Object{}.ObjFlags), wantObjectFlags},
		{"Object.InvNextItem", unsafe.Offsetof(Object{}.InvNextItem), wantInventoryNext},
		{"Object.InvFirstItem", unsafe.Offsetof(Object{}.InvFirstItem), wantInventoryFirst},
		{"Object.DamageSource", unsafe.Offsetof(Object{}.DamageSource), wantObject130},
		{"Object.SlowStacks", unsafe.Offsetof(Object{}.SlowStacks), wantSlowStacks},
		{"Object.HealthData", unsafe.Offsetof(Object{}.HealthData), wantHealthData},
		{"Object.UpdateData", unsafe.Offsetof(Object{}.UpdateData), wantObjectUpdate},
		{"PlayerUpdateData size", unsafe.Sizeof(PlayerUpdateData{}), wantUpdateSize},
		{"PlayerUpdateData.HealthSamples", unsafe.Offsetof(PlayerUpdateData{}.HealthSamples), 12},
		{"PlayerUpdateData.HealthSampleCur", unsafe.Offsetof(PlayerUpdateData{}.HealthSampleCur), 76},
		{"PlayerUpdateData.Field19_1", unsafe.Offsetof(PlayerUpdateData{}.HealthSampleCooldown), 78},
		{"PlayerUpdateData.DamageCarryBits", unsafe.Offsetof(PlayerUpdateData{}.DamageCarryBits), 84},
		{"PlayerUpdateData.HarpoonTarget", unsafe.Offsetof(PlayerUpdateData{}.HarpoonTarget), wantHarpoonTarget},
		{"PlayerUpdateData.HarpoonBolt", unsafe.Offsetof(PlayerUpdateData{}.HarpoonBolt), wantHarpoonBolt},
		{"PlayerUpdateData.BookCastInProgress", unsafe.Offsetof(PlayerUpdateData{}.BookCastInProgress), wantUpdateField47},
		{"PlayerUpdateData.PreparedSpellIDs", unsafe.Offsetof(PlayerUpdateData{}.PreparedSpellIDs), wantTrapSpells},
		{"PlayerUpdateData.PreparedSpellCount", unsafe.Offsetof(PlayerUpdateData{}.PreparedSpellCount), wantTrapCount},
		{"PlayerUpdateData.SpellCastStartFrame", unsafe.Offsetof(PlayerUpdateData{}.SpellCastStartFrame), wantSpellStart},
		{"PlayerUpdateData.LastTrackedObjectRefreshFrame", unsafe.Offsetof(PlayerUpdateData{}.LastTrackedObjectRefreshFrame), wantTrackedObjectRefreshOffset},
		{"PlayerUpdateData.Player", unsafe.Offsetof(PlayerUpdateData{}.Player), wantUpdatePlayer},
		{"PlayerUpdateData.QuestExit", unsafe.Offsetof(PlayerUpdateData{}.QuestExit), wantQuestExit},
		{"PlayerUpdateData.QuestWarpGate", unsafe.Offsetof(PlayerUpdateData{}.QuestWarpGate), wantQuestWarp},
		{"Player size", unsafe.Sizeof(Player{}), wantPlayerSize},
		{"Player.ArmorEquip", unsafe.Offsetof(Player{}.ArmorEquip), 0},
		{"Player.PlayerUnit", unsafe.Offsetof(Player{}.PlayerUnit), 2056},
		{"Player.PlayerInd", unsafe.Offsetof(Player{}.PlayerInd), wantPlayerIndex},
		{"Player.info", unsafe.Offsetof(Player{}.info), wantPlayerInfo},
		{"Player.DefaultItemsInitialized", unsafe.Offsetof(Player{}.DefaultItemsInitialized), wantPlayerDone},
		{"PlayerInfo size", unsafe.Sizeof(PlayerInfo{}), 97},
		{"PlayerInfo class", unsafe.Offsetof(PlayerInfo{}.playerClass), 66},
		{"PlayerInfo colors", unsafe.Offsetof(PlayerInfo{}.Colors), 68},
		{"PlayerColors pants", unsafe.Offsetof(PlayerColors{}.Pants), 15},
		{"PlayerColors shirt1", unsafe.Offsetof(PlayerColors{}.Shirt1), 16},
		{"PlayerColors shirt2", unsafe.Offsetof(PlayerColors{}.Shirt2), 17},
		{"PlayerColors shoes1", unsafe.Offsetof(PlayerColors{}.Shoes1), 18},
		{"PlayerColors shoes2", unsafe.Offsetof(PlayerColors{}.Shoes2), 19},
		{"HealthData size", unsafe.Sizeof(HealthData{}), 20},
		{"HealthData.Cur", unsafe.Offsetof(HealthData{}.Cur), 0},
		{"ModifierInitData size", unsafe.Sizeof(ModifierInitData{}), wantModifierSize},
		{"ModifierInitData.Modifiers", unsafe.Offsetof(ModifierInitData{}.Modifiers), 0},
		{"ModifierInitData.TrailingWord", unsafe.Offsetof(ModifierInitData{}.TrailingWord), wantModifierTrailingWord},
		{"int32 width", unsafe.Sizeof(int32(0)), 4},
		{"uint8 width", unsafe.Sizeof(uint8(0)), 1},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
}

func playerMakeDefItemsNativeTestDeps4EF7D0(events *[]string) playerMakeDefItemsNativeDeps4EF7D0 {
	record := func(event string) {
		*events = append(*events, event)
	}
	modifiers := map[uint32]*ModifierEff{
		100: {index: 1000},
		200: {index: 200},
		300: {index: 300},
		400: {index: 400},
	}
	for id := uint32(1000); id < 1100; id++ {
		modifiers[id] = &ModifierEff{index: id}
	}
	return playerMakeDefItemsNativeDeps4EF7D0{
		removePoison: func(*Object) {
			record("poison")
		},
		setHealthMaximum: func(*Object) {
			record("health-max")
		},
		refreshMana: func(*Object) {
			record("mana-max")
		},
		cancelAbilities: func(*Object) {
			record("cancel")
		},
		resetCamping: func(*Object) {
			record("camping")
		},
		setPlayerState: func(_ *Object, state PlayerState) {
			record(fmt.Sprintf("state:%d", state))
		},
		clearBuffs: func(*Object) {
			record("buffs")
		},
		resetPlayerRuntime: func(*Object) {
			record("runtime")
		},
		gameFlag: func(flag uint32) bool {
			record(fmt.Sprintf("game:%#x", flag))
			return false
		},
		markPlayerObjects: func(index uint8) {
			record(fmt.Sprintf("mark:%d", index))
		},
		reportTotalHealth: func(index uint8, _ *Object) {
			record(fmt.Sprintf("health:%d", index))
		},
		reportTotalMana: func(index uint8, _ *Object) {
			record(fmt.Sprintf("mana:%d", index))
		},
		sendRespawn: func(_ *Object, keep uint8) uint8 {
			record(fmt.Sprintf("send:%d", keep))
			return 0xa5 + keep
		},
		armorEquipFlags: func(*Object) uint32 {
			record("armor-flags")
			return 0
		},
		delayedDelete: func(*Object) {
			record("delete")
		},
		modifierID: func(name string) uint32 {
			record("modifier-id:" + name)
			switch name {
			case "UserColor1":
				return 100
			case "ArmorQuality1":
				return 200
			case "Material1":
				return 300
			case "Replenishment1":
				return 400
			default:
				return 0xff
			}
		},
		modifierDesc: func(id uint32) *ModifierEff {
			record(fmt.Sprintf("modifier-desc:%d", id))
			return modifiers[id]
		},
		respawnItem: func(_ *Object, typeID string, _ *ModifierInitData, _, _ int32) *Object {
			record("item:" + typeID)
			return &Object{}
		},
		questDefaultsReady: func() int32 {
			record("quest-ready")
			return 0
		},
	}
}

func TestPlayerMakeDefItemsNative4EF7D0ResetsCachedNativeState(t *testing.T) {
	player := &Player{PlayerInd: 7}
	player.Info().SetPlayerClass(2)
	health := &HealthData{Cur: 0x1234, Max: 0x5678}
	update := &PlayerUpdateData{
		Player:                        player,
		QuestExit:                     &Object{},
		QuestWarpGate:                 &Object{},
		DamageCarryBits:               1,
		HealthSampleCooldown:          2,
		HealthSampleCur:               3,
		BookCastInProgress:            4,
		SpellCastStartFrame:           5,
		PreparedSpellIDs:              [5]uint32{6, 7, 8, 9, 10},
		PreparedSpellCount:            0xaabbccdd,
		HarpoonBolt:                   &Object{},
		HarpoonTarget:                 &Object{},
		LastTrackedObjectRefreshFrame: 11,
	}
	otherUpdate := &PlayerUpdateData{DamageCarryBits: 0xfeedbeef}
	unit := &Object{
		ObjFlags:     0xffffffff,
		SlowStacks:   0xff,
		HealthData:   health,
		DamageSource: &Object{},
		UpdateData:   unsafe.Pointer(update),
	}
	var events []string
	deps := playerMakeDefItemsNativeTestDeps4EF7D0(&events)
	baseCancel := deps.cancelAbilities
	deps.cancelAbilities = func(got *Object) {
		baseCancel(got)
		got.UpdateData = unsafe.Pointer(otherUpdate)
	}

	result := playerMakeDefItemsNative4EF7D0(unit, 1, 1, deps)
	if result.kind != playerMakeDefItemsResultByte4EF7D0 || result.value != 0xa5 {
		t.Fatalf("result = %#v, want send byte 0xa5", result)
	}
	wantEvents := []string{
		"poison", "health-max", "mana-max", "cancel", "camping", "state:13", "buffs", "runtime",
		"game:0x2000", "health:7", "mana:7", "send:0",
	}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %v, want %v", events, wantEvents)
	}
	if update.QuestExit != nil || update.QuestWarpGate != nil || update.DamageCarryBits != 0 || update.HealthSampleCooldown != 0 ||
		update.HealthSampleCur != 0 || update.BookCastInProgress != 0 || update.SpellCastStartFrame != 0 || update.PreparedSpellIDs != [5]uint32{} ||
		update.PreparedSpellCount != 0xaabbcc00 || update.HarpoonBolt != nil || update.HarpoonTarget != nil || update.LastTrackedObjectRefreshFrame != 0 {
		t.Fatalf("cached update was not reset exactly: %#v", update)
	}
	for i, sample := range update.HealthSamples {
		if sample != health.Cur {
			t.Fatalf("sample %d = %#x, want %#x", i, sample, health.Cur)
		}
	}
	if unit.SlowStacks != 0 || unit.DamageSource != nil || uint32(unit.ObjFlags) != playerMakeDefItemsObjectFlagMask4EF7D0 {
		t.Fatalf("unit reset = field541 %d obj130 %p flags %#x", unit.SlowStacks, unit.DamageSource, unit.ObjFlags)
	}
	if player.DefaultItemsInitialized != 1 || otherUpdate.DamageCarryBits != 0xfeedbeef {
		t.Fatalf("cached/live state = done %d other field %#x", player.DefaultItemsInitialized, otherUpdate.DamageCarryBits)
	}
}

func TestPlayerMakeDefItemsNative4EF7D0UsesNativeModifierPointers(t *testing.T) {
	player := &Player{PlayerInd: 3, ArmorEquip: 0x405}
	player.Info().SetPlayerClass(0)
	update := &PlayerUpdateData{Player: player}
	unit := &Object{HealthData: &HealthData{Cur: 9}, UpdateData: unsafe.Pointer(update)}
	var events []string
	deps := playerMakeDefItemsNativeTestDeps4EF7D0(&events)
	baseGameFlag := deps.gameFlag
	deps.gameFlag = func(flag uint32) bool {
		baseGameFlag(flag)
		return flag == 0x0800
	}
	var attrs *ModifierInitData
	created := &Object{}
	deps.respawnItem = func(_ *Object, typeID string, got *ModifierInitData, a4, a5 int32) *Object {
		events = append(events, fmt.Sprintf("item:%s:%d:%d", typeID, a4, a5))
		attrs = got
		return created
	}

	result := playerMakeDefItemsNative4EF7D0(unit, 0, 0, deps)
	if result.kind != playerMakeDefItemsResultObject4EF7D0 || result.object != created {
		t.Fatalf("result = %#v, want created object", result)
	}
	if attrs == nil || attrs.Modifiers[0] == nil || attrs.Modifiers[0].index != 200 || attrs.Modifiers[1] == nil || attrs.Modifiers[1].index != 300 || attrs.Modifiers[2] != nil || attrs.Modifiers[3] != nil {
		t.Fatalf("modifier attrs = %#v", attrs)
	}
	if got, want := playerMakeDefItemsResultLow4EF7D0(result), uint8(uintptr(unsafe.Pointer(created))); got != want {
		t.Fatalf("low result = %#x, want native pointer byte %#x", got, want)
	}
}

func TestPlayerMakeDefItemsNative4EF7D0CachesInfoReloadsPlayer(t *testing.T) {
	playerA := &Player{PlayerInd: 7, ArmorEquip: 0x405}
	playerA.Info().SetPlayerClass(0)
	playerA.Info().Colors.Shirt1 = 4
	playerA.Info().Colors.Shirt2 = 5
	playerB := &Player{PlayerInd: 9, ArmorEquip: 0x005}
	playerB.Info().SetPlayerClass(2)
	playerB.Info().Colors.Shirt1 = 44
	playerB.Info().Colors.Shirt2 = 55
	update := &PlayerUpdateData{Player: playerA}
	unit := &Object{HealthData: &HealthData{Cur: 1}, UpdateData: unsafe.Pointer(update)}
	var events []string
	deps := playerMakeDefItemsNativeTestDeps4EF7D0(&events)
	deps.gameFlag = func(flag uint32) bool {
		events = append(events, fmt.Sprintf("game:%#x", flag))
		return flag == 0x0a00
	}
	deps.reportTotalHealth = func(index uint8, _ *Object) {
		events = append(events, fmt.Sprintf("health:%d", index))
		update.Player = playerB
	}
	var shirtAttrs *ModifierInitData
	deps.respawnItem = func(_ *Object, typeID string, attrs *ModifierInitData, _, _ int32) *Object {
		events = append(events, "item:"+typeID)
		if typeID == "StreetShirt" {
			shirtAttrs = attrs
		}
		return &Object{}
	}

	result := playerMakeDefItemsNative4EF7D0(unit, 0, 0, deps)
	if result.kind != playerMakeDefItemsResultByte4EF7D0 || result.value != 2 {
		t.Fatalf("result = %#v, want live player class byte 2", result)
	}
	if shirtAttrs == nil || shirtAttrs.Modifiers[1] == nil || shirtAttrs.Modifiers[1].index != 1004 || shirtAttrs.Modifiers[2] == nil || shirtAttrs.Modifiers[2].index != 1005 {
		t.Fatalf("shirt did not use cached player-A info: %#v", shirtAttrs)
	}
	if playerA.DefaultItemsInitialized != 0 || playerB.DefaultItemsInitialized != 1 {
		t.Fatalf("completion did not use live player: A=%d B=%d", playerA.DefaultItemsInitialized, playerB.DefaultItemsInitialized)
	}
	if !containsPlayerMakeDefItemsEvent4EF7D0(events, "mana:9") {
		t.Fatalf("events do not show live player reload: %v", events)
	}
}

func containsPlayerMakeDefItemsEvent4EF7D0(events []string, want string) bool {
	for _, event := range events {
		if event == want {
			return true
		}
	}
	return false
}

func TestPlayerMakeDefItemsResultLow4EF7D0PreservesSources(t *testing.T) {
	player := &Player{}
	object := &Object{}
	tests := []struct {
		name   string
		result playerMakeDefItemsResult4EF7D0[*Object, *Player]
		want   uint8
	}{
		{name: "nil player", result: playerMakeDefItemsResult4EF7D0[*Object, *Player]{kind: playerMakeDefItemsResultPlayer4EF7D0}, want: 0},
		{name: "player", result: playerMakeDefItemsResult4EF7D0[*Object, *Player]{kind: playerMakeDefItemsResultPlayer4EF7D0, player: player}, want: uint8(uintptr(unsafe.Pointer(player)))},
		{name: "object", result: playerMakeDefItemsResult4EF7D0[*Object, *Player]{kind: playerMakeDefItemsResultObject4EF7D0, object: object}, want: uint8(uintptr(unsafe.Pointer(object)))},
		{name: "byte", result: playerMakeDefItemsResult4EF7D0[*Object, *Player]{kind: playerMakeDefItemsResultByte4EF7D0, value: 0xe7}, want: 0xe7},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := playerMakeDefItemsResultLow4EF7D0(test.result); got != test.want {
				t.Fatalf("result = %#x, want %#x", got, test.want)
			}
		})
	}
}

func TestPlayerMakeDefItemsNative4EF7D0NilHealthFaultBoundary(t *testing.T) {
	player := &Player{PlayerInd: 1}
	update := &PlayerUpdateData{
		Player:               player,
		QuestExit:            &Object{},
		QuestWarpGate:        &Object{},
		DamageCarryBits:      1,
		HealthSampleCooldown: 2,
		HealthSampleCur:      3,
	}
	unit := &Object{SlowStacks: 4, UpdateData: unsafe.Pointer(update)}
	var events []string
	defer func() {
		if recover() == nil {
			t.Fatal("nil HealthData did not fault at the first current-health load")
		}
		if update.QuestExit != nil || update.QuestWarpGate != nil || unit.SlowStacks != 0 ||
			update.DamageCarryBits != 0 || update.HealthSampleCooldown != 0 || update.HealthSampleCur != 0 {
			t.Fatalf("stores preceding HealthData fault were lost: %#v", update)
		}
		// reset-runtime is after the health loop and must not be reached.
		if !reflect.DeepEqual(events, []string{"cancel", "camping"}) {
			t.Fatalf("callbacks around nil-health fault = %v", events)
		}
	}()
	playerMakeDefItemsNative4EF7D0(unit, 0, 0, playerMakeDefItemsNativeTestDeps4EF7D0(&events))
}

func TestPlayerMakeDefItemsNative4EF7D0InvalidModeClassFaultsBeforeCompletion(t *testing.T) {
	player := &Player{PlayerInd: 1, ArmorEquip: 0x405}
	player.Info().SetPlayerClass(3)
	update := &PlayerUpdateData{Player: player}
	unit := &Object{HealthData: &HealthData{Cur: 1}, UpdateData: unsafe.Pointer(update)}
	var events []string
	deps := playerMakeDefItemsNativeTestDeps4EF7D0(&events)
	deps.gameFlag = func(flag uint32) bool { return flag == 0x0800 }
	defer func() {
		if recover() == nil {
			t.Fatal("invalid class did not fault at the original three-entry table boundary")
		}
		if player.DefaultItemsInitialized != 0 {
			t.Fatalf("completion marker stored after table fault: %d", player.DefaultItemsInitialized)
		}
	}()
	playerMakeDefItemsNative4EF7D0(unit, 0, 0, deps)
}
