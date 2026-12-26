package noxflags

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

const pkg = "noxflags"

var (
	gameFlagChangeHooks []func(f GameFlag)
	gameFlagSetHooks    []func(f GameFlag)
	gameFlagUnsetHooks  []func(f GameFlag)
	gameByName          = make(map[string]GameFlag)
)

// GameFlagState holds the original game and gameplay flag words and the countdown override.
type GameFlagState struct {
	Flags_5D53A4             GameFlag
	GameplayFlags_654D60     GameplayFlag
	CountdownOverride_5D539C bool
}

type gameFlagBinding struct {
	state *GameFlagState
	dirty *int32
}

var (
	standaloneGameFlags GameFlagState
	activeGameFlags     = gameFlagBinding{state: &standaloneGameFlags}
)

// BindGameFlagState connects the active game and its settings change word to the compatibility calls.
func BindGameFlagState(state *GameFlagState, settingsDirty *int32) (restore func()) {
	previous := activeGameFlags
	activeGameFlags = gameFlagBinding{state: state, dirty: settingsDirty}
	return func() { activeGameFlags = previous }
}

// Set_40A4D0 reports whether any bits changed. 0040A4EA marks settings before 0040A4F6 sets the flags.
func (s *GameFlagState) Set_40A4D0(mask GameFlag, settingsDirty *int32) bool {
	bits := s.Flags_5D53A4
	if bits.HasAll(mask) {
		return false
	}
	if settingsDirty != nil && mask.Has(GameServerSettings) {
		*settingsDirty = 1
	}
	s.Flags_5D53A4 = bits | mask
	return true
}

// Unset_40A540 clears the flags before marking settings and always honors a request to clear the countdown.
func (s *GameFlagState) Unset_40A540(mask GameFlag, settingsDirty *int32) bool {
	bits := s.Flags_5D53A4
	changed := bits.Has(mask)
	if changed {
		s.Flags_5D53A4 = bits &^ mask
		if settingsDirty != nil && mask.Has(GameServerSettings) {
			*settingsDirty = 1
		}
	}
	if mask.Has(GameSuddenDeath) {
		s.CountdownOverride_5D539C = false
	}
	return changed
}

func init() {
	cur := GameFlag(1)
	for i := 0; i < 32; i++ {
		gameByName[cur.String()] = cur
		cur <<= 1
	}
}

const (
	GameHost            = GameFlag(0x1)        // 1
	GameClient          = GameFlag(0x2)        // 2
	GameRoundEnded      = GameFlag(0x8)        // GAME.EXE 00509B0F sets it and 004D2660 selects the post-round path.
	GameModeKOTR        = GameFlag(0x10)       // 16
	GameModeCTF         = GameFlag(0x20)       // 32
	GameModeFlagBall    = GameFlag(0x40)       // 64
	GameModeChat        = GameFlag(0x80)       // 128
	GameModeArena       = GameFlag(0x100)      // 256
	GameModeCoopTeam    = GameFlag(0x200)      // 512
	GameModeElimination = GameFlag(0x400)      // 1024
	GameModeCoop        = GameFlag(0x800)      // 2048
	GameModeQuest       = GameFlag(0x1000)     // 4096
	GameOnline          = GameFlag(0x2000)     // 8192
	GameNotQuest        = GameFlag(0x10000)    // 65536
	GamePause           = GameFlag(0x40000)    // 262144
	GameSuddenDeath     = GameFlag(0x4000000)  // 67108864
	GameFlag30          = GameFlag(0x20000000) // 536870912
	GameFlag31          = GameFlag(0x40000000) // 1073741824
	GameFlag32          = GameFlag(0x80000000) // 2147483648
)

const (
	GameServerSettings = GameFlag(0x7FFF0)
	GameModeMask       = GameModeKOTR | GameModeCTF | GameModeFlagBall |
		GameModeChat | GameModeArena | GameModeCoopTeam | GameModeElimination | GameModeQuest // 0x17F0, 6128
)

