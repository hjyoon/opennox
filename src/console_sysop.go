package opennox

import (
	"context"

	"github.com/opennox/libs/console"
	"github.com/opennox/opennox/v1/legacy"
)

func consoleSetSysopPassword_440E10(_ context.Context, c *console.Console, args []string) bool {
	if len(args) != 1 {
		return false
	}
	if !legacy.SetSysopPassword_40A610(args[0]) {
		c.Print(console.ColorRed, "Sysop password must fit in 9 UTF-16 units without NUL characters.")
		return true
	}
	consoleMessage(c, "sysoppasswordset")
	return true
}
