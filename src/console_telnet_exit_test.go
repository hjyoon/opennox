package opennox

import (
	"context"
	"testing"

	"github.com/opennox/opennox/v1/legacy"
)

func TestConsoleTelnetGameExitClosesListener(t *testing.T) {
	oldContinue, oldMenu := mainloopContinue, menuOrHostLoopEnabled_59DC10
	oldConnected := legacy.SwapClientConnectionWord_69B828(0)
	t.Cleanup(func() {
		consoleTelnetTestStop(t, &noxTelnet)
		mainloopContinue, menuOrHostLoopEnabled_59DC10 = oldContinue, oldMenu
		legacy.SwapClientConnectionWord_69B828(oldConnected)
	})
	if err := noxTelnet.start(0, func(context.Context, bool, string) (bool, []string) { return true, nil }, "Password", "Bad password"); err != nil {
		t.Fatal(err)
	}
	noxTelnet.mu.Lock()
	run := noxTelnet.active
	noxTelnet.mu.Unlock()
	nox_game_exit_xxx2()
	if noxTelnet.address() != "" || mainloopContinue || menuOrHostLoopEnabled_59DC10 {
		t.Fatal("game exit left its console listener/game loop active")
	}
	var stopped consoleTelnetService
	stopped.active = run
	consoleTelnetTestStop(t, &stopped)
}