const (
	GameLobbySession       = GameFlag(0x4)        // GAME.EXE 0043B368 sets it for lobby join and 0043B51F sets it for the chat map.
	GameWOLOfficialSession = GameFlag(0x1000000)  // GAME.EXE 0041FEAD sets it when the WOL title after the first colon starts with "Official".
	GameWOLDirectLaunch    = GameFlag(0x2000000)  // GAME.EXE 004A1D05 opens Multiplay and 004AA397 automatically selects Westwood Online.
	GameMapEditor          = GameFlag(0x200000)   // GAME.EXE 00420DC7 snaps draft polygon vertices and 00421257 selects editor script storage.
	GameMapGeneration      = GameFlag(0x400000)   // GAME.EXE 004D4339 and 004D5F42 set it during generation and 004D44BB and 004D5FE4 clear it on success.
	GameIndividualLadder   = GameFlag(0x4000)     // GAME.EXE 00458010 selects the Individual ladder label.
	GameClanLadder         = GameFlag(0x8000)     // GAME.EXE 00458069 selects the Clan ladder label.
	GameInitialMapLoaded   = GameFlag(0x20000)    // GAME.EXE 004D1847 sets this after the first map loads and 004D2432 clears it.
	GameMapCleanup         = GameFlag(0x80000)    // GAME.EXE 004D12F9 sets this for map cleanup and 004D1595 clears it.
	GameMapIOInProgress    = GameFlag(0x8000000)  // GAME.EXE 004D2906 and 004DB79D set this during map and saved-game I/O.
	GameSessionLoopActive  = GameFlag(0x10000000) // GAME.EXE 00401964 sets this before the game loop and 00401973 clears it.
	GameMapDownloadPending = GameFlag(0x100000)   // GAME.EXE 0043E0CA sets it when opening map download.
	GameMapChangePending   = GameFlag(0x800000)   // GAME.EXE 00491A63 sets it on receipt of MSG_USE_MAP.
)

const (
	// Deprecated: Use GameLobbySession.
	GameFlag3 = GameLobbySession
	// Deprecated: Use GameRoundEnded.
	GameFlag4 = GameRoundEnded
	// Deprecated: Use GameInitialMapLoaded.
	GameFlag18 = GameInitialMapLoaded
	// Deprecated: Use GameMapCleanup.
	GameFlag20 = GameMapCleanup
	// Deprecated: Use GameMapIOInProgress.
	GameFlag28 = GameMapIOInProgress
	// Deprecated: Use GameSessionLoopActive.
	GameFlag29 = GameSessionLoopActive
	// Deprecated: Use GameIndividualLadder.
	GameFlag15 = GameIndividualLadder
	// Deprecated: Use GameClanLadder.
	GameFlag16 = GameClanLadder
	// Deprecated: Use GameMapDownloadPending.
	GameFlag21 = GameMapDownloadPending
	// Deprecated: Use GameMapEditor.
	GameFlag22 = GameMapEditor
	// Deprecated: Use GameMapGeneration.
	GameFlag23 = GameMapGeneration
	// Deprecated: Use GameMapChangePending.
	GameFlag24 = GameMapChangePending
	// Deprecated: Use GameWOLOfficialSession.
	GameFlag25 = GameWOLOfficialSession
	// Deprecated: Use GameWOLDirectLaunch.
	GameFlag26 = GameWOLDirectLaunch
)

var (
	_ json.Marshaler   = GameFlag(0)
	_ json.Unmarshaler = (*GameFlag)(nil)
)

func ParseGameFlag(s string) (GameFlag, error) {
	if strings.Contains(s, ",") {
		var out GameFlag
		for _, s := range strings.Split(s, ",") {
			v, err := ParseGameFlag(s)
			if err != nil {
				return out, err
			}
			out |= v
		}
		return out, nil
	} else if strings.Contains(s, "|") {
		var out GameFlag
		for _, s := range strings.Split(s, "|") {
			v, err := ParseGameFlag(s)
			if err != nil {
				return out, err
			}
			out |= v
		}
		return out, nil
	}
	if v, ok := gameByName[s]; ok {
		return v, nil
	}
	s = strings.TrimPrefix(s, "Game")
	if v, ok := gameByName[s]; ok {
		return v, nil
	}
	v, err := strconv.ParseUint(s, 0, 32)
	if err != nil {
		return 0, fmt.Errorf("cannot parse game flag: %q", s)
	}
	return GameFlag(v), nil
}

