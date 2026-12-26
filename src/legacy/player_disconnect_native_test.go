package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerDisconnectClearsOnlyDepartedPeerSlots4DE7C0(t *testing.T) {
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	player := world.Players.NewRaw(21)
	unit, freeUnit := alloc.NewHigh(server.Object{})
	t.Cleanup(freeUnit)
	data, freeData := alloc.NewHigh(server.PlayerUpdateData{})
	t.Cleanup(freeData)
	*unit = server.Object{ObjClass: object.ClassPlayer, NetCode: 21, UpdateData: unsafe.Pointer(data)}
	data.Player, player.PlayerUnit = player, unit

	const departed = 31
	for i := range data.QuestPeerResetWords {
		data.QuestPeerResetWords[i] = 0x12345678
		data.ReportedQuestExtraLives[i] = 0x33
		data.ReportedQuestSilverKey[i] = 0x44
		data.ReportedQuestGoldKey[i] = 0x55
	}
	world.ClearQuestPeerReports_4DE965(departed)
	for i := range data.QuestPeerResetWords {
		state, marker, a, b := uint32(0x12345678), byte(0x33), byte(0x44), byte(0x55)
		if i == departed {
			state, marker, a, b = 0, 0, 0, 0
		}
		if data.QuestPeerResetWords[i] != state || data.ReportedQuestExtraLives[i] != marker ||
			data.ReportedQuestSilverKey[i] != a || data.ReportedQuestGoldKey[i] != b {
			t.Errorf("disconnected state index %d = %#x/%#x/%#x/%#x", i, data.QuestPeerResetWords[i],
				data.ReportedQuestExtraLives[i], data.ReportedQuestSilverKey[i], data.ReportedQuestGoldKey[i])
		}
	}
}

func TestPlayerChangeRefreshesWOLRulesInOriginalPrimaryMode_4DE141(t *testing.T) {
	oldMode, oldInternet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
	t.Cleanup(func() {
		SetConnectionMode_43AF50(int(oldMode))
		SetInternetGameFlag_85B7B0(oldInternet)
	})
	var region [320]byte
	var dirty uint32
	const mapName = "bludeath"
	mapWord := unsafe.Pointer(alloc.InternCString(mapName))
	var counted int
	restore := pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{
		Region: unsafe.Pointer(&region[0]),
		Dirty:  unsafe.Pointer(&dirty),
		Word: func(service int, _ int32) (uint32, bool) {
			if service == gameSettingsPlayerCount4161E0 {
				counted++
				return 2, true
			}
			return 0, true
		},
		Fill:   func(int, []byte) bool { return true },
		String: func(int) (unsafe.Pointer, bool) { return mapWord, true },
	})
	t.Cleanup(restore)

	// The original reads the primary connection word independently of the WOL
	// predicate. Give the two words opposite answers to check the gate.
	SetConnectionMode_43AF50(2)
	SetInternetGameFlag_85B7B0(1)
	refreshWOLRulesAfterPlayerChange_4DE141(nil)
	if counted != 0 || dirty != 0 {
		t.Fatal("mode 2 refreshed the game settings")
	}
	SetConnectionMode_43AF50(1)
	SetInternetGameFlag_85B7B0(0)
	refreshWOLRulesAfterPlayerChange_4DE141(nil)
	published := int(publishedServerSettingsOffset_62F0D0-GameSettingsRecordTableOffset_62F048) + server.PublishedServerRulesOffsetPE32
	if got := alloc.GoStringS(region[published:][:server.SettingsMapNameSize]); counted != 2 || dirty != 0 || got != mapName {
		t.Fatalf("mode 1 refreshes=%d dirty=%d published map=%q", counted, dirty, got)
	}
}

func TestPlayerChangePublishesOnlyTheMatchWOLRules4DE141(t *testing.T) {
	InitBlobData()
	oldServer, oldEngine := GetServer, noxflags.GetEngine()
	oldMode, oldInternet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
	t.Cleanup(func() {
		GetServer = oldServer
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngine)
		SetConnectionMode_43AF50(int(oldMode))
		SetInternetGameFlag_85B7B0(oldInternet)
	})
	noxflags.ResetEngine()
	active := server.New(nil, nil, strman.New())
	match := server.New(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(match.Close)
	GetServer = func() Server { return disconnectMatchTestHost{world: active} }
	match.ConnectionMode_59C56C = 1
	match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeElimination
	match.Players.ResetInd(1)
	SelectMapFilenameInWorld_409D70(match, "bludeath.map")
	SetServerNameInWorld_40A440(match, "Secondary Room")
	*match.GameSettingsDirtyWord_62F180() = 8

	var activeRegion [320]byte
	var activeDirty uint32 = 7
	activeRefreshes := 0
	t.Cleanup(pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{
		Region: unsafe.Pointer(&activeRegion[0]),
		Dirty:  unsafe.Pointer(&activeDirty),
		Word: func(service int, _ int32) (uint32, bool) {
			if service == gameSettingsPlayerCount4161E0 {
				activeRefreshes++
			}
			return 3, true
		},
		Fill:   func(int, []byte) bool { return true },
		String: func(int) (unsafe.Pointer, bool) { return unsafe.Pointer(alloc.InternCString("active")), true },
	}))

	SetConnectionMode_43AF50(2)
	refreshWOLRulesAfterPlayerChange_4DE141(match)
	published := match.PublishedSettings_62F0D0()
	mapName := alloc.GoStringS(published.PublishedMapRules_62F13F()[:server.SettingsMapNameSize])
	if mapName != "bludeath" || published.CurrentPlayerCount != 1 || *match.GameSettingsDirtyWord_62F180() != 0 {
		t.Errorf("Westwood match published map %q, players %d, dirty %d", mapName, published.CurrentPlayerCount, *match.GameSettingsDirtyWord_62F180())
	}

	SetConnectionMode_43AF50(1)
	match.ConnectionMode_59C56C = 2
	match.Players.ResetInd(2)
	*match.GameSettingsDirtyWord_62F180() = 9
	refreshWOLRulesAfterPlayerChange_4DE141(match)
	if published.CurrentPlayerCount != 1 || *match.GameSettingsDirtyWord_62F180() != 9 {
		t.Errorf("LAN match refreshed its Westwood record: players %d, dirty %d", published.CurrentPlayerCount, *match.GameSettingsDirtyWord_62F180())
	}
	if activeRefreshes != 0 || activeDirty != 7 || activeRegion != [320]byte{} {
		t.Errorf("the other match refreshed active Westwood rules: refreshes %d, dirty %d", activeRefreshes, activeDirty)
	}
}
