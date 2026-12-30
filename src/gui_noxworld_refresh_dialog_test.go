package opennox

import (
	"context"
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/lobby"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/discover"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestNoxWorldAutoRefreshWaitsForTheGameList(t *testing.T) {
	oldJoin, oldCreate := legacy.LobbyJoinPending_69B558(), legacy.LobbyHostSelectionActive_69B55C()
	legacy.SetLobbyJoinPending_69B558(0)
	legacy.SetLobbyHostSelectionActive_69B55C(0)
	t.Cleanup(func() {
		legacy.SetLobbyJoinPending_69B558(oldJoin)
		legacy.SetLobbyHostSelectionActive_69B55C(oldCreate)
	})
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	st := &noxWorldNativeState{
		root:        root,
		list:        g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 640, 400, nil),
		info:        g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 240, 160, 150, 155, nil),
		nextRefresh: 120000,
	}
	if st.autoRefreshDue(120000) || !st.autoRefreshDue(120001) {
		t.Fatal("the refresh should become due after the deadline passes")
	}
	st.info.Show()
	if st.autoRefreshDue(120001) {
		t.Fatal("the server info popup must defer the refresh")
	}
	st.info.Hide()
	st.list.Hide()
	if st.autoRefreshDue(120001) {
		t.Fatal("the filter view must defer the refresh")
	}
	st.list.Show()
	legacy.SetLobbyJoinPending_69B558(1)
	if st.autoRefreshDue(120001) {
		t.Fatal("a pending join must defer the refresh")
	}
	legacy.SetLobbyJoinPending_69B558(0)
	st.cancel = func() {}
	if st.autoRefreshDue(120001) {
		t.Fatal("refreshes must not overlap")
	}
	st.cancel = nil
	if !st.autoRefreshDue(120001) {
		t.Fatal("the same deadline should remain due after the list becomes available")
	}
}

func TestNoxWorldBrowserSlides(t *testing.T) {
	oldBrowser, oldBG := noxWorldNative, gui.MainBg
	oldState, oldSpeed := gui.AnimGlobalState(), gui.AnimSpeed
	g := gui.New(nil)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	info := g.NewWindowRaw(nil, gui.StatusEnabled, 240, 160, 150, 155, nil)
	st := &noxWorldNativeState{root: root, info: info}
	noxWorldNative, gui.MainBg, gui.AnimSpeed = st, nil, 1
	t.Cleanup(func() {
		g.DestroyAll()
		noxWorldNative, gui.MainBg, gui.AnimSpeed = oldBrowser, oldBG, oldSpeed
		gui.SetAnimGlobalState(oldState)
	})

	st.startSlideIn()
	if got := root.Offs(); got != image.Pt(0, -480) || gui.AnimGlobalState() != gui.AnimIn {
		t.Fatalf("browser opened at %v, animation state %v", got, gui.AnimGlobalState())
	}
	st.startRefresh()
	noxWorldPoll()
	if !st.refreshDeferred || st.cancel != nil {
		t.Fatal("opening animation must finish before the refresh dialog starts")
	}
	// Back during the entrance must leave the browser attached to its animation.
	closeNoxWorldToPreviousMenu()
	for frame := 1; frame <= 24; frame++ {
		gui.AnimTick()
		if got, want := root.Offs(), image.Pt(0, -480+20*frame); got != want {
			t.Fatalf("entrance frame %d at %v, want %v", frame, got, want)
		}
	}
	if gui.AnimGlobalState() != gui.AnimInDone {
		t.Fatal("browser entrance did not complete")
	}

	closed := false
	st.startSlideOut_438370(func() {
		closed = true
		root.Destroy()
	})
	if !info.Flags.IsHidden() || gui.AnimGlobalState() != gui.AnimOut {
		t.Fatal("browser exit must close the detached info popup and start a slide")
	}
	for frame := 1; frame < 12; frame++ {
		gui.AnimTick()
		if got, want := root.Offs(), image.Pt(0, -40*frame); got != want || closed {
			t.Fatalf("exit frame %d at %v, want %v before closing", frame, got, want)
		}
	}
	gui.AnimTick()
	if !closed || gui.AnimGlobalState() != gui.AnimOutDone {
		t.Fatal("browser exit did not close at the last frame")
	}
	g.FreeDestroyed()
	if st.anim != nil {
		t.Fatal("window cleanup retained the browser animation")
	}
}

