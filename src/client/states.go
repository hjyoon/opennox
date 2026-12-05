package client

import "github.com/opennox/opennox/v1/client/gui"

const (
	StateMovies      = gui.StateID(10)
	StateMainMenu    = gui.StateID(100)
	StateOptions     = gui.StateID(300)
	StateCharSelect  = gui.StateID(500)
	StateClassSelect = gui.StateID(600)
	StateColorSelect = gui.StateID(700)
	StateServerList  = gui.StateID(10000)

	// GAME.EXE 0043C181 (PE32 file offset 0x3C181) goes directly to the browser call at 0043C1C8.
	StateServerListDirect = gui.StateID(1915)

	// Deprecated: Use StateServerListDirect.
	StateXxx = StateServerListDirect
)
