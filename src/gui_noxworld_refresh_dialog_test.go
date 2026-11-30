package opennox

import (
	"context"
	"log/slog"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/server"
)

func TestNoxWorldWaitDialogFollowsActiveRefresh(t *testing.T) {
	previousClient, previousServer, previousBrowser := noxClient, noxServer, noxWorldNative
	previousDialog, previousOwner := nox_gui_curDialog_830224, dword_5d4594_830228
	previousFocus, previousCapture := dword_5d4594_830232, dword_5d4594_830236
	t.Cleanup(func() {
		noxClient, noxServer, noxWorldNative = previousClient, previousServer, previousBrowser
		nox_gui_curDialog_830224, dword_5d4594_830228 = previousDialog, previousOwner
		dword_5d4594_830232, dword_5d4594_830236 = previousFocus, previousCapture
	})

	log := slog.Default()
	s := server.New(log, nil, strman.New())
	t.Cleanup(s.Close)
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	noxServer = &Server{Server: s}
	noxClient = &Client{Client: &client.Client{Log: log, Server: s, GUI: g}}
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	wait := g.NewWindowRaw(nil, gui.StatusEnabled, 240, 160, 150, 155, nil)
	wait.StackPush()
	nox_gui_curDialog_830224, dword_5d4594_830228 = wait, root
	dword_5d4594_830232, dword_5d4594_830236 = nil, nil

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	st := &noxWorldNativeState{
		root: root, generation: 2, results: make(chan noxWorldDiscoveryResult, 2),
		cancel: cancel, refreshDialog: wait, refreshDrawPending: true,
	}
	noxWorldNative = st
	st.results <- noxWorldDiscoveryResult{generation: 1}
	noxWorldPollRefresh()
	if len(st.results) != 1 || g.StackHead() != wait {
		t.Fatal("opening poll must leave the wait dialog visible for the first draw")
	}
	noxWorldPollRefresh()
	if len(st.results) != 0 || g.StackHead() != wait || ctx.Err() != nil {
		t.Fatal("a stale response must leave the current discovery and dialog active")
	}
	st.results <- noxWorldDiscoveryResult{generation: 2}
	noxWorldPollRefresh()
	if g.StackHead() != nil || nox_gui_curDialog_830224 != nil || st.refreshDialog != nil || ctx.Err() == nil {
		t.Fatal("the current response must release discovery and close its wait dialog")
	}

	other := g.NewWindowRaw(nil, gui.StatusEnabled, 240, 160, 150, 155, nil)
	other.StackPush()
	nox_gui_curDialog_830224, dword_5d4594_830228 = other, nil
	st.startRefresh()
	if !st.refreshDeferred || st.generation != 2 || g.StackHead() != other {
		t.Fatal("refresh must defer while another dialog owns the input stack")
	}
	closeNoxWorldNativeState()
	if g.StackHead() != other || nox_gui_curDialog_830224 != other {
		t.Fatal("leaving the browser must preserve another owner's dialog")
	}
}
