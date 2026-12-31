package legacy

import (
	"context"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/console"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type consoleCommand func(index, count int, token func(int) *uint16) bool

// BindConsoleCommand preserves the legacy full token array and absolute indexes.
func BindConsoleCommand(command consoleCommand) console.CommandLegacyFunc {
	return func(_ context.Context, _ *console.Console, index int, tokens []string) bool {
		return command(index, len(tokens), consoleWideTokens(tokens))
	}
}

// BindMapRuleConsoleCommand passes the server when a map rule invokes a command.
func BindMapRuleConsoleCommand(command func(Server, int, int, func(int) *uint16) bool) console.CommandLegacyFunc {
	return func(ctx context.Context, _ *console.Console, index int, tokens []string) bool {
		return command(MapRuleConsoleServer(ctx), index, len(tokens), consoleWideTokens(tokens))
	}
}

func consoleWideTokens(tokens []string) func(int) *uint16 {
	return func(i int) *uint16 {
		return &append(utf16.Encode([]rune(tokens[i])), 0)[0]
	}
}

func consoleCommandDecimal(token *uint16) int64 {
	bits := uintptr(strconv.IntSize)
	if runtime.GOOS == "windows" {
		bits = 32
	}
	value, _, _ := scanLegacyLongWidth(token, 10, legacyLongPrefixes{}, bits)
	return value
}

// consoleMatchLimitDecimal_56782E parses the signed 32-bit Win32 long used by match commands.
func consoleMatchLimitDecimal_56782E(token *uint16) int32 {
	value, _, _ := scanLegacyLongWidth(token, 10, legacyLongPrefixes{}, 32)
	return int32(value)
}

const consoleCommandStringsFile = `C:\NoxPost\src\Client\System\parsecmd.c`

// GAME.EXE tests the pointer at 00450C34 before reading any characters.
func printConsoleText_450C30(cl console.Color, text string, present bool) {
	c := GetConsole()
	if !present {
		c.PrintOrError(cl, "")
		return
	}
	c.Print(cl, text)
}

func consoleCommandString(key string) *uint16 {
	return loadLocalizedString(key, consoleCommandStringsFile)
}

func printConsoleCommand(format *uint16, values ...formatValue) {
	var text [512]uint16
	formatWithArgs(&text[0], uintptr(len(text)-1), format, formatArguments{values: values})
	GetConsole().Print(console.ColorRed, alloc.GoString16S(text[:]))
}

func centerConsoleNumber(format *uint16, value int32) {
	var text [centerMessageTextCapacity]uint16
	values := [...]formatValue{{number: value}}
	formatWithArgs(&text[0], uintptr(len(text)-1), format, formatArguments{values: values[:]})
	printCenteredText445490(&text[0])
}

func ConsoleSetNetDebug(_, count int, _ func(int) *uint16) bool {
	if count != 2 {
		return false
	}
	noxflags.SetEngine(noxflags.EngineNetDebug)
	return true
}

func ConsoleUnsetNetDebug(_, count int, _ func(int) *uint16) bool {
	if count != 2 {
		return false
	}
	noxflags.UnsetEngine(noxflags.EngineNetDebug)
	return true
}

// ConsoleShowInfo_4414E0 plays the command sound and toggles the map info overlay.
// GAME.EXE PE32 file offset 0x0414E0.
func ConsoleShowInfo_4414E0(_, _ int, _ func(int) *uint16) bool {
	Nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
	toggleClientMapInfoOverlay_435F60()
	return true
}

func toggleClientMapInfoOverlay_435F60() int32 {
	enabled := &legacyWords.clientMapInfoOverlayEnabled_69A914
	*enabled = 1 - *enabled
	return int32(*enabled)
}

func ConsoleShowMem(_, _ int, _ func(int) *uint16) bool {
	currentMapFilenamePtr_409B30()
	memDumpNative413E30()
	return true
}

func ConsoleShowRank(_, _ int, _ func(int) *uint16) bool {
	if noxflags.HasGame(noxflags.GameOnline) {
		CycleRankView_4703F0()
	}
	return true
}

func ConsoleShowSequence(_, count int, _ func(int) *uint16) bool {
	// The original callback accepts only the command name and subcommand.
	return count == 2
}

func ConsoleWindow(index, count int, token func(int) *uint16) bool {
	if count > 1 {
		text := token(index)
		value := int(int32(consoleCommandDecimal(text)))
		if *text == '+' || *text == '-' {
			Nox_draw_setCutSize_476700(0, value)
		} else {
			Nox_draw_setCutSize_476700(value, 0)
		}
	}
	return true
}

func consoleSettingsWorld(s Server) *server.Server {
	if s != nil {
		return s.S()
	}
	return activeGameSettingsWorld()
}

// MapRuleSettingsWorld resolves rule commands to the map's world or the active console world.
func MapRuleSettingsWorld(ctx context.Context) *server.Server {
	return consoleSettingsWorld(MapRuleConsoleServer(ctx))
}

func ConsoleSetTime(index, count int, token func(int) *uint16) bool {
	return ConsoleSetTimeInServer(nil, index, count, token)
}

func ConsoleSetTimeInServer(s Server, _, count int, token func(int) *uint16) bool {
	if count != 3 {
		return false
	}
	settings := ActiveGameSettingsRecordInWorld_4165B0(consoleSettingsWorld(s))
	if text := token(2); text != nil {
		minutes := consoleMatchLimitDecimal_56782E(text)
		if s == nil {
			s = GetServer()
		}
		s.SetGameModeTimeLimitMinutes_40A040(int(settings.GameFlags), int(minutes))
	}
	return true
}

func ConsoleSetLessons(index, count int, token func(int) *uint16) bool {
	return ConsoleSetLessonsInServer(nil, index, count, token)
}

func ConsoleSetLessonsInServer(s Server, _, count int, token func(int) *uint16) bool {
	if count != 3 {
		return false
	}
	text := token(2)
	world := consoleSettingsWorld(s)
	settings := ActiveGameSettingsRecordInWorld_4165B0(world)
	if text != nil {
		setGameModeScoreLimitInWorld_409FB0(world, int16(settings.GameFlags), uint16(consoleMatchLimitDecimal_56782E(text)))
	}
	return true
}

func setGameModeScoreLimit_409FB0(mode int16, limit uint16) {
	setGameModeScoreLimitInWorld_409FB0(activeGameSettingsWorld(), mode, limit)
}

func setGameModeScoreLimitInWorld_409FB0(world *server.Server, mode int16, limit uint16) {
	cell := gameModeScoreLimitSlotInWorld_5D5334(world, gameModeRuleIndex_409A70(mode))
	if *cell == limit {
		return
	}
	limit = min(999, limit)
	*cell = limit
	MarkServerSettingsDirtyInWorld_40A670(world)
	if world == activeGameSettingsWorld() && Nox_client_isConnected() {
		format := loadLocalizedString("parsecmd.c:lessonsset", `C:\NoxPost\src\Common\System\settings.c`)
		centerConsoleNumber(format, int32(limit))
	}
}

func ConsoleReenter(index, count int, token func(int) *uint16) bool {
	return ConsoleReenterInServer(nil, index, count, token)
}

// ConsoleReenterInServer applies the original offline gate to the match
// executing a map rule.
func ConsoleReenterInServer(game Server, _, _ int, _ func(int) *uint16) bool {
	var world *server.Server
	if game != nil {
		world = game.S()
	}
	if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameOnline) {
		return true
	}
	if usesSharedMapState(world) {
		setMatchReentryAllowed_40AA60(1)
	} else {
		world.Elimination.ReentryAllowed_5D5348 = 1
	}
	return true
}

