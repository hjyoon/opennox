package opennox

import (
	"context"
	"strings"

	"github.com/opennox/libs/console"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

var (
	consoleWaitSysOpPass bool
)

func init() {
	noxConsole.Register(&console.Command{
		Token:  "exec",
		HelpID: "exechelp",
		Flags:  console.Server,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			if len(tokens) != 1 {
				return false
			}
			cur := console.CurCommand(ctx)
			if !noxflags.HasGame(noxflags.GameHost) {
				s := strMan.GetStringInFile("RemoteExec", "parsecmd.c")
				c.Printf(console.ColorRed, s, cur)
			}
			sendServerConsoleCommand_440950(1, cur)
			return true
		},
	})
	noxConsole.Register(&console.Command{
		Token:  "broadcast",
		HelpID: "broadcasthelp",
		Flags:  console.Server,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			if len(tokens) == 0 {
				return false
			}
			cmd := strings.Join(tokens, " ")
			sendServerConsoleCommand_440950(5, cmd)
			return true
		},
	})
	noxConsole.Register(&console.Command{
		Token:  "watch",
		HelpID: "watchhelp",
		Flags:  console.ClientServer,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			cmd := strings.Join(tokens, " ")
			if noxflags.HasGame(noxflags.GameHost) {
				pl := clientPlayer()
				handleRemoteConsoleCommand_443E90(pl, 4, cmd)
			} else {
				sendServerConsoleCommand_440950(4, cmd)
			}
			return true
		},
	})
	noxConsole.Register(&console.Command{
		Token:  "say",
		HelpID: "sayhelp",
		Flags:  console.ClientServer,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			if len(tokens) == 0 {
				return false
			}
			text := strings.TrimPrefix(console.CurCommand(ctx), "say ")
			sendChatMessage_46A4B0(text, 0)
			return true
		},
	})
	noxConsole.Register(&console.Command{
		Token:  "sysop",
		HelpID: "nohelp",
		Flags:  console.ClientServer | console.NoHelp,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			if len(tokens) == 0 {
				consoleWaitSysOpPass = true
				str := c.Strings().GetStringInFile("enterSysopPW", "parsecmd.c")
				c.Print(console.ColorRed, str)
			} else if console.IsClient(ctx) {
				s := strings.TrimPrefix(console.CurCommand(ctx), "sysop ")
				sendServerConsoleCommand_440950(2, s)
			}
			return true
		},
	})
	noxConsole.Register(&console.Command{
		Token:  "execrul",
		HelpID: "execrulhelp",
		Flags:  console.ClientServer | console.WorldScoped,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			if len(tokens) != 1 {
				return false
			}
			path := tokens[0]
			// 00443843 checks the entire argument, including directory names.
			if !strings.ContainsRune(path, '.') {
				path += ".rul"
			}
			str := c.Strings().GetStringInFile("ExecutingRul", "parsecmd.c")
			str = strings.ReplaceAll(str, "%S", "%s")
			c.Printf(console.ColorRed, str, path)
			execRuleFile(ctx, c, path)
			return true
		},
	})
}