// GameFlag is a type for Nox game flags.
type GameFlag uint

func (f *GameFlag) UnmarshalJSON(p []byte) error {
	var arr []string
	err := json.Unmarshal(p, &arr)
	if err == nil {
		*f = 0
		for _, s := range arr {
			v, err := ParseGameFlag(s)
			if err != nil {
				return err
			}
			*f |= v
		}
		return nil
	}
	var v uint32
	if err2 := json.Unmarshal(p, &v); err2 != nil {
		return err
	}
	*f = GameFlag(v)
	return nil
}

func (f GameFlag) MarshalJSON() ([]byte, error) {
	return json.Marshal(f.SplitString())
}

func (f GameFlag) Mode() GameFlag {
	return f & GameModeMask
}

func (f GameFlag) ModeString() string {
	for _, f2 := range f.Split() {
		switch f2 {
		case GameModeKOTR:
			return "kotr"
		case GameModeCTF:
			return "ctf"
		case GameModeFlagBall:
			return "flagball"
		case GameModeChat:
			return "chat"
		case GameModeArena:
			return "arena"
		case GameModeElimination:
			return "elimination"
		case GameModeQuest:
			return "quest"
		}
	}
	return "custom"
}

func (f GameFlag) GoString() string {
	switch f {
	case GameHost:
		return pkg + ".GameHost"
	case GameClient:
		return pkg + ".GameClient"
	case GameLobbySession:
		return pkg + ".GameFlag3"
	case GameRoundEnded:
		return pkg + ".GameFlag4"
	case GameModeKOTR:
		return pkg + ".GameModeKOTR"
	case GameModeCTF:
		return pkg + ".GameModeCTF"
	case GameModeFlagBall:
		return pkg + ".GameModeFlagBall"
	case GameModeChat:
		return pkg + ".GameModeChat"
	case GameModeArena:
		return pkg + ".GameModeArena"
	case GameModeCoopTeam:
		return pkg + ".GameModeCoopTeam"
	case GameModeElimination:
		return pkg + ".GameModeElimination"
	case GameModeCoop:
		return pkg + ".GameModeCoop"
	case GameModeQuest:
		return pkg + ".GameModeQuest"
	case GameOnline:
		return pkg + ".GameOnline"
	case GameIndividualLadder:
		return pkg + ".GameFlag15"
	case GameClanLadder:
		return pkg + ".GameFlag16"
	case GameNotQuest:
		return pkg + ".GameNotQuest"
	case GameInitialMapLoaded:
		return pkg + ".GameFlag18"
	case GamePause:
		return pkg + ".GamePause"
	case GameMapCleanup:
		return pkg + ".GameFlag20"
	case GameMapDownloadPending:
		return pkg + ".GameFlag21"
	case GameMapEditor:
		return pkg + ".GameFlag22"
	case GameMapGeneration:
		return pkg + ".GameFlag23"
	case GameMapChangePending:
		return pkg + ".GameFlag24"
	case GameWOLOfficialSession:
		return pkg + ".GameFlag25"
	case GameWOLDirectLaunch:
		return pkg + ".GameFlag26"
	case GameSuddenDeath:
		return pkg + ".GameSuddenDeath"
	case GameMapIOInProgress:
		return pkg + ".GameFlag28"
	case GameSessionLoopActive:
		return pkg + ".GameFlag29"
	case GameFlag30:
		return pkg + ".GameFlag30"
	case GameFlag31:
		return pkg + ".GameFlag31"
	case GameFlag32:
		return pkg + ".GameFlag32"
	}
	if bits.OnesCount(uint(f)) == 1 {
		return fmt.Sprintf(pkg+".GameFlag(0x%x)", uint(f))
	}
	return strings.Join(f.SplitGoString(), " | ")
}