func setConsoleEquipmentRule(world *server.Server, token *uint16, bit int, label string) bool {
	var state string
	switch strings.ToLower(alloc.GoString16(token)) {
	case "on":
		EnableServerRuleFlagsInWorld_409E70(world, bit)
		state = "cmd_token:on"
	case "off":
		DisableServerRuleFlagsInWorld_409EC0(world, bit)
		state = "cmd_token:off"
	default:
		return false
	}
	MarkServerSettingsDirtyInWorld_40A670(world)
	value := consoleCommandString(state)
	format := consoleCommandString(label)
	printConsoleCommand(format, formatValue{text: unsafe.Pointer(value)})
	return true
}

func ConsoleSetWeapons(index, count int, token func(int) *uint16) bool {
	return ConsoleSetWeaponsInServer(nil, index, count, token)
}

func ConsoleSetWeaponsInServer(s Server, index, count int, token func(int) *uint16) bool {
	return count == 3 && setConsoleEquipmentRule(consoleSettingsWorld(s), token(index), ServerRuleWeapons, "weapons")
}

func ConsoleSetStaffs(index, count int, token func(int) *uint16) bool {
	return ConsoleSetStaffsInServer(nil, index, count, token)
}

func ConsoleSetStaffsInServer(s Server, index, count int, token func(int) *uint16) bool {
	return count == 3 && setConsoleEquipmentRule(consoleSettingsWorld(s), token(index), ServerRuleStaffs, "staffs")
}

