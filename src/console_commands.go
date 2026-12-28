package opennox

import (
	"context"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 00430D00 sets this word when selecting the MMX renderer.
var mmxRenderingEnabled_699160 uint32

func consoleCommandAt(c *console.Console, path string) *console.Command {
	commands := c.Commands()
	var found *console.Command
	for _, token := range strings.Fields(path) {
		found = nil
		for _, cmd := range commands {
			if cmd.Token == token {
				found = cmd
				commands = cmd.Sub
				break
			}
		}
		if found == nil {
			return nil
		}
	}
	return found
}

// Restore commands registered by the console and apply the dedicated-only gates.
func restoreConsoleCommands(c *console.Console) {
	for path, fn := range map[string]console.CommandFunc{
		"list spells": consoleListSpells, "bind": consoleBind_440A50,
		"log file": consoleLogFile_441870, "log stop": consoleLogStop_4418F0,
	} {
		if cmd := consoleCommandAt(c, path); cmd != nil {
			cmd.Func, cmd.LegacyFunc = fn, nil
		}
	}
	// libs/console.AsDedicated stores false in its context. Preserve the
	// original dedicated-only gate explicitly, without modifying that module.
	for _, path := range []string{"set mode", "set team"} {
		if cmd := consoleCommandAt(c, path); cmd != nil && cmd.Flags.Has(console.FlagDedicated) {
			cmd.Flags &^= console.FlagDedicated
			if fn := cmd.LegacyFunc; fn != nil {
				cmd.LegacyFunc = func(ctx context.Context, c *console.Console, ind int, tokens []string) bool {
					if console.IsClient(ctx) || !noxflags.HasEngine(noxflags.EngineNoRendering) {
						return true
					}
					return fn(ctx, c, ind, tokens)
				}
			}
		}
	}
	if show := consoleCommandAt(c, "show"); show != nil && consoleCommandAt(c, "show mmx") == nil {
		show.Register(&console.Command{Token: "mmx", HelpID: "showmmxhelp", Flags: console.ClientServer, Func: consoleShowMMX})
	}
}

func consoleDedicatedOnly(fn console.CommandFunc) console.CommandFunc {
	return func(ctx context.Context, c *console.Console, args []string) bool {
		if console.IsClient(ctx) || !noxflags.HasEngine(noxflags.EngineNoRendering) {
			return true
		}
		return fn(ctx, c, args)
	}
}

func consoleMessage(c *console.Console, id strman.ID, args ...interface{}) {
	format := c.Strings().GetStringInFile(id, "parsecmd.c")
	format = strings.ReplaceAll(format, "%S", "%s")
	c.Printf(console.ColorRed, format, args...)
}

func consoleSetName_442840(ctx context.Context, c *console.Console, args []string) bool {
	if len(args) == 0 {
		return false
	}
	name := strings.Join(args, " ")
	if name != "" {
		bounded := name
		if len(bounded) > 15 {
			bounded = bounded[:15]
			for !utf8.ValidString(bounded) {
				bounded = bounded[:len(bounded)-1]
			}
		}
		legacy.SetServerNameInWorld_40A440(legacy.MapRuleSettingsWorld(ctx), bounded)
		consoleMessage(c, "setgamename", name)
	}
	return true
}

func consoleSetMonsters_442950(ctx context.Context, c *console.Console, args []string) bool {
	if len(args) < 1 || len(args) > 2 {
		return false
	}
	world := legacy.MapRuleSettingsWorld(ctx)
	mask, message, state := legacy.ServerRuleMonsters, strman.ID("monsters"), args[0]
	respawn := strings.EqualFold(state, "respawn")
	if respawn {
		if len(args) != 2 {
			return false
		}
		mask, message, state = legacy.ServerRuleMonsterRespawn, "monsterrespawn", args[1]
	}
	switch strings.ToLower(state) {
	case "on":
		legacy.EnableServerRuleFlagsInWorld_409E70(world, mask)
	case "off":
		if respawn {
			// GAME.EXE 004429FC enables the respawn bit for "respawn off" too.
			legacy.EnableServerRuleFlagsInWorld_409E70(world, mask)
		} else {
			legacy.DisableServerRuleFlagsInWorld_409EC0(world, mask)
		}
	default:
		return false
	}
	legacy.MarkServerSettingsDirtyInWorld_40A670(world)
	consoleMessage(c, message, c.Strings().GetStringInFile(strman.ID("cmd_token:"+strings.ToLower(state)), "parsecmd.c"))
	return true
}

func consoleSetSpell_442B00(ctx context.Context, c *console.Console, args []string) bool {
	if len(args) != 2 {
		return false
	}
	s := consoleCommandServer(ctx)
	if consoleCommandGameFlags(s).Has(noxflags.GameModeChat) {
		consoleMessage(c, "NotInChat", args[0])
		return true
	}
	if s == nil {
		c.Print(console.ColorRed, "No game server is available.")
		return true
	}
	id := s.Spells.ByTitle(args[0])
	if id == spell.SPELL_INVALID {
		id = spell.ParseID(strings.ToUpper(args[0]))
	}
	sp := s.Spells.DefByInd(id)
	if sp == nil {
		consoleMessage(c, "invalidspell", args[0])
		return false
	}
	var enabled bool
	var message strman.ID
	switch strings.ToLower(args[1]) {
	case "on":
		if id == spell.SPELL_WALL && (consoleCommandGameFlags(s).Has(noxflags.GameModeFlagBall) ||
			noxflags.GameFlag(legacy.ActiveGameSettingsRecordInWorld_4165B0(s.Server).GameFlags).Has(noxflags.GameModeFlagBall)) {
			return true
		}
		enabled, message = true, "spellenabled"
	case "off":
		message = "spelldisabled"
	default:
		return false
	}
	if sp.Enabled != enabled {
		s.Spells.Enable(id, enabled)
		legacy.MarkServerSettingsDirtyInWorld_40A670(s.Server)
		consoleMessage(c, message, args[0])
	}
	return true
}

func consoleSetMode_440CE0(ctx context.Context, _ *console.Console, args []string) bool {
	world := legacy.MapRuleSettingsWorld(ctx)
	if len(args) != 1 || !legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeChat) {
		return false
	}
	// GAME.EXE 00440D0A reads the seven PE32 name and mode pairs at 0059E0C0.
	for _, mode := range [...]struct {
		name  string
		flags noxflags.GameFlag
	}{
		{"Arena", noxflags.GameModeArena},
		{"Elimination", noxflags.GameModeElimination},
		{"CTF", noxflags.GameModeCTF},
		{"KOTR", noxflags.GameModeKOTR},
		{"Flagball", noxflags.GameModeFlagBall},
		{"Individual", noxflags.GameIndividualLadder},
		{"Clan", noxflags.GameClanLadder},
	} {
		if strings.EqualFold(args[0], mode.name) {
			settings := legacy.GameSettingsRecordInWorld_416590(world, server.GameSettingsOptionsRecordIndex)
			settings.GameFlags = settings.GameFlags&0xE80F | uint16(mode.flags)
			break
		}
	}
	return true
}