func (f GameFlag) String() string {
	switch f {
	case GameHost:
		return "Host"
	case GameClient:
		return "Client"
	case GameLobbySession:
		return "Flag3"
	case GameRoundEnded:
		return "Flag4"
	case GameModeKOTR:
		return "KOTR"
	case GameModeCTF:
		return "CTF"
	case GameModeFlagBall:
		return "FlagBall"
	case GameModeChat:
		return "Chat"
	case GameModeArena:
		return "Arena"
	case GameModeCoopTeam:
		return "CoopTeam"
	case GameModeElimination:
		return "Elimination"
	case GameModeCoop:
		return "Coop"
	case GameModeQuest:
		return "Quest"
	case GameOnline:
		return "Online"
	case GameIndividualLadder:
		return "Flag15"
	case GameClanLadder:
		return "Flag16"
	case GameNotQuest:
		return "NotQuest"
	case GameInitialMapLoaded:
		return "Flag18"
	case GamePause:
		return "Pause"
	case GameMapCleanup:
		return "Flag20"
	case GameMapDownloadPending:
		return "Flag21"
	case GameMapEditor:
		return "Flag22"
	case GameMapGeneration:
		return "Flag23"
	case GameMapChangePending:
		return "Flag24"
	case GameWOLOfficialSession:
		return "Flag25"
	case GameWOLDirectLaunch:
		return "Flag26"
	case GameSuddenDeath:
		return "SuddenDeath"
	case GameMapIOInProgress:
		return "Flag28"
	case GameSessionLoopActive:
		return "Flag29"
	case GameFlag30:
		return "Flag30"
	case GameFlag31:
		return "Flag31"
	case GameFlag32:
		return "Flag32"
	}
	if bits.OnesCount(uint(f)) == 1 {
		return fmt.Sprintf("GameFlag(0x%x)", uint(f))
	}
	return strings.Join(f.SplitString(), " | ")
}

func (f GameFlag) Split() []GameFlag {
	var (
		list []GameFlag
		cur  = GameFlag(1)
	)
	for f != 0 {
		if f&0x1 != 0 {
			list = append(list, cur)
		}
		cur <<= 1
		f >>= 1
	}
	return list
}

func (f GameFlag) SplitGoString() []string {
	var arr []string
	for _, v := range f.Split() {
		arr = append(arr, v.GoString())
	}
	return arr
}

func (f GameFlag) SplitString() []string {
	var arr []string
	for _, v := range f.Split() {
		arr = append(arr, v.String())
	}
	return arr
}

// Has checks if one of the flags is set.
func (f GameFlag) Has(f2 GameFlag) bool {
	return f&f2 != 0
}

// HasAll checks if all of the flags are set.
func (f GameFlag) HasAll(f2 GameFlag) bool {
	return f&f2 == f2
}

// GetGame returns all game flags.
func GetGame() GameFlag {
	return activeGameFlags.state.Flags_5D53A4
}

// ResetGame resets all game flags.
func ResetGame() {
	activeGameFlags.state.Flags_5D53A4 = 0
}

// HasGame check if one of the game flags is set.
func HasGame(f GameFlag) bool {
	return GetGame().Has(f)
}

// SetGame sets one or more game flags.
func SetGame(f GameFlag) {
	bound := activeGameFlags
	if !bound.state.Set_40A4D0(f, bound.dirty) {
		return
	}
	for _, fnc := range gameFlagChangeHooks {
		fnc(f)
	}
	for _, fnc := range gameFlagSetHooks {
		fnc(f)
	}
}

// UnsetGame resets one or more game flags.
func UnsetGame(f GameFlag) {
	bound := activeGameFlags
	if !bound.state.Unset_40A540(f, bound.dirty) {
		return
	}
	for _, fnc := range gameFlagChangeHooks {
		fnc(f)
	}
	for _, fnc := range gameFlagUnsetHooks {
		fnc(f)
	}
}

// OnGameChange registers a hook that triggers when game flags change.
func OnGameChange(fnc func(f GameFlag)) {
	gameFlagChangeHooks = append(gameFlagChangeHooks, fnc)
}

// OnGameSet registers a hook that triggers when a game flag is set.
func OnGameSet(fnc func(f GameFlag)) {
	gameFlagSetHooks = append(gameFlagSetHooks, fnc)
}

// OnGameUnset registers a hook that triggers when a game flag is unset.
func OnGameUnset(fnc func(f GameFlag)) {
	gameFlagUnsetHooks = append(gameFlagUnsetHooks, fnc)
}
