package server

import (
	"reflect"
	"testing"
	"unsafe"
)

func TestExitCollideNativeHelpers4E9090PreserveFixedWidthState(t *testing.T) {
	update := &PlayerUpdateData{ActiveGlyphCount: 0xa1b2c300}
	if got := exitCollideCurTrapsByte4E9090(update); got != 0 {
		t.Fatalf("ActiveGlyphCount low byte = %02x, want 00", got)
	}
	exitCollideStoreCurTrapsByte4E9090(update, 0xfe)
	if update.ActiveGlyphCount != 0xa1b2c3fe {
		t.Fatalf("ActiveGlyphCount = %08x, want a1b2c3fe", update.ActiveGlyphCount)
	}

	player := &Player{QuestParticipation: 1, questStagesCleared: ^uint32(0), questStatsChanged: 0x10}
	unit := &Object{UpdateData: unsafe.Pointer(&PlayerUpdateData{Player: player})}
	server := &Server{}
	server.recordQuestStageCompletion4D60E0(unit)
	if player.questStagesCleared != 0 || player.questStatsChanged != 0x11 {
		t.Fatalf("progress = (%08x,%08x), want (00000000,00000011)", player.questStagesCleared, player.questStatsChanged)
	}

	player.QuestParticipation = 2
	player.questStagesCleared = 9
	player.questStatsChanged = 0x20
	server.recordQuestStageCompletion4D60E0(unit)
	if player.questStagesCleared != 9 || player.questStatsChanged != 0x20 {
		t.Fatalf("non-exact Quest state changed progress to (%d,%08x)", player.questStagesCleared, player.questStatsChanged)
	}

	unit.ObjFlags = 0x20
	player.QuestParticipation = 1
	server.recordQuestStageCompletion4D60E0(unit)
	if player.questStagesCleared != 9 || player.questStatsChanged != 0x20 {
		t.Fatalf("flagged unit changed progress to (%d,%08x)", player.questStagesCleared, player.questStatsChanged)
	}
}

func TestExitCollideUnitPacket4E9090MatchesInform18(t *testing.T) {
	got := exitCollideUnitPacket4E9090(exitCollideMessageExit4E9090, 0x89abcdef)
	want := [6]byte{0xa9, 18, 0xef, 0xcd, 0xab, 0x89}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("packet = % x, want % x", got, want)
	}
}

func TestExitCollideResetQuestPlayer4D6000UsesNativePlayer(t *testing.T) {
	first := &Player{
		questStagesCleared: 1, questReportReservedWord: 2, questAnkhsUsed: 3, questMonsterKills: 4, questGeneratorsDestroyed: 5,
		questSecretsFound: 6, questStageSecrets: 7, questScoreboardSecrets: 8, questBonusPoints: 9, questScoreStage: 10,
		questStatsChanged: 11,
	}
	second := &Player{questScoreStage: 12, questStatsChanged: 13}
	update := &PlayerUpdateData{Player: first}
	unit := &Object{UpdateData: unsafe.Pointer(update)}
	calls := 0
	(&Server{}).resetQuestPlayerStats4D6000(unit, func() uint32 {
		calls++
		update.Player = second
		return 0x80000005
	})
	if calls != 1 {
		t.Fatalf("current stage calls = %d, want 1", calls)
	}
	if first.questStagesCleared != 0 || first.questReportReservedWord != 0 || first.questAnkhsUsed != 0 ||
		first.questMonsterKills != 0 || first.questGeneratorsDestroyed != 0 || first.questSecretsFound != 0 ||
		first.questStageSecrets != 0 || first.questScoreboardSecrets != 0 || first.questBonusPoints != 0 ||
		first.questScoreStage != 10 || first.questStatsChanged != 11 {
		t.Fatalf("pre-callback player fields = %#v", first)
	}
	if second.questScoreStage != 0x80000005 || second.questStatsChanged != 63 {
		t.Fatalf("reloaded player tail = (%08x,%08x), want (80000005,0000003f)",
			second.questScoreStage, second.questStatsChanged)
	}
}

func TestExitCollideMapString4E9090RetainsCStringContract(t *testing.T) {
	data := &ExitCollideData{}
	copy(data.MapName[:], "quest42.map")
	if got := exitCollideMapString4E9090(unsafe.Pointer(data)); got != "quest42.map" {
		t.Fatalf("map = %q, want quest42.map", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("nil C string must fault")
		}
	}()
	_ = exitCollideMapString4E9090(nil)
}

func TestExitCollideNativeLayout4E9090(t *testing.T) {
	wantObjectSize, wantCollideData, wantUpdateData := uintptr(780), uintptr(700), uintptr(748)
	wantOwnedNext, wantOwnedFirst := uintptr(512), uintptr(516)
	wantUpdateSize, wantCurTraps, wantPlayer := uintptr(556), uintptr(244), uintptr(276)
	wantQuestExit, wantQuestWarp := uintptr(312), uintptr(316)
	wantPlayerSize, wantPlayerIndex, wantQuestStage := uintptr(4828), uintptr(2064), uintptr(4696)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantObjectSize, wantCollideData, wantUpdateData = 928, 776, 872
		wantOwnedNext, wantOwnedFirst = 560, 568
		wantUpdateSize, wantCurTraps, wantPlayer = 656, 304, 336
		wantQuestExit, wantQuestWarp = 400, 408
		wantPlayerSize, wantPlayerIndex, wantQuestStage = 6160, 2068, 6000
	}
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"ExitCollideData size", unsafe.Sizeof(ExitCollideData{}), 88},
		{"ExitCollideData.MapName", unsafe.Offsetof(ExitCollideData{}.MapName), 0},
		{"ExitCollideData.DestinationX", unsafe.Offsetof(ExitCollideData{}.DestinationX), 80},
		{"ExitCollideData.DestinationY", unsafe.Offsetof(ExitCollideData{}.DestinationY), 84},
		{"Object size", unsafe.Sizeof(Object{}), wantObjectSize},
		{"Object.CollideData", unsafe.Offsetof(Object{}.CollideData), wantCollideData},
		{"Object.UpdateData", unsafe.Offsetof(Object{}.UpdateData), wantUpdateData},
		{"Object.Field128", unsafe.Offsetof(Object{}.OwnedNext), wantOwnedNext},
		{"Object.Field129", unsafe.Offsetof(Object{}.OwnedFirst), wantOwnedFirst},
		{"PlayerUpdateData size", unsafe.Sizeof(PlayerUpdateData{}), wantUpdateSize},
		{"PlayerUpdateData.ActiveGlyphCount", unsafe.Offsetof(PlayerUpdateData{}.ActiveGlyphCount), wantCurTraps},
		{"PlayerUpdateData.Player", unsafe.Offsetof(PlayerUpdateData{}.Player), wantPlayer},
		{"PlayerUpdateData.QuestExit", unsafe.Offsetof(PlayerUpdateData{}.QuestExit), wantQuestExit},
		{"PlayerUpdateData.QuestWarpGate", unsafe.Offsetof(PlayerUpdateData{}.QuestWarpGate), wantQuestWarp},
		{"Player size", unsafe.Sizeof(Player{}), wantPlayerSize},
		{"Player.PlayerInd", unsafe.Offsetof(Player{}.PlayerInd), wantPlayerIndex},
		{"Player.QuestStage", unsafe.Offsetof(Player{}.QuestStage), wantQuestStage},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
}