func ConsoleSetPlayers(index, count int, token func(int) *uint16) bool {
	return ConsoleSetPlayersInServer(nil, index, count, token)
}

func ConsoleSetPlayersInServer(s Server, _, count int, token func(int) *uint16) bool {
	if count != 3 {
		return false
	}
	world := consoleSettingsWorld(s)
	showLocalFeedback := s == nil || usesSharedMapState(world)
	var limit int
	if text := token(2); text != nil {
		limit = min(999, max(0, int(consoleMatchLimitDecimal_56782E(text))))
		if ServerPlayerLimitInWorld_409FA0(world) == limit {
			return true
		}
		setServerPlayerLimitInWorld_409F80(world, int32(limit))
		if showLocalFeedback && accessListRefreshUI416720 != nil {
			accessListRefreshUI416720()
		}
	}
	if showLocalFeedback {
		centerConsoleNumber(consoleCommandString("playersset"), int32(limit))
	}
	return true
}

func ConsoleUnavailable(_, _ int, _ func(int) *uint16) bool {
	printConsoleCommand(consoleCommandString("notyetimplemented"))
	return true
}

func ConsoleSetCycle(index, count int, token func(int) *uint16) bool {
	return ConsoleSetCycleInServer(nil, index, count, token)
}

func ConsoleSetCycleInServer(s Server, index, count int, token func(int) *uint16) bool {
	if count != 3 {
		return false
	}
	world := consoleSettingsWorld(s)
	switch strings.ToLower(alloc.GoString16(token(index))) {
	case "on":
		SetMapCycleEnabledInWorld_4D0D90(world, 1)
		printConsoleCommand(consoleCommandString("MapCycleOn"))
	case "off":
		SetMapCycleEnabledInWorld_4D0D90(world, 0)
		printConsoleCommand(consoleCommandString("MapCycleOff"))
	default:
		return false
	}
	if s == nil || usesSharedMapState(world) {
		RefreshServerGeneralOptions_4AD840()
	}
	return true
}

func ConsoleSetConnectionQuality(rate int32, online bool) console.CommandLegacyFunc {
	return BindMapRuleConsoleCommand(func(s Server, _, _ int, _ func(int) *uint16) bool {
		if s == nil {
			setConsoleConnectionQuality(rate, online)
		} else {
			setConsoleConnectionQualityInWorld(s.S(), rate, online)
		}
		return true
	})
}

func setConsoleConnectionQuality(rate int32, online bool) {
	setConsoleConnectionQualityInWorld(nil, rate, online)
}

func setConsoleConnectionQualityInWorld(world *server.Server, rate int32, online bool) {
	internet := bool2int(online)
	shared := usesSharedMapState(world)
	if shared {
		SetInternetGameFlag_85B7B0(internet)
	} else {
		world.InternetGameFlag_85B7B0 = uint32(internet)
	}
	setServerUpdateRateInWorld_40A6D0(world, defaultServerUpdateRate_40A710(rate))
	if shared {
		SetServerConnectionType_5D53A0(int(rate))
		RefreshServerGeneralOptions_4AD840()
	} else {
		world.ServerConnectionType_5D53A0 = uint32(rate)
	}
}

