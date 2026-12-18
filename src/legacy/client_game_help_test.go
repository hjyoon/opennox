package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
)

func TestChatHelpAcceptUsesControlBeforeClickSound49C760(t *testing.T) {
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	oldClient, oldHelp, oldSound := GetClient, gameSetupWindows.help, ClientPlaySoundSpecial
	oldFlags, oldPref := noxflags.GetGame(), Get_nox_server_sanctuaryHelp_54276()
	t.Cleanup(func() {
		GetClient, gameSetupWindows.help, ClientPlaySoundSpecial = oldClient, oldHelp, oldSound
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		Set_nox_server_sanctuaryHelp_54276(oldPref)
	})
	GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
	noxflags.UnsetGame(noxflags.GameHost)
	Set_nox_server_sanctuaryHelp_54276(1)

	root := g.NewWindowRaw(nil, gui.StatusEnabled, 3, 5, 100, 100, nil)
	storeGUIWindowReference(&gameSetupWindows.help, root)
	root.StackPush()
	button := g.NewWindowRaw(root, gui.StatusEnabled, 3, 15, 20, 10, nil)
	button.SetID(gameHelpAcceptID)
	skip := g.NewWindowRaw(root, gui.StatusEnabled, 3, 30, 20, 10, nil)
	skip.SetID(gameHelpSkipAgainID)
	setOptionRadio(skip, true)

	ClientPlaySoundSpecial = func(id sound.ID, volume int) {
		if id != sound.SoundButtonPress || volume != 100 {
			t.Errorf("Chat help click sound %d at volume %d", id, volume)
		}
		button.SetID(gameHelpTextID)
	}
	gameHelpEvent(root, gui.AsWindowPointerEvent(gui.EventControlActivated, button.C(), 0))
	if gameSetupWindows.help != nil || !root.Flags.Has(gui.StatusDestroyed) || Get_nox_server_sanctuaryHelp_54276() != 0 {
		t.Fatal("the original OK action was lost during its sound callback")
	}
}