func TestNoxWorldWaitDialogFollowsActiveRefresh(t *testing.T) {
	previousClient, previousServer, previousBrowser := noxClient, noxServer, noxWorldNative
	previousDialog, previousOwner := activeModalDialog_69F0A4, modalDialogOwner_69F0A8
	previousFocus, previousCapture := modalDialogDismissFocus_69F0AC, modalDialogPreviousCapture_69F0B0
	t.Cleanup(func() {
		noxClient, noxServer, noxWorldNative = previousClient, previousServer, previousBrowser
		activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = previousDialog, previousOwner
		modalDialogDismissFocus_69F0AC, modalDialogPreviousCapture_69F0B0 = previousFocus, previousCapture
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
	activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = wait, nil
	modalDialogDismissFocus_69F0AC, modalDialogPreviousCapture_69F0B0 = nil, nil

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	st := &noxWorldNativeState{
		root: root, generation: 2, results: make(chan noxWorldDiscoveryResult, 2),
		cancel: cancel, refreshDialog: wait, refreshDrawPending: true, online: true,
	}
	noxWorldNative = st
	st.results <- noxWorldDiscoveryResult{generation: 1}
	noxWorldPoll()
	if len(st.results) != 1 || g.StackHead() != wait {
		t.Fatal("opening poll must leave the wait dialog visible for the first draw")
	}
	noxWorldPoll()
	if len(st.results) != 0 || g.StackHead() != wait || ctx.Err() != nil {
		t.Fatal("a stale response must leave the current discovery and dialog active")
	}
	st.results <- noxWorldDiscoveryResult{generation: 2}
	noxWorldPoll()
	if g.StackHead() != nil || activeModalDialog_69F0A4 != nil || st.refreshDialog != nil || ctx.Err() == nil {
		t.Fatal("the current response must release discovery and close its wait dialog")
	}

	other := g.NewWindowRaw(nil, gui.StatusEnabled, 240, 160, 150, 155, nil)
	other.StackPush()
	activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = other, nil
	st.startRefresh()
	if !st.refreshDeferred || st.generation != 2 || g.StackHead() != other {
		t.Fatal("refresh must defer while another dialog owns the input stack")
	}
	closeNoxWorldNativeState()
	if g.StackHead() != other || activeModalDialog_69F0A4 != other {
		t.Fatal("leaving the browser must preserve another owner's dialog")
	}
}

func TestNoxWorldLANRefreshMatchesOriginal438A12(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name                             string
			Start, Now                       uint64
			Visible, Popup, Hosting, Joining bool
			Complete, CompleteAfter          bool
			RecordReady                      bool
			Response                         int
			Calls                            []string
		}
	}
	data, err := os.ReadFile("testdata/nox_world_lan_refresh_original_438a12.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) != 14 {
		t.Fatal("missing original LAN refresh cases")
	}
	s := server.New(slog.Default(), nil, strman.New())
	t.Cleanup(s.Close)
	oldClient, oldBrowser, oldClock := noxClient, noxWorldNative, legacy.PlatformTicks
	oldDialog, oldOwner := activeModalDialog_69F0A4, modalDialogOwner_69F0A8
	oldFocus, oldCapture := modalDialogDismissFocus_69F0AC, modalDialogPreviousCapture_69F0B0
	oldHost, oldJoin, oldReady := legacy.LobbyHostSelectionActive_69B55C(), legacy.LobbyJoinPending_69B558(), legacy.WOLServerRecordReady_43AF30()
	oldFilterMode, oldFilter := legacy.ServerBrowserFilter_48A020(0)
	t.Cleanup(func() {
		noxClient, noxWorldNative, legacy.PlatformTicks = oldClient, oldBrowser, oldClock
		activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = oldDialog, oldOwner
		modalDialogDismissFocus_69F0AC, modalDialogPreviousCapture_69F0B0 = oldFocus, oldCapture
		legacy.SetLobbyHostSelectionActive_69B55C(oldHost)
		legacy.SetLobbyJoinPending_69B558(oldJoin)
		legacy.SetWOLServerRecordReady_69B560(oldReady)
		legacy.StoreServerBrowserFilter_489FF0(0, oldFilterMode, oldFilter)
	})
	legacy.StoreServerBrowserFilter_489FF0(0, 0, legacy.WOLServerFilter{})
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			legacy.PlatformTicks = func() uint64 { return tc.Now }
			legacy.SetLobbyHostSelectionActive_69B55C(bool2int(tc.Hosting))
			legacy.SetLobbyJoinPending_69B558(bool2int(tc.Joining))
			legacy.SetWOLServerRecordReady_69B560(uint32(bool2int(tc.RecordReady)))
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			noxClient = &Client{Client: &client.Client{GUI: g, Server: s, Log: slog.Default()}}
			var calls []string
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
			list := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 400, 300, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				switch ev.EventCode() {
				case gui.EventListClear:
					calls = append(calls, "clear")
				case gui.EventListAddText:
					calls = append(calls, "publish")
				}
				return nil
			})
			list.SetHidden(!tc.Visible)
			info := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 150, 155, nil)
			info.SetHidden(!tc.Popup)
			probe := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 150, 155, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				if focus, ok := ev.(gui.WindowFocus); ok && focus.Focused() {
					calls = append(calls, "close wait")
				}
				return gui.RawEventResp(1)
			})
			st := &noxWorldNativeState{
				root: root, list: list, info: info, generation: 2, refreshStartedAt: tc.Start,
				nextRefresh: tc.Start + noxWorldRefreshInterval, results: make(chan noxWorldDiscoveryResult, 1),
			}
			noxWorldNative = st
			activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = nil, nil
			modalDialogDismissFocus_69F0AC, modalDialogPreviousCapture_69F0B0 = probe, nil
			if !tc.Complete {
				wait := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 150, 155, nil)
				wait.StackPush()
				activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = wait, root
				st.refreshDialog = wait
				st.cancel = func() {}
				room := discover.Server{Game: lobby.Game{Name: "LAN Fixture", Address: "127.0.0.1", Port: 18590}}
				st.results <- noxWorldDiscoveryResult{generation: st.generation, servers: []discover.Server{room}}
			}
			response := bool2int(noxWorldPoll())
			if response != tc.Response || (st.cancel == nil) != tc.CompleteAfter || !slices.Equal(calls, tc.Calls) {
				t.Errorf("response=%d complete=%t calls=%v, want %d, %t, %v", response, st.cancel == nil, calls, tc.Response, tc.CompleteAfter, tc.Calls)
			}
			if (g.StackHead() == nil) != tc.CompleteAfter {
				t.Error("wait dialog did not follow the original publication boundary")
			}
		})
	}
}