func consoleChangeMute(ctx context.Context, c *console.Console, args []string, muted bool) bool {
	if len(args) < 1 || len(args) > 2 {
		return false
	}
	mask, name := uint32(server.PlayerStatusClientMuted), args[0]
	if !console.IsClient(ctx) && strings.EqualFold(name, "all") {
		if len(args) != 2 {
			return false
		}
		mask, name = server.PlayerStatusServerMuted, args[1]
	}
	var found *server.Player
	if noxServer != nil && (mask == server.PlayerStatusServerMuted || noxflags.HasGame(noxflags.GameClient)) {
		for _, p := range noxServer.Players.List() {
			if strings.EqualFold(p.Name(), name) && (!muted || mask == server.PlayerStatusServerMuted || p.Index() != server.HostPlayerIndex) {
				found = p
				break
			}
		}
	}
	message := strman.ID("UserNotFound")
	if found != nil {
		if muted {
			noxServer.NeedPlayerStatus4174F0(found, mask)
			message = "Muted"
		} else {
			noxServer.UnsetPlayerStatus417530(found, mask, server.PlayerUnsetStatusRuntime417530{})
			message = "UnMuted"
		}
	}
	consoleMessage(c, message, name)
	return true
}

func consoleMute_4436E0(ctx context.Context, c *console.Console, args []string) bool {
	return consoleChangeMute(ctx, c, args, true)
}

