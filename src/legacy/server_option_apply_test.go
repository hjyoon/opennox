package legacy

import (
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type serverOptionMapProbe struct {
	Server
	updateTimeLimit func(mode, minutes int)
	switchMap       func(string)
}

func (s serverOptionMapProbe) S() *server.Server {
	if s.Server != nil {
		return s.Server.S()
	}
	return nil
}

func (s serverOptionMapProbe) SetGameModeTimeLimitMinutes_40A040(mode, minutes int) {
	s.updateTimeLimit(mode, minutes)
}

func (s serverOptionMapProbe) SwitchMap(name string) {
	s.switchMap(name)
}

func TestServerAutoRespawnRuleFollowsItsWorld(t *testing.T) {
	first, second := server.New(nil, nil, nil), server.New(nil, nil, nil)
	t.Cleanup(first.Close)
	t.Cleanup(second.Close)
	oldServer, oldFlags := GetServer, noxflags.GetGame()
	t.Cleanup(func() {
		GetServer = oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	active := first
	GetServer = func() Server { return &netClientSendTestServer{srv: active} }
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeElimination)

	const firstRule = -2147483647
	const dirtyBefore = int32(0x76543210)
	setServerSettingsDirty_5D5360(dirtyBefore)
	SetServerNoRespawnRule_40A5E0(firstRule)
	if got := serverSettingsDirty_40A680(); got != dirtyBefore {
		t.Errorf("setting auto-respawn changed the general dirty word: %#x", got)
	}
	active = second
	if got := ServerNoRespawnRule_40A5F0(); got != 0 {
		t.Errorf("new world auto-respawn rule = %d, want 0", got)
	}
	SetServerNoRespawnRule_40A5E0(1)
	active = first
	noxflags.SetGame(noxflags.GameModeQuest)
	if got := ServerNoRespawnRule_40A5F0(); got != 0 {
		t.Errorf("Quest auto-respawn rule = %d, want 0", got)
	}
	noxflags.UnsetGame(noxflags.GameModeQuest)
	if got := ServerNoRespawnRule_40A5F0(); got != firstRule {
		t.Errorf("first world auto-respawn rule = %d, want %d", got, firstRule)
	}
	active = second
	if got := ServerNoRespawnRule_40A5F0(); got != 1 {
		t.Errorf("second world auto-respawn rule = %d, want 1", got)
	}
}

func TestServerOptionApplyReadsMapBufferAtTransition459150(t *testing.T) {
	var region [0x140]byte
	t.Cleanup(pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{Region: unsafe.Pointer(&region[0])}))
	currentMap := (*[currentMapNameBufferBytes_85B420]byte)(currentMapNamePtr_409B40())
	pendingMap := (*[0x5D531C - 0x5D5310]byte)(pendingMapStemPointer_409B80())
	serverName := (*[serverNameBufferBytes_40A487]byte)(serverNamePtr_40A4C0())
	suffix := memmap.PtrT[[5]byte](0x587000, 0x5A7254-0x587000)
	currentBefore, pendingBefore, nameBefore, suffixBefore := *currentMap, *pendingMap, *serverName, *suffix
	oldServer, oldRoot := GetServer, serverWindows.options
	oldQueue, oldGameres := QueueWestwoodRoundStart, ActiveWestwoodGameresServer
	oldMode, oldInternet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
	oldFlags, oldDirty := noxflags.GetGame(), serverSettingsDirty_40A680()
	t.Cleanup(func() {
		GetServer, serverWindows.options = oldServer, oldRoot
		QueueWestwoodRoundStart, ActiveWestwoodGameresServer = oldQueue, oldGameres
		SetConnectionMode_43AF50(int(oldMode))
		SetInternetGameFlag_85B7B0(oldInternet)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		setServerSettingsDirty_5D5360(oldDirty)
		*currentMap, *pendingMap, *serverName, *suffix = currentBefore, pendingBefore, nameBefore, suffixBefore
	})
	serverWindows.options = nil
	ActiveWestwoodGameresServer = nil
	SetConnectionMode_43AF50(0)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeArena)
	alloc.StrCopy(currentMap[:], "bludeath")
	alloc.StrCopy(suffix[:], ".map")

	const mode = uint16(noxflags.GameModeArena | noxflags.GameClanLadder)
	for _, tc := range []struct {
		name            string
		index           int32
		newGame         uint8
		pending         string
		replacePending  string
		replaceOptions  string
		wantMap         string
		wantApplyResult int8
	}{
		{name: "live slot is overwritten by options", wantMap: "inferno.map"},
		{name: "pending map changes during time update", index: 1, newGame: 1, pending: "crypt", replacePending: "inferno", wantMap: "inferno.map"},
		{name: "options map changes during Westwood round request", index: 1, replaceOptions: "crypt", wantMap: "crypt.map"},
		{name: "empty pending map returns the original pointer byte", index: 1, newGame: 1, wantApplyResult: 0x10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clear(region[:])
			live := (*server.GameSettingsRecord)(indexedGameSettingsRecord_416590(0))
			options := (*server.GameSettingsRecord)(indexedGameSettingsRecord_416590(1))
			live.SetMapName("crypt")
			options.SetMapName("inferno")
			alloc.StrCopy(options.MapAndServerName[server.SettingsMapNameSize:], "Options Room")
			options.GameFlags = mode
			options.NewGame = tc.newGame
			options.TimeLimitMinutes = 200
			options.ScoreLimit = uint16(gameModeScoreLimit_40A020(int16(options.GameFlags)))
			alloc.StrCopy(pendingMap[:], tc.pending)
			selectGameSettingsRecord_4165D0(tc.index)

			QueueWestwoodRoundStart = nil
			if tc.replaceOptions != "" {
				QueueWestwoodRoundStart = func() bool {
					options.SetMapName(tc.replaceOptions)
					return false
				}
			}
			var gotMap string
			var timerCalls int
			GetServer = func() Server {
				return serverOptionMapProbe{
					updateTimeLimit: func(flags, minutes int) {
						timerCalls++
						if flags != int(mode) || minutes != 200 {
							t.Errorf("timer received %#x mode flags and %d minutes", flags, minutes)
						}
						if tc.replacePending != "" {
							alloc.StrCopy(pendingMap[:], tc.replacePending)
						}
					},
					switchMap: func(filename string) {
						gotMap = filename
						if index := ActiveGameSettingsIndex_416580(); index != 0 || live.NewGame != 0 {
							t.Errorf("map switch ran with settings index %d and New Game flag %d", index, live.NewGame)
						}
					},
				}
			}
			if got := finishServerOptionApply_459150(); got != tc.wantApplyResult {
				t.Errorf("apply returned %#x, want %#x", got, tc.wantApplyResult)
			}
			if gotMap != tc.wantMap {
				t.Errorf("map switch received %q, want %q", gotMap, tc.wantMap)
			}
			if tc.wantMap == "" {
				if timerCalls != 0 || ActiveGameSettingsIndex_416580() != tc.index || live.MapName() != "crypt" {
					t.Fatal("applying an empty map changed the live options")
				}
			} else if timerCalls != 1 || ActiveGameSettingsIndex_416580() != 1 || live.MapName() != "inferno" {
				t.Fatal("the live record and timer were not applied before returning to the options record")
			}
		})
	}
}
