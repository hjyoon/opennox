package opennox

import (
	"context"

	"github.com/opennox/libs/env"
	"github.com/opennox/libs/log"
	"github.com/opennox/libs/strman"

	"github.com/opennox/libs/console"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
)

var (
	consoleMux = console.NewMultiPrinter(
		console.LogPrinter(log.New("console")),
	)
	noxConsole = console.New(consoleMux)
)

func initConsole(sm *strman.StringManager) {
	restoreConsoleCommands(noxConsole)
	if env.IsDevMode() {
		noxConsole.SetCheats(true)
	}
	noxConsole.Localize(sm, "on", "off", "force", "ctf", "coop", "team", "respawn", "all")
}

func init() {
	noxConsole.SetExec(execConsoleCmd)
	for _, c := range noxCommands {
		noxConsole.Register(c)
	}
}

var (
	noxCmdList = &console.Command{Token: "list", HelpID: "listhelp", Flags: console.ClientServer, Sub: []*console.Command{
		{Token: "maps", HelpID: "listmapshelp", Flags: console.ClientServer, Func: consoleListMaps},
		{Token: "users", HelpID: "listusershelp", Flags: console.ClientServer | console.WorldScoped, Func: consoleListUsers_4434B0},
	}}
	noxCmdSet = &console.Command{Token: "set", HelpID: "sethelp", Flags: console.ClientServer, Sub: []*console.Command{
		{Token: "cycle", HelpID: "setcyclehelp", Flags: console.Server | console.WorldScoped, LegacyFunc: legacy.BindMapRuleConsoleCommand(legacy.ConsoleSetCycleInServer)},
		{Token: "frameratelimiter", HelpID: "setfrhelp", Flags: console.Server | console.Cheat, Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			if len(tokens) != 0 {
				return false
			}
			setEnableFrameLimit(true)
			return true
		}},
		{Token: "lessons", HelpID: "setlessonshelp", Flags: console.Server | console.WorldScoped, LegacyFunc: legacy.BindMapRuleConsoleCommand(legacy.ConsoleSetLessonsInServer)},
		{Token: "monsters", HelpID: "setmnstrshelp", Flags: console.Server | console.Cheat | console.WorldScoped, Func: consoleSetMonsters_442950},
		{Token: "name", HelpID: "setnamehelp", Flags: console.Server | console.WorldScoped, Func: consoleSetName_442840},
		{Token: "netdebug", HelpID: "setnetdebughelp", Flags: console.ClientServer | console.Cheat, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleSetNetDebug)},
		{Token: "ob", HelpID: "setobshelp", Flags: console.ClientServer | console.Cheat, Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			cur := console.CurCommand(ctx)
			s := c.Strings().GetStringInFile("processingobs", "parsecmd.c")
			c.Print(console.ColorRed, s)
			if noxflags.HasGame(noxflags.GameHost) {
				handleRemoteConsoleCommand_443E90(clientPlayer(), 0, cur)
			} else {
				sendServerConsoleCommand_440950(0, cur)
			}
			return true
		}},
		{Token: "players", HelpID: "setplayershelp", Flags: console.Server | console.WorldScoped, LegacyFunc: legacy.BindMapRuleConsoleCommand(legacy.ConsoleSetPlayersInServer)},
		{Token: "quality", HelpID: "setqualityhelp", Flags: console.ClientServer, Sub: []*console.Command{
			{Token: "modem", HelpID: "setqualmodemhelp", Flags: console.ClientServer | console.WorldScoped, LegacyFunc: legacy.ConsoleSetConnectionQuality(4, true)},
			{Token: "isdn", HelpID: "setqualisdnhelp", Flags: console.ClientServer | console.WorldScoped, LegacyFunc: legacy.ConsoleSetConnectionQuality(3, true)},
			{Token: "cable", HelpID: "setqualcablehelp", Flags: console.ClientServer | console.WorldScoped, LegacyFunc: legacy.ConsoleSetConnectionQuality(2, true)},
			{Token: "T1", HelpID: "setqualT1help", Flags: console.ClientServer | console.WorldScoped, LegacyFunc: legacy.ConsoleSetConnectionQuality(1, true)},
			{Token: "LAN", HelpID: "setqualLANhelp", Flags: console.ClientServer | console.WorldScoped, LegacyFunc: legacy.ConsoleSetConnectionQuality(1, false)},
		}},
		{Token: "savedebugcmd", HelpID: "setsavedebughelp", Flags: console.Server, Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			noxflags.SetEngine(noxflags.EngineSaveDebug)
			s := c.Strings().GetStringInFile("savedebugset", "parsecmd.c")
			c.Print(console.ColorRed, s)
			return true
		}},
		{Token: "spell", HelpID: "setspellhelp", Flags: console.Server | console.WorldScoped, Func: consoleSetSpell_442B00},
		{Token: "spellpoints", HelpID: "setspellptshelp", Flags: console.Server | console.Cheat, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleUnavailable)},
		{Token: "staffs", HelpID: "setstaffshelp", Flags: console.Server | console.Cheat | console.WorldScoped, LegacyFunc: legacy.BindMapRuleConsoleCommand(legacy.ConsoleSetStaffsInServer)},
		{Token: "sysop", HelpID: "setsysophelp", Flags: console.Server, Func: consoleSetSysopPassword_440E10},
		{Token: "time", HelpID: "settimehelp", Flags: console.Server | console.WorldScoped, LegacyFunc: legacy.BindMapRuleConsoleCommand(legacy.ConsoleSetTimeInServer)},
		{Token: "weapons", HelpID: "setweaponshelp", Flags: console.Server | console.Cheat | console.WorldScoped, LegacyFunc: legacy.BindMapRuleConsoleCommand(legacy.ConsoleSetWeaponsInServer)},
		{Token: "team", HelpID: "officialonly", Flags: console.Server | console.Cheat | console.FlagDedicated | console.WorldScoped, LegacyFunc: legacy.BindMapRuleConsoleCommand(legacy.ConsoleTeamInServer)},
		{Token: "mode", HelpID: "officialonly", Flags: console.Server | console.Cheat | console.FlagDedicated | console.WorldScoped, Func: consoleDedicatedOnly(consoleSetMode_440CE0)},
	}}
	noxCmdUnSet = &console.Command{Token: "unset", HelpID: "unsethelp", Flags: console.ClientServer, Sub: []*console.Command{
		{Token: "frameratelimiter", HelpID: "unsetfrhelp", Flags: console.Server, Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			if len(tokens) != 0 {
				return false
			}
			setEnableFrameLimit(false)
			return true
		}},
		{Token: "netdebug", HelpID: "unsetnetdebug", Flags: console.ClientServer, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleUnsetNetDebug)},
	}}
	noxCmdShow = &console.Command{Token: "show", HelpID: "showhelp", Flags: console.ClientServer, Sub: []*console.Command{
		{
			Token:  "bindings",
			HelpID: "showbindingshelp",
			Flags:  console.ClientServer,
			Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
				if len(tokens) != 0 {
					return false
				}
				return c.Exec(ctx, "bindings")
			},
		},
		{Token: "motd", HelpID: "showmotdhelp", Flags: console.ClientServer, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleShowMOTD)},
		{Token: "rank", HelpID: "showrankhelp", Flags: console.ClientServer, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleShowRank)},
		{Token: "ai", HelpID: "showaihelp", Flags: console.Server | console.Cheat, Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			noxflags.ToggleEngine(noxflags.EngineShowAI)
			return true
		}},
		{Token: "info", HelpID: "showinfohelp", Flags: console.ClientServer | console.NoHelp, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleShowInfo_4414E0)},
		{Token: "mem", HelpID: "showmemhelp", Flags: console.ClientServer | console.Cheat, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleShowMem)},
		{Token: "netstat", HelpID: "shownetstathelp", Flags: console.ClientServer, Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			noxClient.guiFPS.toggleFPSCounter_470A60()
			return true
		}},
		{Token: "seq", HelpID: "showseqhelp", Flags: console.ClientServer | console.Cheat, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleShowSequence)},
	}}
	noxCmdCheat = &console.Command{Token: "cheat", HelpID: "cheathelp", Flags: console.Server | console.Cheat, Sub: []*console.Command{
		{Token: "ability", HelpID: "cheatabilityhelp", Flags: console.Server, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleCheatAbility)},
		{Token: "level", HelpID: "cheatlevelhelp", Flags: console.Server, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleCheatLevel)},
		{Token: "re-enter", HelpID: "", Flags: console.Server | console.WorldScoped, LegacyFunc: legacy.BindMapRuleConsoleCommand(legacy.ConsoleReenterInServer)},
	}}
	noxCommands = []*console.Command{
		noxCmdList,
		noxCmdSet,
		noxCmdUnSet,
		noxCmdShow,
		noxCmdCheat,
		{Token: "allow", HelpID: "allowhelp", Flags: console.Server, Sub: []*console.Command{
			{Token: "user", HelpID: "allowuserhelp", Flags: console.Server, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleUnavailable)},
			{Token: "IP", HelpID: "allowiphelp", Flags: console.Server, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleUnavailable)},
		}},
		{Token: "audtest", HelpID: "sethelp", Flags: console.ClientServer, Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return true
		}},
		{Token: "ban", HelpID: "banhelp", Flags: console.Server, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleBan)},
		{Token: "exit", HelpID: "exithelp", Flags: console.ClientServer, Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			if noxflags.HasGame(noxflags.GameModeQuest) && noxflags.HasGame(noxflags.GameHost) {
				noxServer.restoreSavedPlayerStats_4D6B10(false)
			}
			if noxflags.HasGame(noxflags.GameWOLDirectLaunch) {
				requestClientQuit_4460C0()
			}
			nox_game_exit_xxx2()
			return true
		}},
		{Token: "kick", HelpID: "kickhelp", Flags: console.Server, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleKick)},
		{Token: "log", HelpID: "loghelp", Flags: console.ClientServer | console.Cheat, Sub: []*console.Command{
			{Token: "console", HelpID: "logconsolehelp", Flags: console.ClientServer, Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
				if len(tokens) != 0 {
					return false
				}
				noxflags.SetEngine(noxflags.EngineLogToConsole)
				return true
			}},
			{Token: "file", HelpID: "logfilehelp", Flags: console.ClientServer, Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
				return true
			}},
			{Token: "stop", HelpID: "logstophelp", Flags: console.ClientServer, Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
				return true
			}},
		}},
		{Token: "menu", HelpID: "menuhelp", Flags: console.ClientServer, Sub: []*console.Command{
			{Token: "vidopt", HelpID: "menuvidopthelp", Flags: console.ClientServer, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleMenuVideoOptions)},
			{Token: "options", HelpID: "menuoptionshelp", Flags: console.ClientServer, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleMenuServerOptions)},
		}},
		{Token: "mute", HelpID: "mutehelp", Flags: console.ClientServer | console.WorldScoped, Func: consoleMute_4436E0},
		{Token: "quit", HelpID: "quithelp", Flags: console.ClientServer, Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			requestClientQuit_4460C0()
			return true
		}},
		{Token: "unmute", HelpID: "unmutehelp", Flags: console.ClientServer | console.WorldScoped, Func: consoleUnmute_443610},
		{Token: "window", HelpID: "windowhelp", Flags: console.ClientServer, LegacyFunc: legacy.BindConsoleCommand(legacy.ConsoleWindow)},
	}
)