func consoleUnmute_443610(ctx context.Context, c *console.Console, args []string) bool {
	return consoleChangeMute(ctx, c, args, false)
}

func consoleListUsers(ctx context.Context, c *console.Console, _ []string) bool {
	consoleMessage(c, "userslist")
	if noxServer != nil {
		for _, p := range noxServer.Players.List() {
			name := p.Name()
			if !console.IsClient(ctx) && p.StatusFlags&server.PlayerStatusServerMuted != 0 {
				name += ", " + c.Strings().GetStringInFile("SysMuted", "parsecmd.c")
			}
			if p.StatusFlags&server.PlayerStatusClientMuted != 0 {
				name += ", " + c.Strings().GetStringInFile("ClientMuted", "parsecmd.c")
			}
			c.Print(console.ColorRed, name)
		}
	}
	return true
}

func consoleListMaps(_ context.Context, c *console.Console, _ []string) bool {
	names := legacy.ConsoleMapNames4D09B0()
	for i := 0; i < len(names); i += 4 {
		var line strings.Builder
		for j := i; j < len(names) && j < i+4; j++ {
			fmt.Fprintf(&line, "%-20.20s", names[j]+".map")
		}
		c.Print(console.ColorRed, line.String())
	}
	return true
}

func consoleListSpells(_ context.Context, c *console.Console, _ []string) bool {
	if noxServer != nil {
		for _, sp := range noxServer.Spells.Defs() {
			state := "X"
			if !sp.IsValid() {
				state = "INVALID"
			} else if sp.Enabled {
				state = "ok"
			}
			c.Printf(console.ColorRed, "%3d\t%-40.40s\t%-40.40q\tcost: %-3d\t%-8s", sp.ID, sp.ID.String(), sp.Title, sp.Def.ManaCost, state)
		}
	}
	return true
}

func consoleBind_440A50(ctx context.Context, c *console.Console, args []string) bool {
	if len(args) < 2 {
		return false
	}
	input := console.CurCommand(ctx)
	tokens := consoleInputTokens(input)
	if len(tokens) < 3 {
		return false
	}
	// Preserve quotes in the bound command, including multi-word names.
	return c.BindKeyByName(args[0], strings.TrimSpace(input[tokens[1].end:]))
}

func consoleLogFile_441870(_ context.Context, c *console.Console, args []string) bool {
	if len(args) != 1 || args[0] == "" {
		return false
	}
	// Append prevents a repeated console command from destroying earlier logs.
	f, err := os.OpenFile(args[0], os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		c.Print(console.ColorRed, err.Error())
		return true
	}
	setLogFile(f)
	noxflags.SetEngine(noxflags.EngineLogToFile)
	return true
}

func consoleLogStop_4418F0(_ context.Context, _ *console.Console, args []string) bool {
	if len(args) != 0 {
		return false
	}
	closeLog()
	noxflags.UnsetEngine(noxflags.EngineLogToFile | noxflags.EngineLogToConsole)
	return true
}

func consoleShowMMX(_ context.Context, c *console.Console, _ []string) bool {
	id := strman.ID("MMXNotEnabled")
	if mmxRenderingEnabled_699160 != 0 {
		id = "MMXEnabled"
	}
	consoleMessage(c, id)
	return true
}
