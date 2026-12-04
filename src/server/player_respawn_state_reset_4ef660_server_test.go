package server

import (
	"testing"
	"unsafe"
)

func TestPlayerRespawnStateReset4EF660NativeLayout(t *testing.T) {
	wantObjectSize := uintptr(780)
	wantUpdateSize := uintptr(556)
	wantUpdateData := uintptr(748)
	wantAttribution := uintptr(520)
	wantPending := uintptr(116)
	wantCurTraps := uintptr(244)
	wantCrownPickupFrame := uintptr(264)
	wantPlayer := uintptr(276)
	wantSoulGate := uintptr(308)
	wantPlayerSize := uintptr(4828)
	wantMarker0 := uintptr(3660)
	wantMarker1 := uintptr(3664)
	wantQuestAnkhs := uintptr(4796)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantObjectSize = 928
		wantUpdateSize = 656
		wantUpdateData = 872
		wantAttribution = 576
		wantPending = 120
		wantCurTraps = 304
		wantCrownPickupFrame = 324
		wantPlayer = 336
		wantSoulGate = 392
		wantPlayerSize = 6160
		wantMarker0 = 4956
		wantMarker1 = 4960
		wantQuestAnkhs = 6104
	}

	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Object size", unsafe.Sizeof(Object{}), wantObjectSize},
		{"Object.UpdateData", unsafe.Offsetof(Object{}.UpdateData), wantUpdateData},
		{"Object.DamageSource", unsafe.Offsetof(Object{}.DamageSource), wantAttribution},
		{"PlayerUpdateData size", unsafe.Sizeof(PlayerUpdateData{}), wantUpdateSize},
		{"PlayerUpdateData.Field29", unsafe.Offsetof(PlayerUpdateData{}.TeleportMarkers), wantPending},
		{"PlayerUpdateData.Field29 size", unsafe.Sizeof(PlayerUpdateData{}.TeleportMarkers), 4 * unsafe.Sizeof(uintptr(0))},
		{"PlayerUpdateData.ActiveGlyphCount", unsafe.Offsetof(PlayerUpdateData{}.ActiveGlyphCount), wantCurTraps},
		{"PlayerUpdateData.CrownPickupFrame", unsafe.Offsetof(PlayerUpdateData{}.CrownPickupFrame), wantCrownPickupFrame},
		{"PlayerUpdateData.Player", unsafe.Offsetof(PlayerUpdateData{}.Player), wantPlayer},
		{"PlayerUpdateData.SoulGate", unsafe.Offsetof(PlayerUpdateData{}.SoulGate), wantSoulGate},
		{"Player size", unsafe.Sizeof(Player{}), wantPlayerSize},
		{"Player.field3660", unsafe.Offsetof(Player{}.localPolygonID), wantMarker0},
		{"Player.field3664", unsafe.Offsetof(Player{}.currentPolygonID), wantMarker1},
		{"Player.QuestAnkhs", unsafe.Offsetof(Player{}.QuestAnkhs), wantQuestAnkhs},
		{"Player.QuestAnkhs size", unsafe.Sizeof(Player{}.QuestAnkhs), 5 * unsafe.Sizeof(uintptr(0))},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
}

func TestPlayerRespawnStateReset4EF660NativeFieldsAndLowByte(t *testing.T) {
	value := &Object{}
	player := &Player{localPolygonID: 1, currentPolygonID: 2}
	for index := range player.QuestAnkhs {
		player.QuestAnkhs[index] = value
	}
	update := &PlayerUpdateData{
		SoulGate:         value,
		Player:           player,
		ActiveGlyphCount: 0xa1b2c3dd,
		CrownPickupFrame: 0xffffffff,
	}
	for index := range update.TeleportMarkers {
		update.TeleportMarkers[index] = value
	}
	unit := &Object{UpdateData: unsafe.Pointer(update), DamageSource: value}

	got := playerRespawnStateResetNative4EF660(unit, playerRespawnStateResetNativeDeps4EF660{
		gameFlag:    func(uint32) int32 { return 0 },
		countGlyphs: func(*Object) int32 { return 0x123 },
	})
	if got != player {
		t.Fatalf("result = %p, want %p", got, player)
	}
	if update.TeleportMarkers != [4]*Object{} || update.SoulGate != nil || player.QuestAnkhs != [5]*Object{} {
		t.Fatalf("pointer reset = pending %v soul %p ankhs %v", update.TeleportMarkers, update.SoulGate, player.QuestAnkhs)
	}
	if update.ActiveGlyphCount != 0xa1b2c323 || update.CrownPickupFrame != 0 || unit.DamageSource != nil {
		t.Fatalf("fixed fields = traps %#x field66 %#x attribution %p", update.ActiveGlyphCount, update.CrownPickupFrame, unit.DamageSource)
	}
	if player.localPolygonID != 0xdeadface || player.currentPolygonID != 0xdeadface {
		t.Fatalf("markers = %#x/%#x", player.localPolygonID, player.currentPolygonID)
	}
}

func TestPlayerRespawnStateReset4EF660NativeCallbacksKeepCachedUpdate(t *testing.T) {
	entryPlayer := &Player{}
	livePlayer := &Player{}
	cached := &PlayerUpdateData{Player: entryPlayer, ActiveGlyphCount: 0x11223344, CrownPickupFrame: 9}
	replacement := &PlayerUpdateData{ActiveGlyphCount: 0xffffffff, CrownPickupFrame: 7}
	unit := &Object{UpdateData: unsafe.Pointer(cached), DamageSource: &Object{}}

	got := playerRespawnStateResetNative4EF660(unit, playerRespawnStateResetNativeDeps4EF660{
		gameFlag: func(flag uint32) int32 {
			if flag != playerRespawnStateResetCoopFlag4EF660 {
				t.Fatalf("flag = %#x", flag)
			}
			unit.UpdateData = unsafe.Pointer(replacement)
			cached.Player = livePlayer
			return 0
		},
		countGlyphs: func(got *Object) int32 {
			if got != unit {
				t.Fatalf("glyph unit = %p, want %p", got, unit)
			}
			return -1
		},
	})
	if got != livePlayer || livePlayer.localPolygonID != 0xdeadface || livePlayer.currentPolygonID != 0xdeadface {
		t.Fatalf("live player/result = %p/%#x/%#x", got, livePlayer.localPolygonID, livePlayer.currentPolygonID)
	}
	if entryPlayer.localPolygonID != 0 || entryPlayer.currentPolygonID != 0 {
		t.Fatalf("entry player markers changed = %#x/%#x", entryPlayer.localPolygonID, entryPlayer.currentPolygonID)
	}
	if cached.ActiveGlyphCount != 0x112233ff || cached.CrownPickupFrame != 0 {
		t.Fatalf("cached update = traps %#x field66 %#x", cached.ActiveGlyphCount, cached.CrownPickupFrame)
	}
	if replacement.ActiveGlyphCount != 0xffffffff || replacement.CrownPickupFrame != 7 {
		t.Fatalf("replacement update changed = traps %#x field66 %#x", replacement.ActiveGlyphCount, replacement.CrownPickupFrame)
	}
}