func ConsoleCheatAbility(_, _ int, _ func(int) *uint16) bool {
	if !noxflags.HasGame(noxflags.GameOnline) {
		players := &GetServer().S().Players
		for pl := players.First(); pl != nil; pl = players.Next(pl) {
			if pl.PlayerUnit != nil {
				CancelUnitAbilities_4FC180(pl.PlayerUnit)
			}
		}
	}
	return true
}

func ConsoleCheatLevel(_, count int, token func(int) *uint16) bool {
	if noxflags.HasGame(noxflags.GameOnline) {
		return true
	}
	if count < 3 {
		return false
	}
	players := &GetServer().S().Players
	for pl := players.First(); pl != nil; pl = players.Next(pl) {
		if pl.PlayerUnit != nil {
			playerLevelSetCall4EF410(pl.PlayerUnit, byte(consoleCommandDecimal(token(2))))
		}
	}
	return true
}

func centerConsoleName(format, name *uint16) {
	var text [centerMessageTextCapacity]uint16
	formatWideStringArgs(text[:], format, name, nil)
	printCenteredText445490(&text[0])
}

func ConsoleBan(index, count int, token func(int) *uint16) bool {
	if count != 2 {
		return false
	}
	name := token(index)
	pl := playerByNameNative4170D0(name)
	if pl == nil {
		addServerBan_416770(0, unsafe.Pointer(name), nil)
		centerConsoleName(consoleCommandString("banDisallow"), name)
		return true
	}
	if pl.PlayerInd == server.HostPlayerIndex {
		printLocalizedCenterMessage("cantbanyourself", consoleCommandStringsFile)
		return true
	}
	if noxflags.HasGame(noxflags.GameModeQuest) {
		SaveAndDisconnectQuestPlayer_4DCFB0(pl.PlayerUnit)
	} else {
		Nox_xxx_playerDisconnByPlrID_4DEB00(ntype.PlayerInd(pl.PlayerInd))
	}
	addServerBan_416770(0, unsafe.Pointer(name), unsafe.Pointer(&pl.SerialBuf[0]))
	centerConsoleName(consoleCommandString("banned"), &pl.NameFinal[0])
	return true
}

func ConsoleKick(index, count int, token func(int) *uint16) bool {
	if count != 2 {
		return false
	}
	pl := playerByNameNative4170D0(token(index))
	if pl == nil {
		return true
	}
	if pl.PlayerInd == server.HostPlayerIndex {
		printLocalizedCenterMessage("cantkickyourself", consoleCommandStringsFile)
		return true
	}
	if noxflags.HasGame(noxflags.GameModeQuest) {
		SaveAndDisconnectQuestPlayer_4DCFB0(pl.PlayerUnit)
	} else {
		Nox_xxx_playerCallDisconnect_4DEAB0(ntype.PlayerInd(pl.PlayerInd), 4)
		centerConsoleName(consoleCommandString("kicked"), &pl.NameFinal[0])
	}
	return true
}

func ConsoleTeam(index, count int, token func(int) *uint16) bool {
	return ConsoleTeamInServer(nil, index, count, token)
}

// 00440CC0 enters the Chat guard at 00980E30 and the action at 00980DCC.
// Require an exact 0 to remove teams. The original also removes them on typos.
func ConsoleTeamInServer(s Server, _, count int, token func(int) *uint16) bool {
	if count != 3 {
		return false
	}
	if s == nil {
		s = GetServer()
	}
	if s == nil {
		return false
	}
	world := s.S()
	if !GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeChat) {
		return false
	}
	switch alloc.GoString16(token(2)) {
	case "1":
		if world.Teams.Count() != 2 {
			createChatTeamsInWorld_4185B0(world)
			TeamAutoAssignInWorld_4181F0(world, false)
		}
	case "0":
		s.TeamsRemoveActive(true)
	default:
		return false
	}
	return true
}
